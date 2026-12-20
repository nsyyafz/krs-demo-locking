-- Skema database untuk prototipe demo locking
-- Dijalankan otomatis oleh Docker saat pertama kali container berjalan

CREATE TABLE IF NOT EXISTS classes (
    class_id  VARCHAR(10) PRIMARY KEY,
    nama_mk   VARCHAR(100) NOT NULL,
    quota     INT NOT NULL
);

CREATE TABLE IF NOT EXISTS enrollments (
    id          SERIAL PRIMARY KEY,
    nim         VARCHAR(20) NOT NULL,
    class_id    VARCHAR(10) NOT NULL,
    periode     VARCHAR(10) NOT NULL,
    created_at  TIMESTAMP DEFAULT NOW(),
    CONSTRAINT  uq_enrollment UNIQUE (nim, class_id, periode)
);

-- Kelas target pengujian: kuota 30 kursi
INSERT INTO classes (class_id, nama_mk, quota)
VALUES ('C001', 'Basis Data', 30)
ON CONFLICT (class_id) DO UPDATE SET quota = 30;
