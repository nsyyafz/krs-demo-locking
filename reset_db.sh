#!/usr/bin/env bash
# Reset database dan hentikan container (berguna sebelum demo ulang)
DC="docker compose"
if ! $DC version >/dev/null 2>&1; then
    DC="docker-compose"
fi
echo "Menghentikan container dan menghapus volume database..."
$DC down -v
echo "Selesai. Jalankan ./run_test.sh untuk mulai dari nol."
