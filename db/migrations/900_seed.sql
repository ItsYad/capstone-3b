CREATE EXTENSION IF NOT EXISTS pgcrypto;

BEGIN;

-- 1. Akun pengguna (1 koordinator, 2 dosen, 3 mitra, 12 mahasiswa)
INSERT INTO pengguna (identitas, nama, email, peran, kata_sandi_hash) VALUES
    ('KOOR01', 'Koordinator Capstone', 'koordinator@if.its.test', 'koordinator', crypt('rahasia123', gen_salt('bf', 10))),
    ('DSN01', 'Dr. Budi Santoso', 'budi.santoso@if.its.test', 'dosen', crypt('rahasia123', gen_salt('bf', 10))),
    ('DSN02', 'Ir. Sari Wulandari', 'sari.wulandari@if.its.test', 'dosen', crypt('rahasia123', gen_salt('bf', 10))),
    ('MTR-001', 'PT Nusantara Digital', 'kontak@nusantaradigital.test', 'mitra', crypt('rahasia123', gen_salt('bf', 10))),
    ('MTR-002', 'CV Karya Data', 'hello@karyadata.test', 'mitra', crypt('rahasia123', gen_salt('bf', 10))),
    ('MTR-003', 'Yayasan Edukasi Terbuka', 'mitra@edukasiterbuka.test', 'mitra', crypt('rahasia123', gen_salt('bf', 10))),
    ('5025231001', 'Andi Pratama', '5025231001@student.its.test', 'mahasiswa', crypt('rahasia123', gen_salt('bf', 10))),
    ('5025231002', 'Bela Kusuma', '5025231002@student.its.test', 'mahasiswa', crypt('rahasia123', gen_salt('bf', 10))),
    ('5025231003', 'Candra Wijaya', '5025231003@student.its.test', 'mahasiswa', crypt('rahasia123', gen_salt('bf', 10))),
    ('5025231004', 'Dina Permata', '5025231004@student.its.test', 'mahasiswa', crypt('rahasia123', gen_salt('bf', 10))),
    ('5025231005', 'Eko Saputra', '5025231005@student.its.test', 'mahasiswa', crypt('rahasia123', gen_salt('bf', 10))),
    ('5025231006', 'Fajar Hidayat', '5025231006@student.its.test', 'mahasiswa', crypt('rahasia123', gen_salt('bf', 10))),
    ('5025231007', 'Gita Rahmawati', '5025231007@student.its.test', 'mahasiswa', crypt('rahasia123', gen_salt('bf', 10))),
    ('5025231008', 'Hadi Kurniawan', '5025231008@student.its.test', 'mahasiswa', crypt('rahasia123', gen_salt('bf', 10))),
    ('5025231009', 'Intan Maharani', '5025231009@student.its.test', 'mahasiswa', crypt('rahasia123', gen_salt('bf', 10))),
    ('5025231010', 'Joko Susilo', '5025231010@student.its.test', 'mahasiswa', crypt('rahasia123', gen_salt('bf', 10))),
    ('5025231011', 'Kartika Putri', '5025231011@student.its.test', 'mahasiswa', crypt('rahasia123', gen_salt('bf', 10))),
    ('5025231012', 'Lukman Hakim', '5025231012@student.its.test', 'mahasiswa', crypt('rahasia123', gen_salt('bf', 10)));

-- 2. Data mitra
INSERT INTO mitra (kode_mitra, nama, kontak_email, deskripsi, status) VALUES
    ('MTR-001', 'PT Nusantara Digital', 'kontak@nusantaradigital.test', 'Perusahaan pengembang platform layanan publik dan logistik digital.', 'aktif'),
    ('MTR-002', 'CV Karya Data', 'hello@karyadata.test', 'Konsultan analitik data ritel dan otomasi pelaporan operasional.', 'aktif'),
    ('MTR-003', 'Yayasan Edukasi Terbuka', 'mitra@edukasiterbuka.test', 'Lembaga nirlaba pengembang materi pembelajaran daring dan beasiswa.', 'aktif');

-- 3. Kelompok dan anggota kelompok
INSERT INTO kelompok (kode_kelompok, nama_kelompok, pembimbing) VALUES
    ('CP-2026-1-01', 'Tim Garuda', 'DSN01'),
    ('CP-2026-1-02', 'Tim Elang', 'DSN01'),
    ('CP-2026-1-03', 'Tim Rajawali', 'DSN02'),
    ('CP-2026-1-04', 'Tim Cendrawasih', 'DSN02');

INSERT INTO anggota_kelompok (kode_kelompok, nrp, peran_tim, angkatan) VALUES
    ('CP-2026-1-01', '5025231001', 'Backend', 2023),
    ('CP-2026-1-01', '5025231002', 'Frontend', 2023),
    ('CP-2026-1-01', '5025231003', 'Data Analis', 2023),
    ('CP-2026-1-02', '5025231004', 'Backend', 2023),
    ('CP-2026-1-02', '5025231005', 'Frontend', 2023),
    ('CP-2026-1-02', '5025231006', 'DevOps', 2024),
    ('CP-2026-1-03', '5025231007', 'Backend', 2023),
    ('CP-2026-1-03', '5025231008', 'Frontend', 2023),
    ('CP-2026-1-03', '5025231009', 'QA', 2024),
    ('CP-2026-1-04', '5025231010', 'Backend', 2023),
    ('CP-2026-1-04', '5025231011', 'Frontend', 2024),
    ('CP-2026-1-04', '5025231012', 'UI/UX', NULL);

-- 4. Proyek mitra (mencakup status draf, diajukan, terbit, ditolak, penuh, ditutup)
INSERT INTO proyek (kode_proyek, kode_mitra, judul, deskripsi, kebutuhan_tim, teknologi, status, alasan_penolakan, dibuat_pada) VALUES
    (
        'PRJ-001', 'MTR-001',
        'Sistem Antrean Layanan Klinik Terpadu',
        'Membangun backend dan antarmuka antrean pasien klinik multi-poli dengan pemantauan waktu tunggu secara langsung.',
        '2 Backend, 1 Frontend',
        ARRAY['go', 'postgresql', 'react'],
        'penuh', NULL, now() - interval '7 days'
    ),
    (
        'PRJ-002', 'MTR-002',
        'Dasbor Analitik Penjualan Ritel Harian',
        'Menyediakan ringkasan transaksi harian toko cabang beserta ekspor laporan otomatis untuk manajer operasional.',
        '1 Backend, 1 Frontend, 1 Data Analis',
        ARRAY['python', 'postgresql', 'nextjs'],
        'penuh', NULL, now() - interval '6 days'
    ),
    (
        'PRJ-003', 'MTR-001',
        'Platform Katalog Logistik Gudang Mikro',
        'Sistem manajemen stok gudang mikro dengan pelacakan barang masuk dan keluar serta API integrasi kurir lokal.',
        '2 Backend, 1 Frontend',
        ARRAY['go', 'postgresql', 'docker'],
        'terbit', NULL, now() - interval '5 days'
    ),
    (
        'PRJ-004', 'MTR-002',
        'Aplikasi Pelaporan Inventaris Lapangan',
        'Aplikasi pencatatan aset lapangan berbasis web dan API REST untuk petugas survei di lokasi terpencil.',
        '1 Backend, 1 Frontend, 1 QA',
        ARRAY['go', 'react', 'typescript'],
        'terbit', NULL, now() - interval '4 days'
    ),
    (
        'PRJ-005', 'MTR-003',
        'Portal Pembelajaran Interaktif Sekolah Daerah',
        'Portal penyaluran modul belajar daring ringan lengkap dengan kuis latihan dan pelacakan progres siswa.',
        '2 Backend, 1 Frontend',
        ARRAY['react', 'nodejs', 'postgresql'],
        'terbit', NULL, now() - interval '3 days'
    ),
    (
        'PRJ-006', 'MTR-001',
        'Otomasi Rekap Dokumen Pengadaan Internal',
        'Alat bantu pencatatan dan verifikasi berkas pengadaan barang internal agar tidak lagi dikerjakan lewat spreadsheet.',
        '2 Backend, 1 Frontend',
        ARRAY['go', 'postgresql'],
        'draf', NULL, now() - interval '2 days'
    ),
    (
        'PRJ-007', 'MTR-003',
        'Sistem Pemantauan Donasi Program Beasiswa',
        'Dasbor pencatatan dana donasi masuk dan penyaluran beasiswa mahasiswa per semester secara transparan.',
        '1 Backend, 1 Frontend, 1 UI/UX',
        ARRAY['python', 'react'],
        'diajukan', NULL, now() - interval '1 day'
    ),
    (
        'PRJ-008', 'MTR-002',
        'Ekosistem ERP Lengkap Multi-Cabang',
        'Membangun modul akuntansi, gudang, SDM, dan CRM sekaligus dalam satu aplikasi terintegrasi.',
        'Maksimal 4 orang',
        ARRAY['java', 'postgresql'],
        'ditolak', 'Ruang lingkup proyek terlalu luas untuk satu semester, mohon persempit target fitur utama.', now() - interval '5 days'
    ),
    (
        'PRJ-009', 'MTR-003',
        'Arsip Digital Surat Menyurat Yayasan',
        'Sistem pengarsipan surat masuk dan keluar yayasan beserta pencarian berbasis nomor arsip dan tanggal.',
        '1 Backend, 1 Frontend',
        ARRAY['php', 'mysql'],
        'ditutup', NULL, now() - interval '10 days'
    );

-- 5. Penugasan dan riwayat penugasan awal:
--    - CP-2026-1-01 -> PRJ-001 (diumumkan)
--    - CP-2026-1-02 -> PRJ-002 (draf)
--    - CP-2026-1-03 -> PRJ-004 (dibatalkan, sehingga kelompok dan proyeknya kembali tersedia)
--    - CP-2026-1-04 -> belum pernah ditugaskan
WITH koor AS (
    SELECT id_pengguna FROM pengguna WHERE identitas = 'KOOR01'
),
p_diumumkan AS (
    INSERT INTO penugasan (kode_kelompok, kode_proyek, status, alasan, ditetapkan_oleh, dibuat_pada, diumumkan_pada)
    SELECT 'CP-2026-1-01', 'PRJ-001', 'diumumkan', NULL, koor.id_pengguna, now() - interval '3 days', now() - interval '2 days'
    FROM koor
    RETURNING id_penugasan, ditetapkan_oleh
),
p_draf AS (
    INSERT INTO penugasan (kode_kelompok, kode_proyek, status, alasan, ditetapkan_oleh, dibuat_pada, diumumkan_pada)
    SELECT 'CP-2026-1-02', 'PRJ-002', 'draf', NULL, koor.id_pengguna, now() - interval '1 day', NULL
    FROM koor
    RETURNING id_penugasan, ditetapkan_oleh
),
p_batal AS (
    INSERT INTO penugasan (kode_kelompok, kode_proyek, status, alasan, ditetapkan_oleh, dibuat_pada, diumumkan_pada)
    SELECT 'CP-2026-1-03', 'PRJ-004', 'dibatalkan', 'Dialihkan ke proyek lain sesuai minat backend.', koor.id_pengguna, now() - interval '4 days', NULL
    FROM koor
    RETURNING id_penugasan, ditetapkan_oleh
)
INSERT INTO riwayat_penugasan (id_penugasan, aksi, dari_kode_proyek, ke_kode_proyek, alasan, oleh, waktu)
SELECT id_penugasan, 'buat', NULL, 'PRJ-001', NULL, ditetapkan_oleh, now() - interval '3 days' FROM p_diumumkan
UNION ALL
SELECT id_penugasan, 'umumkan', NULL, 'PRJ-001', NULL, ditetapkan_oleh, now() - interval '2 days' FROM p_diumumkan
UNION ALL
SELECT id_penugasan, 'buat', NULL, 'PRJ-002', NULL, ditetapkan_oleh, now() - interval '1 day' FROM p_draf
UNION ALL
SELECT id_penugasan, 'buat', NULL, 'PRJ-004', NULL, ditetapkan_oleh, now() - interval '4 days' FROM p_batal
UNION ALL
SELECT id_penugasan, 'batal', 'PRJ-004', NULL, 'Dialihkan ke proyek lain sesuai minat backend.', ditetapkan_oleh, now() - interval '3 days' FROM p_batal;

COMMIT;
