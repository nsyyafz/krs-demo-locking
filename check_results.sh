#!/usr/bin/env bash
# Memeriksa state database secara manual (opsional)
set -e

DC="docker compose"
if ! $DC version >/dev/null 2>&1; then
    DC="docker-compose"
fi

echo "========================================="
echo "  STATE DATABASE SAAT INI"
echo "========================================="

$DC exec -T postgres psql -U krsdemo -d krsdemo -c "
SELECT class_id, nama_mk, quota AS kuota_tersisa FROM classes;
"

$DC exec -T postgres psql -U krsdemo -d krsdemo -c "
SELECT class_id,
       COUNT(*) AS total_enrollment,
       CASE WHEN COUNT(*) > 30 THEN 'OVER-BOOKING (' || (COUNT(*) - 30) || ' entri melebihi batas)'
            WHEN COUNT(*) = 30 THEN 'Integritas terjaga: persis sesuai kuota'
            ELSE 'Belum penuh (' || COUNT(*) || ' dari 30)'
       END AS status_integritas
FROM enrollments
GROUP BY class_id;
"

$DC exec -T postgres psql -U krsdemo -d krsdemo -c "
SELECT nim, class_id, created_at
FROM enrollments
ORDER BY id
LIMIT 5;
"
echo "(Hanya menampilkan 5 baris pertama. Jalankan 'psql' langsung untuk lebih banyak.)"
