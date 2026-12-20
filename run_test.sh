#!/usr/bin/env bash
# Skrip utama untuk menjalankan kedua skenario pengujian
# Kelompok 8 TI-C1 UNAIR - Prototipe Demo Locking KRS
set -e

echo "========================================="
echo "  PROTOTIPE DEMO LOCKING - KRS SUBMISSION"
echo "  Kelompok 8 TI-C1 UNAIR"
echo "========================================="
echo ""

# Pengecekan prasyarat
if ! command -v docker >/dev/null 2>&1; then
    echo "ERROR: docker tidak terpasang. Install Docker Desktop terlebih dahulu."
    exit 1
fi
if ! command -v go >/dev/null 2>&1; then
    echo "ERROR: go tidak terpasang. Install Go 1.21+ terlebih dahulu."
    exit 1
fi

DC="docker compose"
if ! $DC version >/dev/null 2>&1; then
    DC="docker-compose"
fi

# Start PostgreSQL
echo "[1/4] Memastikan PostgreSQL berjalan..."
$DC up -d
echo ""

# Tunggu DB siap
echo "[2/4] Menunggu PostgreSQL siap..."
for i in 1 2 3 4 5 6 7 8 9 10 11 12 13 14 15; do
    if $DC exec -T postgres pg_isready -U krsdemo -d krsdemo >/dev/null 2>&1; then
        echo "       PostgreSQL siap."
        break
    fi
    sleep 1
done
echo ""

# Mode naive
echo "[3/4] Menjalankan mode NAIVE (tanpa lock)..."
echo ""
(cd naive && go run main.go)
echo ""
echo ""

# Mode locked
echo "[4/4] Menjalankan mode LOCKED (SELECT FOR UPDATE)..."
echo ""
(cd locked && go run main.go)
echo ""
echo "========================================="
echo "  SELESAI"
echo "========================================="
echo "Catatan: screenshot kedua output di atas"
echo "untuk dilampirkan pada Lampiran C makalah."
