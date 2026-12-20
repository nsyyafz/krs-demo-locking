// Mode LOCKED: BEGIN + SELECT ... FOR UPDATE + INSERT + UPDATE + COMMIT.
// Row lock pada tabel classes dikombinasikan dengan unique constraint pada
// tabel enrollments menjamin kuota tidak terlampaui walaupun ratusan request
// submit tiba secara konkuren.
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
)

const (
	classID    = "C001"
	periode    = "2026-1"
	numRequest = 100
)

var errQuotaHabis = errors.New("quota habis")

func main() {
	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		dsn = "postgres://krsdemo:krsdemo@localhost:5433/krsdemo"
	}
	ctx := context.Background()

	admin, err := pgx.Connect(ctx, dsn)
	if err != nil {
		log.Fatalf("gagal connect ke database: %v", err)
	}
	defer admin.Close(ctx)

	if _, err := admin.Exec(ctx, "TRUNCATE enrollments"); err != nil {
		log.Fatalf("truncate enrollments gagal: %v", err)
	}
	if _, err := admin.Exec(ctx, "UPDATE classes SET quota = 30 WHERE class_id = $1", classID); err != nil {
		log.Fatalf("reset quota gagal: %v", err)
	}

	fmt.Println("========================================")
	fmt.Println("  MODE LOCKED (SELECT FOR UPDATE)")
	fmt.Println("  Kelompok 8 TI-C1 UNAIR")
	fmt.Println("========================================")
	fmt.Printf("Kelas target     : %s (Basis Data)\n", classID)
	fmt.Printf("Kuota awal       : 30\n")
	fmt.Printf("Simulasi         : %d goroutine submit bersamaan\n", numRequest)
	fmt.Printf("Mekanisme        : BEGIN + SELECT FOR UPDATE + INSERT + COMMIT\n")
	fmt.Println()

	var wg sync.WaitGroup
	var successCount, quotaHabisCount, errCount int
	var mu sync.Mutex

	start := time.Now()
	for i := 1; i <= numRequest; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			nim := fmt.Sprintf("NIM%03d", n)

			conn, err := pgx.Connect(ctx, dsn)
			if err != nil {
				log.Printf("goroutine %d: connect error: %v", n, err)
				return
			}
			defer conn.Close(ctx)

			err = enrollWithLock(ctx, conn, nim)

			mu.Lock()
			switch {
			case err == nil:
				successCount++
			case errors.Is(err, errQuotaHabis):
				quotaHabisCount++
			default:
				errCount++
			}
			mu.Unlock()
		}(i)
	}
	wg.Wait()
	elapsed := time.Since(start)

	var actualCount int
	var finalQuota int
	admin.QueryRow(ctx,
		"SELECT COUNT(*) FROM enrollments WHERE class_id = $1", classID).Scan(&actualCount)
	admin.QueryRow(ctx,
		"SELECT quota FROM classes WHERE class_id = $1", classID).Scan(&finalQuota)

	fmt.Println("--------- RINGKASAN EKSEKUSI ---------")
	fmt.Printf("Durasi eksekusi         : %s\n", elapsed)
	fmt.Printf("Goroutine sukses        : %d\n", successCount)
	fmt.Printf("Goroutine kuota habis   : %d\n", quotaHabisCount)
	fmt.Printf("Goroutine error         : %d\n", errCount)
	fmt.Println()
	fmt.Println("--------- STATE DATABASE -------------")
	fmt.Printf("Kuota akhir di tabel    : %d\n", finalQuota)
	fmt.Printf("Enrollment tercatat     : %d\n", actualCount)
	fmt.Println()
	if actualCount > 30 {
		fmt.Printf(">> OVER-BOOKING TERDETEKSI <<\n")
		fmt.Printf("   Mekanisme locking tidak bekerja; cek konfigurasi.\n")
	} else if actualCount == 30 {
		fmt.Printf(">> INTEGRITAS TERJAGA <<\n")
		fmt.Printf("   Persis 30 enrollment sesuai kuota kelas.\n")
		fmt.Printf("   %d submit sisanya ditolak dengan reason: kuota habis.\n", quotaHabisCount)
	} else {
		fmt.Printf("Enrollment %d dari kuota 30 (coba naikkan numRequest atau kuota).\n", actualCount)
	}
	fmt.Println("======================================")
}

// enrollWithLock menjalankan transaksi dengan row lock untuk menjamin integritas kuota.
func enrollWithLock(ctx context.Context, conn *pgx.Conn, nim string) error {
	tx, err := conn.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin: %w", err)
	}
	defer tx.Rollback(ctx)

	// Row lock pada baris kelas target
	var quota int
	err = tx.QueryRow(ctx,
		"SELECT quota FROM classes WHERE class_id = $1 FOR UPDATE",
		classID).Scan(&quota)
	if err != nil {
		return fmt.Errorf("select for update: %w", err)
	}

	if quota <= 0 {
		return errQuotaHabis
	}

	_, err = tx.Exec(ctx,
		"INSERT INTO enrollments (nim, class_id, periode) VALUES ($1, $2, $3)",
		nim, classID, periode)
	if err != nil {
		return fmt.Errorf("insert: %w", err)
	}

	_, err = tx.Exec(ctx,
		"UPDATE classes SET quota = quota - 1 WHERE class_id = $1", classID)
	if err != nil {
		return fmt.Errorf("update: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit: %w", err)
	}
	return nil
}
