# Prototipe Demo Locking — Submit KRS

Prototipe pendamping makalah UAS Backend Programming "Analisis dan Rancangan Peningkatan Stabilitas Modul KRS Universitas X".
Dibangun oleh **Kelompok 8 TI-C1**, D4 Teknik Informatika, Fakultas Vokasi, Universitas Airlangga.

> Tujuan prototipe ini adalah **membuktikan secara empiris** klaim pada Bab 3.2 dan Lampiran C makalah bahwa:
>
> 1. Pendekatan naif `SELECT quota + INSERT + UPDATE` tanpa transaksi dan tanpa row lock menyebabkan over-booking.
> 2. Pendekatan `BEGIN + SELECT FOR UPDATE + INSERT + UPDATE + COMMIT` ditambah unique constraint menjamin kuota tidak terlampaui.

---

## 1. Prasyarat

Pastikan tiga tool berikut sudah terpasang di komputer kalian:

| Tool | Versi minimal | Cek versi |
|------|---------------|-----------|
| **Docker** (Docker Desktop) | 20.10+ | `docker --version` |
| **Docker Compose** | v2 | `docker compose version` |
| **Go** | 1.21+ | `go version` |

**Jika belum terpasang:**
- Docker Desktop: <https://www.docker.com/products/docker-desktop/>
- Go: <https://go.dev/dl/> (pilih installer sesuai OS)

Setelah install, **restart terminal** agar PATH ter-update.

---

## 2. Struktur Project

```
krs-demo-locking/
├── docker-compose.yml       Konfigurasi PostgreSQL via Docker
├── schema.sql               Skema tabel classes & enrollments
├── go.mod                   Dependensi Go
├── naive/
│   └── main.go              Implementasi NAIVE (tanpa lock) — menghasilkan over-booking
├── locked/
│   └── main.go              Implementasi LOCKED (SELECT FOR UPDATE) — menjaga integritas
├── run_test.sh              Skrip utama: start DB + jalankan kedua mode berurutan
├── check_results.sh         Memeriksa state database secara manual
├── reset_db.sh              Reset database + hentikan container
├── screenshots/             Folder untuk simpan screenshot hasil run
├── README.md                File ini
└── .gitignore
```

---

## 3. Setup (Satu Kali di Awal)

Setelah mengekstrak zip, buka terminal pada folder project ini, lalu jalankan:

```bash
# 1. Unduh dependensi Go (hanya pertama kali)
go mod tidy

# 2. Beri izin eksekusi pada skrip bash (Linux/macOS)
chmod +x run_test.sh check_results.sh reset_db.sh
```

> **Windows (PowerShell/CMD):** langkah `chmod` tidak perlu. Jalankan skrip dengan `bash run_test.sh` (butuh Git Bash atau WSL), atau salin perintah di dalam `run_test.sh` ke terminal satu per satu.

---

## 4. Menjalankan Demo

### Cara cepat (dianjurkan)

```bash
./run_test.sh
```

Skrip akan:
1. Menyalakan container PostgreSQL via Docker.
2. Menunggu PostgreSQL siap menerima koneksi.
3. Menjalankan **mode NAIVE** (output: biasanya > 30 enrollment → over-booking).
4. Menjalankan **mode LOCKED** (output: persis 30 enrollment → integritas terjaga).

Output lengkap akan muncul berurutan di terminal — inilah yang kalian **screenshot** untuk Lampiran C makalah.

### Cara manual (step by step)

Kalau mau menjalankan satu per satu untuk kebutuhan debugging:

```bash
# Start PostgreSQL
docker compose up -d

# Tunggu beberapa detik, lalu:
cd naive && go run main.go && cd ..
cd locked && go run main.go && cd ..

# Lihat state database:
./check_results.sh
```

---

## 5. Membaca Output

### Mode NAIVE — contoh output yang diharapkan

```
========================================
  MODE NAIVE (TANPA LOCK)
  Kelompok 8 TI-C1 UNAIR
========================================
Kelas target     : C001 (Basis Data)
Kuota awal       : 30
Simulasi         : 100 goroutine submit bersamaan
Mekanisme        : SELECT + INSERT + UPDATE tanpa lock

--------- RINGKASAN EKSEKUSI ---------
Durasi eksekusi       : 1.2s
Goroutine sukses      : 100
Goroutine gagal       : 0

--------- STATE DATABASE -------------
Kuota akhir di tabel  : -70
Enrollment tercatat   : 100

>> OVER-BOOKING TERDETEKSI <<
   Tercatat 100 enrollment > kuota 30
   Pelanggaran kuota: 70 entri melebihi batas
   Integritas GAGAL
======================================
```

> Angka pasti bisa bervariasi antar run (tergantung timing race), **yang penting enrollment > 30 dan kuota akhir negatif**.

### Mode LOCKED — contoh output yang diharapkan

```
========================================
  MODE LOCKED (SELECT FOR UPDATE)
  Kelompok 8 TI-C1 UNAIR
========================================
Kelas target     : C001 (Basis Data)
Kuota awal       : 30
Simulasi         : 100 goroutine submit bersamaan
Mekanisme        : BEGIN + SELECT FOR UPDATE + INSERT + COMMIT

--------- RINGKASAN EKSEKUSI ---------
Durasi eksekusi         : 2.8s
Goroutine sukses        : 30
Goroutine kuota habis   : 70
Goroutine error         : 0

--------- STATE DATABASE -------------
Kuota akhir di tabel    : 0
Enrollment tercatat     : 30

>> INTEGRITAS TERJAGA <<
   Persis 30 enrollment sesuai kuota kelas.
   70 submit sisanya ditolak dengan reason: kuota habis.
======================================
```

> **Angka sukses selalu 30**, sisanya ditolak dengan reason `kuota habis`. Durasi mode locked **lebih lama** dari naive karena goroutine antri di row lock — ini perilaku yang benar.

---

## 6. Menangkap Screenshot untuk Lampiran C

Ada dua gambar yang dibutuhkan untuk makalah:
- **Gambar C.1**: output mode naive (menampilkan over-booking).
- **Gambar C.2**: output mode locked (menampilkan 30 persis).

### Cara terbaik: screenshot terminal

1. Jalankan `./run_test.sh` sampai selesai.
2. Di terminal, scroll ke atas sampai header **MODE NAIVE**.
3. Pilih area dari header sampai akhir ringkasan mode naive.
4. Screenshot area tersebut (lihat pintasan OS di bawah).
5. Simpan dengan nama **`C1_mode_naive.png`** ke folder `screenshots/`.
6. Scroll ke bawah ke header **MODE LOCKED**, ulangi langkah 3–5.
7. Simpan dengan nama **`C2_mode_locked.png`**.

### Pintasan screenshot area

| OS | Pintasan | Hasil |
|----|----------|-------|
| **Windows** | `Win + Shift + S` | Bisa drag area → tersimpan ke clipboard; tempel ke Paint/Preview lalu Save As PNG |
| **macOS** | `Cmd + Shift + 4` | Drag area → tersimpan langsung sebagai PNG di Desktop |
| **Linux (GNOME)** | `Shift + PrtSc` | Drag area → tersimpan di folder Pictures |
| **Linux (KDE)** | `PrtSc` lalu pilih "Rectangular Region" | Simpan manual |

### Alternatif: save output ke file text, lalu screenshot

```bash
./run_test.sh | tee hasil_run.txt
```

File `hasil_run.txt` bisa dibuka di editor dengan font monospace (Consolas / Cascadia Code) dan di-screenshot per bagian dengan background yang rapi.

### Tips agar screenshot layak publikasi

- Perbesar ukuran font terminal sebelum screenshot (biasanya `Ctrl + +` atau `Cmd + +`).
- Gunakan terminal dengan **background putih / terang** agar ketika diprint di makalah tetap jelas (Windows Terminal: Settings → Profile → Appearance → "One Half Light").
- Pastikan seluruh header + ringkasan + bagian "OVER-BOOKING TERDETEKSI" / "INTEGRITAS TERJAGA" **masuk dalam satu screenshot** tanpa terpotong.
- Hindari screenshot seluruh desktop; fokus pada area terminal saja.

### Menyisipkan ke makalah

1. Buka file `Makalah_UAS_Backend_KRS_Risha.docx`.
2. Cari **Lampiran C.4 Hasil Pengujian**.
3. Pada kotak dashed pertama ("Ruang untuk Gambar C.1..."), klik di dalamnya → Insert → Picture → pilih `C1_mode_naive.png`.
4. Ulangi untuk Gambar C.2 dengan `C2_mode_locked.png`.
5. Di **Tabel C.1**, isi kolom "Enrollment Tercatat" baris Naive dengan angka actual dari screenshot (biasanya antara 50–100, tergantung timing).

---

## 7. Troubleshooting

### Docker tidak jalan
```
ERROR: Cannot connect to the Docker daemon
```
→ Pastikan Docker Desktop dibuka dan icon-nya hijau di system tray.

### Port 5433 sudah dipakai
```
ERROR: port 5433 is already allocated
```
→ Edit `docker-compose.yml`, ubah baris `"5433:5432"` menjadi `"5434:5432"`.
Lalu edit variabel DSN pada `naive/main.go` dan `locked/main.go` (atau set env var):
```bash
export DB_DSN="postgres://krsdemo:krsdemo@localhost:5434/krsdemo"
```

### `go mod tidy` gagal
→ Pastikan punya internet. Kalau memakai proxy korporat, atur `GOPROXY`.

### Mode naive tidak menunjukkan over-booking
→ Pada mesin yang sangat cepat kadang race condition jarang muncul. Jalankan ulang 2–3 kali, atau turunkan sleep di baris `time.Sleep(10 * time.Millisecond)` pada `naive/main.go` menjadi lebih besar (misal 50ms) untuk memperlebar jendela race.

### Setelah run, mau mulai dari nol lagi
```bash
./reset_db.sh
```
Perintah ini menghentikan container dan menghapus volume database. Kemudian `./run_test.sh` lagi akan membangun ulang dari awal.

---

## 8. Publikasi ke GitHub (untuk Lampiran C.6 "Repositori")

Setelah project terbukti berjalan, publikasikan agar tautan dapat disisipkan ke makalah.

```bash
# Inisialisasi git
git init
git add .
git commit -m "Initial commit: prototipe demo locking KRS"

# Buat repository di GitHub (via web atau gh CLI), lalu:
git remote add origin https://github.com/<username>/krs-demo-locking.git
git branch -M main
git push -u origin main
```

Lalu salin tautan repo ke **Lampiran C.6** makalah di bagian `[ Tautan GitHub akan diisi... ]`.

---

## 9. Ringkasan Pemetaan ke Makalah

| Bagian Makalah | File / Output Prototipe |
|----------------|-------------------------|
| Lampiran C.2 (Setup Teknis) | `docker-compose.yml`, `schema.sql`, struktur folder |
| Lampiran C.3.1 (Mode Naive) | `naive/main.go` |
| Lampiran C.3.2 (Mode Locked) | `locked/main.go` |
| Lampiran C.4 Tabel C.1 | Isi dari output `./run_test.sh` |
| Lampiran C.4 Gambar C.1 | Screenshot output mode naive |
| Lampiran C.4 Gambar C.2 | Screenshot output mode locked |
| Lampiran C.6 Tautan repositori | URL GitHub setelah push |

---

**Catatan akademik:** prototipe ini sengaja dibuat kecil dan deterministik. Tidak menjalankan sistem produksi dan tidak memakai data mahasiswa asli, sesuai ketentuan dosen yang melarang pengujian pada sistem akademik berjalan.
