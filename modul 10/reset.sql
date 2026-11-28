INSERT INTO users (username, email, password, role)
SELECT 'mhs' || LPAD(g::TEXT, 3, '0'),
       'mhs' || LPAD(g::TEXT, 3, '0') || '@student.unair.ac.id',
       '!', 'user'
FROM generate_series(1, 60) AS g
ON CONFLICT DO NOTHING;
-- 1. Kosongkan tabel pendaftaran
TRUNCATE TABLE enrollments RESTART IDENTITY CASCADE;

-- 2. Reset jumlah peserta terdaftar di seluruh kelas menjadi 0
UPDATE courses SET enrolled_count = 0;