// Mode NAIVE: SELECT quota + INSERT + UPDATE TANPA transaksi dan TANPA row lock.
// Membuktikan secara empiris bahwa pendekatan ini menyebabkan over-booking kuota
// ketika banyak permintaan submit tiba secara konkuren.
package main

import (
	"context"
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

	// Reset data agar pengujian deterministik
	if _, err := admin.Exec(ctx, "TRUNCATE enrollments"); err != nil {
		log.Fatalf("truncate enrollments gagal: %v", err)
	}
	if _, err := admin.Exec(ctx, "UPDATE classes SET quota = 30 WHERE class_id = $1", classID); err != nil {
		log.Fatalf("reset quota gagal: %v", err)
	}

	fmt.Println("========================================")
	fmt.Println("  MODE NAIVE (TANPA LOCK)")
	fmt.Println("  Kelompok 8 TI-C1 UNAIR")
	fmt.Println("========================================")
	fmt.Printf("Kelas target     : %s (Basis Data)\n", classID)
	fmt.Printf("Kuota awal       : 30\n")
	fmt.Printf("Simulasi         : %d goroutine submit bersamaan\n", numRequest)
	fmt.Printf("Mekanisme        : SELECT + INSERT + UPDATE tanpa lock\n")
	fmt.Println()

	var wg sync.WaitGroup
	var successCount, failCount int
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

			// Step 1: SELECT quota (tanpa lock)
			var quota int
			err = conn.QueryRow(ctx,
				"SELECT quota FROM classes WHERE class_id = $1", classID).Scan(&quota)
			if err != nil {
				log.Printf("goroutine %d: select error: %v", n, err)
				return
			}

			// Jeda singkat untuk memperlebar jendela race condition (menyerupai
			// waktu berpikir antara cek kuota dan insert pada sistem nyata)
			time.Sleep(10 * time.Millisecond)

			if quota <= 0 {
				mu.Lock()
				failCount++
				mu.Unlock()
				return
			}

			// Step 2: INSERT enrollment (unique constraint tetap aktif sebagai safety net,
			// tetapi karena setiap goroutine punya NIM berbeda, constraint tidak akan menahan
			// race condition untuk kuota kelas)
			_, err = conn.Exec(ctx,
				"INSERT INTO enrollments (nim, class_id, periode) VALUES ($1, $2, $3)",
				nim, classID, periode)
			if err != nil {
				mu.Lock()
				failCount++
				mu.Unlock()
				return
			}

			// Step 3: UPDATE quota - 1
			_, err = conn.Exec(ctx,
				"UPDATE classes SET quota = quota - 1 WHERE class_id = $1", classID)
			if err != nil {
				log.Printf("goroutine %d: update error: %v", n, err)
				return
			}

			mu.Lock()
			successCount++
			mu.Unlock()
		}(i)
	}
	wg.Wait()
	elapsed := time.Since(start)

	// Baca state akhir database
	var actualCount int
	var finalQuota int
	admin.QueryRow(ctx,
		"SELECT COUNT(*) FROM enrollments WHERE class_id = $1", classID).Scan(&actualCount)
	admin.QueryRow(ctx,
		"SELECT quota FROM classes WHERE class_id = $1", classID).Scan(&finalQuota)

	fmt.Println("--------- RINGKASAN EKSEKUSI ---------")
	fmt.Printf("Durasi eksekusi       : %s\n", elapsed)
	fmt.Printf("Goroutine sukses      : %d\n", successCount)
	fmt.Printf("Goroutine gagal       : %d\n", failCount)
	fmt.Println()
	fmt.Println("--------- STATE DATABASE -------------")
	fmt.Printf("Kuota akhir di tabel  : %d\n", finalQuota)
	fmt.Printf("Enrollment tercatat   : %d\n", actualCount)
	fmt.Println()
	if actualCount > 30 {
		fmt.Printf(">> OVER-BOOKING TERDETEKSI <<\n")
		fmt.Printf("   Tercatat %d enrollment > kuota 30\n", actualCount)
		fmt.Printf("   Pelanggaran kuota: %d entri melebihi batas\n", actualCount-30)
		fmt.Printf("   Integritas GAGAL\n")
	} else if actualCount == 30 {
		fmt.Printf("Enrollment persis 30 (race condition tidak muncul kali ini).\n")
		fmt.Printf("Coba jalankan ulang; pendekatan naive tidak menjamin konsistensi.\n")
	} else {
		fmt.Printf("Enrollment %d dari kuota 30.\n", actualCount)
	}
	fmt.Println("======================================")
}
