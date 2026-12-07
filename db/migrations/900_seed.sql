CREATE EXTENSION IF NOT EXISTS pgcrypto;

BEGIN;

INSERT INTO pengguna (identitas, nama, email, peran, kata_sandi_hash) VALUES
    ('KOOR01', 'Koordinator Capstone', 'koordinator@if.its.test', 'koordinator', crypt('rahasia123', gen_salt('bf', 10))),
    ('RWS', 'Dr. Ratna Widyasari, S.Kom., M.Kom.', 'rws@if.its.test', 'dosen', crypt('rahasia123', gen_salt('bf', 10))),
    ('HPR', 'Hendra Prasetyo, S.T., M.T.', 'hpr@if.its.test', 'dosen', crypt('rahasia123', gen_salt('bf', 10))),
    ('ANK', 'Dr. Ayu Nirmala Kusumo, S.Kom., M.Sc.', 'ank@if.its.test', 'dosen', crypt('rahasia123', gen_salt('bf', 10))),
    ('BSW', 'Bagus Santoso Wibowo, S.Kom., M.Kom.', 'bsw@if.its.test', 'dosen', crypt('rahasia123', gen_salt('bf', 10))),
    ('DLM', 'Prof. Dr. Dewi Lestari Mahendra, S.Kom., M.T.', 'dlm@if.its.test', 'dosen', crypt('rahasia123', gen_salt('bf', 10))),
    ('FAR', 'Fikri Arrasyid, S.Kom., M.Cs.', 'far@if.its.test', 'dosen', crypt('rahasia123', gen_salt('bf', 10))),
    ('SHN', 'Dr. Sinta Hapsari Nugraha, S.T., M.Kom.', 'shn@if.its.test', 'dosen', crypt('rahasia123', gen_salt('bf', 10))),
    ('YGP', 'Yudha Galih Pamungkas, S.Kom., M.Sc.', 'ygp@if.its.test', 'dosen', crypt('rahasia123', gen_salt('bf', 10))),
    ('MTR-001', 'Bank Arta Nusantara', 'capstone@artanusantara.test', 'mitra', crypt('rahasia123', gen_salt('bf', 10))),
    ('MTR-002', 'Perpustakaan Kampus Sepuluh', 'capstone@perpus-kampus.test', 'mitra', crypt('rahasia123', gen_salt('bf', 10))),
    ('MTR-003', 'Kirana Event Organizer', 'capstone@kiranaevent.test', 'mitra', crypt('rahasia123', gen_salt('bf', 10))),
    ('MTR-004', 'Bank Daerah Samudra', 'capstone@bds.test', 'mitra', crypt('rahasia123', gen_salt('bf', 10))),
    ('MTR-005', 'Otoritas Regulasi Nusa', 'capstone@orn.test', 'mitra', crypt('rahasia123', gen_salt('bf', 10))),
    ('MTR-006', 'Logistik Rantai Nusantara', 'capstone@lrn.test', 'mitra', crypt('rahasia123', gen_salt('bf', 10))),
    ('MTR-007', 'Direktorat Teknologi Informasi Kampus', 'capstone@dti-kampus.test', 'mitra', crypt('rahasia123', gen_salt('bf', 10))),
    ('MTR-008', 'Direktorat Kemahasiswaan Kampus', 'capstone@ditmawa-kampus.test', 'mitra', crypt('rahasia123', gen_salt('bf', 10))),
    ('MTR-009', 'Pusat Layanan Kesehatan Kampus', 'capstone@plk-kampus.test', 'mitra', crypt('rahasia123', gen_salt('bf', 10))),
    ('MTR-010', 'Laboratorium Rekayasa Perangkat Lunak', 'capstone@lab-rpl.test', 'mitra', crypt('rahasia123', gen_salt('bf', 10))),
    ('MTR-011', 'Departemen Informatika', 'capstone@dept-if.test', 'mitra', crypt('rahasia123', gen_salt('bf', 10))),
    ('MTR-012', 'Tambang Batu Bara Mulia', 'capstone@tbbm.test', 'mitra', crypt('rahasia123', gen_salt('bf', 10))),
    ('5025219273', 'Galih Hidayat', 'galih.hidayat.273@student.its.test', 'mahasiswa', crypt('rahasia123', gen_salt('bf', 10))),
    ('5025229205', 'Ilham Puspita', 'ilham.puspita.205@student.its.test', 'mahasiswa', crypt('rahasia123', gen_salt('bf', 10))),
    ('5025239012', 'Raka Puspita', 'raka.puspita.012@student.its.test', 'mahasiswa', crypt('rahasia123', gen_salt('bf', 10))),
    ('5025239029', 'Oki Maharani', 'oki.maharani.029@student.its.test', 'mahasiswa', crypt('rahasia123', gen_salt('bf', 10))),
    ('5025239030', 'Gita Febriani', 'gita.febriani.030@student.its.test', 'mahasiswa', crypt('rahasia123', gen_salt('bf', 10))),
    ('5025239055', 'Yoga Kusuma', 'yoga.kusuma.055@student.its.test', 'mahasiswa', crypt('rahasia123', gen_salt('bf', 10))),
    ('5025239072', 'Wulan Pratama', 'wulan.pratama.072@student.its.test', 'mahasiswa', crypt('rahasia123', gen_salt('bf', 10))),
    ('5025239083', 'Jati Damayanti', 'jati.damayanti.083@student.its.test', 'mahasiswa', crypt('rahasia123', gen_salt('bf', 10))),
    ('5025239088', 'Intan Damayanti', 'intan.damayanti.088@student.its.test', 'mahasiswa', crypt('rahasia123', gen_salt('bf', 10))),
    ('5025239126', 'Ulya Mahendra', 'ulya.mahendra.126@student.its.test', 'mahasiswa', crypt('rahasia123', gen_salt('bf', 10))),
    ('5025239140', 'Kevin Ramadhan', 'kevin.ramadhan.140@student.its.test', 'mahasiswa', crypt('rahasia123', gen_salt('bf', 10))),
    ('5025239160', 'Nurul Mahendra', 'nurul.mahendra.160@student.its.test', 'mahasiswa', crypt('rahasia123', gen_salt('bf', 10))),
    ('5025239165', 'Nadia Wardhana', 'nadia.wardhana.165@student.its.test', 'mahasiswa', crypt('rahasia123', gen_salt('bf', 10))),
    ('5025239195', 'Kemal Kusuma', 'kemal.kusuma.195@student.its.test', 'mahasiswa', crypt('rahasia123', gen_salt('bf', 10))),
    ('5025239197', 'Elang Wardhana', 'elang.wardhana.197@student.its.test', 'mahasiswa', crypt('rahasia123', gen_salt('bf', 10))),
    ('5025239198', 'Jihan Anindita', 'jihan.anindita.198@student.its.test', 'mahasiswa', crypt('rahasia123', gen_salt('bf', 10))),
    ('5025239209', 'Mahesa Ramadhan', 'mahesa.ramadhan.209@student.its.test', 'mahasiswa', crypt('rahasia123', gen_salt('bf', 10))),
    ('5025239227', 'Prasetya Syahputra', 'prasetya.syahputra.227@student.its.test', 'mahasiswa', crypt('rahasia123', gen_salt('bf', 10))),
    ('5025239232', 'Vino Larasati', 'vino.larasati.232@student.its.test', 'mahasiswa', crypt('rahasia123', gen_salt('bf', 10))),
    ('5025239233', 'Fitri Firmansyah', 'fitri.firmansyah.233@student.its.test', 'mahasiswa', crypt('rahasia123', gen_salt('bf', 10))),
    ('5025239237', 'Laras Wardhana', 'laras.wardhana.237@student.its.test', 'mahasiswa', crypt('rahasia123', gen_salt('bf', 10))),
    ('5025239239', 'Arga Santoso', 'arga.santoso.239@student.its.test', 'mahasiswa', crypt('rahasia123', gen_salt('bf', 10))),
    ('5025239252', 'Nabila Kartika', 'nabila.kartika.252@student.its.test', 'mahasiswa', crypt('rahasia123', gen_salt('bf', 10))),
    ('5025239258', 'Sekar Anindita', 'sekar.anindita.258@student.its.test', 'mahasiswa', crypt('rahasia123', gen_salt('bf', 10))),
    ('5025239262', 'Mirza Syahputra', 'mirza.syahputra.262@student.its.test', 'mahasiswa', crypt('rahasia123', gen_salt('bf', 10))),
    ('5025239269', 'Zahira Utami', 'zahira.utami.269@student.its.test', 'mahasiswa', crypt('rahasia123', gen_salt('bf', 10))),
    ('5025239284', 'Aurelia Paramitha', 'aurelia.paramitha.284@student.its.test', 'mahasiswa', crypt('rahasia123', gen_salt('bf', 10))),
    ('5025239291', 'Bening Anindita', 'bening.anindita.291@student.its.test', 'mahasiswa', crypt('rahasia123', gen_salt('bf', 10))),
    ('5025239296', 'Salsabila Rahmawati', 'salsabila.rahmawati.296@student.its.test', 'mahasiswa', crypt('rahasia123', gen_salt('bf', 10))),
    ('5025239300', 'Lintang Ma''ruf Hakim', 'lintang.hakim.300@student.its.test', 'mahasiswa', crypt('rahasia123', gen_salt('bf', 10))),
    ('5025239303', 'Qonita Saraswati', 'qonita.saraswati.303@student.its.test', 'mahasiswa', crypt('rahasia123', gen_salt('bf', 10))),
    ('5025239305', 'Rara Santoso', 'rara.santoso.305@student.its.test', 'mahasiswa', crypt('rahasia123', gen_salt('bf', 10))),
    ('5025239307', 'Rizal Maharani', 'rizal.maharani.307@student.its.test', 'mahasiswa', crypt('rahasia123', gen_salt('bf', 10))),
    ('5025239312', 'Hanum Kusuma', 'hanum.kusuma.312@student.its.test', 'mahasiswa', crypt('rahasia123', gen_salt('bf', 10))),
    ('5025239317', 'Taufan Mahendra', 'taufan.mahendra.317@student.its.test', 'mahasiswa', crypt('rahasia123', gen_salt('bf', 10))),
    ('5025239320', 'Citra Prakoso', 'citra.prakoso.320@student.its.test', 'mahasiswa', crypt('rahasia123', gen_salt('bf', 10))),
    ('5025239342', 'Satria Kartika', 'satria.kartika.342@student.its.test', 'mahasiswa', crypt('rahasia123', gen_salt('bf', 10))),
    ('5025239344', 'Putri Utami', 'putri.utami.344@student.its.test', 'mahasiswa', crypt('rahasia123', gen_salt('bf', 10))),
    ('5025239362', 'Kirana Nur''aini Pratama', 'kirana.pratama.362@student.its.test', 'mahasiswa', crypt('rahasia123', gen_salt('bf', 10))),
    ('5025239369', 'Dimas Firmansyah', 'dimas.firmansyah.369@student.its.test', 'mahasiswa', crypt('rahasia123', gen_salt('bf', 10))),
    ('5025239371', 'Bima Ayu Adiwijaya', 'bima.adiwijaya.371@student.its.test', 'mahasiswa', crypt('rahasia123', gen_salt('bf', 10))),
    ('5025239379', 'Danu Paramitha', 'danu.paramitha.379@student.its.test', 'mahasiswa', crypt('rahasia123', gen_salt('bf', 10)));

INSERT INTO mitra (kode_mitra, nama, kontak_email, deskripsi, status) VALUES
    ('MTR-001', 'Bank Arta Nusantara', 'capstone@artanusantara.test', NULL, 'aktif'),
    ('MTR-002', 'Perpustakaan Kampus Sepuluh', 'capstone@perpus-kampus.test', NULL, 'aktif'),
    ('MTR-003', 'Kirana Event Organizer', 'capstone@kiranaevent.test', NULL, 'aktif'),
    ('MTR-004', 'Bank Daerah Samudra', 'capstone@bds.test', NULL, 'aktif'),
    ('MTR-005', 'Otoritas Regulasi Nusa', 'capstone@orn.test', NULL, 'aktif'),
    ('MTR-006', 'Logistik Rantai Nusantara', 'capstone@lrn.test', NULL, 'aktif'),
    ('MTR-007', 'Direktorat Teknologi Informasi Kampus', 'capstone@dti-kampus.test', NULL, 'aktif'),
    ('MTR-008', 'Direktorat Kemahasiswaan Kampus', 'capstone@ditmawa-kampus.test', NULL, 'aktif'),
    ('MTR-009', 'Pusat Layanan Kesehatan Kampus', 'capstone@plk-kampus.test', NULL, 'aktif'),
    ('MTR-010', 'Laboratorium Rekayasa Perangkat Lunak', 'capstone@lab-rpl.test', NULL, 'aktif'),
    ('MTR-011', 'Departemen Informatika', 'capstone@dept-if.test', NULL, 'aktif'),
    ('MTR-012', 'Tambang Batu Bara Mulia', 'capstone@tbbm.test', NULL, 'aktif');

INSERT INTO kelompok (kode_kelompok, nama_kelompok, pembimbing) VALUES
    ('CP-2026-1-01', 'Tim 01', 'RWS'),
    ('CP-2026-1-02', 'Tim 02', 'HPR'),
    ('CP-2026-1-03', 'Tim 03', 'ANK'),
    ('CP-2026-1-04', 'Tim 04', 'RWS'),
    ('CP-2026-1-05', 'Tim 05', 'BSW'),
    ('CP-2026-1-06', 'Tim 06', 'HPR'),
    ('CP-2026-1-07', 'Tim 07', 'ANK'),
    ('CP-2026-1-08', 'Tim 08', 'FAR'),
    ('CP-2026-1-09', 'Tim 09', 'BSW');

-- 4. Anggota kelompok (41 anggota dari data-seed/anggota_kelompok.csv; 1 mahasiswa belum berkelompok: 5025229205)
INSERT INTO anggota_kelompok (kode_kelompok, nrp, peran_tim, angkatan) VALUES
    ('CP-2026-1-01', '5025239233', NULL, 2023),
    ('CP-2026-1-01', '5025239160', NULL, 2023),
    ('CP-2026-1-01', '5025239126', NULL, 2023),
    ('CP-2026-1-01', '5025239291', NULL, 2023),
    ('CP-2026-1-01', '5025239195', NULL, 2023),
    ('CP-2026-1-02', '5025239300', NULL, 2023),
    ('CP-2026-1-02', '5025239055', NULL, 2023),
    ('CP-2026-1-02', '5025239312', NULL, 2023),
    ('CP-2026-1-02', '5025239140', NULL, 2023),
    ('CP-2026-1-02', '5025219273', NULL, 2021),
    ('CP-2026-1-03', '5025239072', NULL, 2023),
    ('CP-2026-1-03', '5025239307', NULL, 2023),
    ('CP-2026-1-03', '5025239258', NULL, 2023),
    ('CP-2026-1-03', '5025239165', NULL, 2023),
    ('CP-2026-1-04', '5025239088', NULL, 2023),
    ('CP-2026-1-04', '5025239083', NULL, 2023),
    ('CP-2026-1-04', '5025239303', NULL, 2023),
    ('CP-2026-1-04', '5025239362', NULL, 2023),
    ('CP-2026-1-04', '5025239252', NULL, 2023),
    ('CP-2026-1-05', '5025239209', NULL, 2023),
    ('CP-2026-1-05', '5025239029', NULL, 2023),
    ('CP-2026-1-05', '5025239237', NULL, 2023),
    ('CP-2026-1-05', '5025239197', NULL, 2023),
    ('CP-2026-1-05', '5025239296', NULL, 2023),
    ('CP-2026-1-06', '5025239227', NULL, 2023),
    ('CP-2026-1-06', '5025239305', NULL, 2023),
    ('CP-2026-1-06', '5025239344', NULL, 2023),
    ('CP-2026-1-06', '5025239342', NULL, 2023),
    ('CP-2026-1-06', '5025239284', NULL, 2023),
    ('CP-2026-1-07', '5025239262', NULL, 2023),
    ('CP-2026-1-07', '5025239317', NULL, 2023),
    ('CP-2026-1-07', '5025239379', NULL, 2023),
    ('CP-2026-1-07', '5025239320', NULL, 2023),
    ('CP-2026-1-08', '5025239232', NULL, 2023),
    ('CP-2026-1-08', '5025239239', NULL, 2023),
    ('CP-2026-1-08', '5025239030', NULL, 2023),
    ('CP-2026-1-08', '5025239012', NULL, 2023),
    ('CP-2026-1-09', '5025239369', NULL, 2023),
    ('CP-2026-1-09', '5025239269', NULL, 2023),
    ('CP-2026-1-09', '5025239198', NULL, 2023),
    ('CP-2026-1-09', '5025239371', NULL, 2023);

INSERT INTO proyek (kode_proyek, kode_mitra, judul, deskripsi, kebutuhan_tim, teknologi, status, alasan_penolakan, dibuat_pada) VALUES
    ('PRJ-2026-1-001', 'MTR-001', 'Dasbor Monitoring Kinerja Unit Kerja Operasional', 'Dasbor Monitoring Kinerja Unit Kerja Operasional. Lingkup awal: target KPI, realisasi cabang, peringatan deviasi, rekomendasi intervensi, dan ekspor laporan. Mitra menyediakan narasumber dan data contoh selama semester 2026-1.', NULL, ARRAY['go', 'postgresql', 'react', 'python'], 'penuh', NULL, now() - interval '19 days'),
    ('PRJ-2026-1-002', 'MTR-002', 'Modernisasi Layanan Bebas Pustaka Mahasiswa', 'Modernisasi Layanan Bebas Pustaka Mahasiswa. Lingkup awal: verifikasi bebas pustaka, peminjaman, notifikasi denda, riwayat pinjam, dan dasbor petugas. Mitra menyediakan narasumber dan data contoh selama semester 2026-1.', NULL, ARRAY['laravel', 'mysql', 'vue'], 'penuh', NULL, now() - interval '18 days'),
    ('PRJ-2026-1-003', 'MTR-003', 'Check-in Tamu Acara yang Tetap Berjalan Tanpa Internet', 'Check-in Tamu Acara yang Tetap Berjalan Tanpa Internet. Lingkup awal: scan QR, sinkronisasi offline, daftar tamu, undangan digital, dan check-in manual. Mitra menyediakan narasumber dan data contoh selama semester 2026-1.', NULL, ARRAY['go', 'sqlite', 'react-native'], 'penuh', NULL, now() - interval '17 days'),
    ('PRJ-2026-1-004', 'MTR-004', 'Deteksi Dini Kebocoran Data dan Phishing dari Sumber Terbuka', 'Deteksi Dini Kebocoran Data dan Phishing dari Sumber Terbuka. Lingkup awal: crawler sumber terbuka, pencocokan domain mirip, notifikasi SOC, dasbor peringatan, dan laporan insiden. Mitra menyediakan narasumber dan data contoh selama semester 2026-1.', NULL, ARRAY['python', 'elasticsearch', 'react'], 'penuh', NULL, now() - interval '16 days'),
    ('PRJ-2026-1-005', 'MTR-005', 'Harmonisasi dan Analisis Regulasi Otomatis', 'Harmonisasi dan Analisis Regulasi Otomatis. Lingkup awal: unggah dokumen, ringkasan regulasi, pencarian semantik, draf tanggapan, dan ekspor analisis. Mitra menyediakan narasumber dan data contoh selama semester 2026-1.', NULL, ARRAY['python', 'fastapi', 'postgresql', 'react'], 'penuh', NULL, now() - interval '15 days'),
    ('PRJ-2026-1-006', 'MTR-006', 'Penguatan Keamanan Platform Rantai Pasok', 'Penguatan Keamanan Platform Rantai Pasok. Lingkup awal: manajemen identitas, audit log, integrasi pesan, portal admin, dan pemantauan keamanan. Mitra menyediakan narasumber dan data contoh selama semester 2026-1.', NULL, ARRAY['go', 'kafka', 'postgresql', 'nextjs'], 'penuh', NULL, now() - interval '14 days'),
    ('PRJ-2026-1-007', 'MTR-007', 'Presensi Rapat Digital pada Portal Kampus Mobile', 'Presensi Rapat Digital pada Portal Kampus Mobile. Lingkup awal: QR dinamis, validasi lokasi, rekap presensi, notifikasi rapat, dan login SSO. Mitra menyediakan narasumber dan data contoh selama semester 2026-1.', NULL, ARRAY['go', 'postgresql', 'react-native'], 'penuh', NULL, now() - interval '13 days'),
    ('PRJ-2026-1-008', 'MTR-008', 'Modernisasi Sistem Pengajuan Beasiswa', 'Modernisasi Sistem Pengajuan Beasiswa. Lingkup awal: pendaftaran beasiswa, verifikasi berkas, seleksi penerima, pengumuman, dan dasbor admin. Mitra menyediakan narasumber dan data contoh selama semester 2026-1.', NULL, ARRAY['laravel', 'postgresql', 'livewire'], 'penuh', NULL, now() - interval '12 days'),
    ('PRJ-2026-1-009', 'MTR-009', 'Layanan Konseling Kesehatan Mental Terintegrasi', 'Layanan Konseling Kesehatan Mental Terintegrasi. Lingkup awal: informed consent, skrining awal, jadwal konseling, rujukan antar-unit, dan catatan konselor. Mitra menyediakan narasumber dan data contoh selama semester 2026-1.', NULL, ARRAY['go', 'postgresql', 'react'], 'terbit', NULL, now() - interval '11 days'),
    ('PRJ-2026-1-010', 'MTR-008', 'Satuan Kredit Ekstrakurikuler Berbasis Kompetensi', 'Satuan Kredit Ekstrakurikuler Berbasis Kompetensi. Lingkup awal: pemetaan kompetensi, riwayat kegiatan, grafik radar, rekap agregat, dan verifikasi kegiatan. Mitra menyediakan narasumber dan data contoh selama semester 2026-1.', NULL, ARRAY['go', 'postgresql', 'react'], 'terbit', NULL, now() - interval '10 days'),
    ('PRJ-2026-1-011', 'MTR-010', 'Sistem User Acceptance Testing Berbasis Kuesioner TAM', 'Sistem User Acceptance Testing Berbasis Kuesioner TAM. Lingkup awal: skenario uji, kuesioner TAM, laporan UAT, undangan penguji, dan analisis skor. Mitra menyediakan narasumber dan data contoh selama semester 2026-1.', NULL, ARRAY['node', 'postgresql', 'react'], 'terbit', NULL, now() - interval '9 days'),
    ('PRJ-2026-1-012', 'MTR-011', 'Presensi dan Analisis Keterlibatan Kelas Berbasis Citra', 'Presensi dan Analisis Keterlibatan Kelas Berbasis Citra. Lingkup awal: pendaftaran wajah, deteksi kehadiran, skor keterlibatan, rekap dosen, dan persetujuan data. Mitra menyediakan narasumber dan data contoh selama semester 2026-1.', NULL, ARRAY['python', 'opencv', 'fastapi', 'react'], 'terbit', NULL, now() - interval '8 days'),
    ('PRJ-2026-1-013', 'MTR-012', 'Pemantauan Lereng dan Kualitas Air Tambang dari Citra Satelit', 'Pemantauan Lereng dan Kualitas Air Tambang dari Citra Satelit. Lingkup awal: deformasi lereng, deteksi banjir, estimasi TSS, peta GIS, dan laporan berkala. Mitra menyediakan narasumber dan data contoh selama semester 2026-1.', NULL, ARRAY['python', 'postgis', 'react'], 'terbit', NULL, now() - interval '7 days'),
    ('PRJ-2026-1-014', 'MTR-012', 'Diagnostik Kinerja Alat Berat dan Efisiensi Bahan Bakar', 'Diagnostik Kinerja Alat Berat dan Efisiensi Bahan Bakar. Lingkup awal: penyelarasan data, jam kerja alat, konsumsi BBM, dasbor bukti, dan ambang peringatan. Mitra menyediakan narasumber dan data contoh selama semester 2026-1.', NULL, ARRAY['python', 'postgresql', 'react'], 'terbit', NULL, now() - interval '6 days'),
    ('PRJ-2026-1-015', 'MTR-005', 'Basis Pengetahuan Cerdas untuk Dokumen Internal', 'Basis Pengetahuan Cerdas untuk Dokumen Internal. Lingkup awal: ingesti dokumen, ekstraksi teks, pencarian vektor, manajemen koleksi, dan hak akses. Mitra menyediakan narasumber dan data contoh selama semester 2026-1.', NULL, ARRAY['python', 'pgvector', 'react'], 'terbit', NULL, now() - interval '5 days'),
    ('PRJ-2026-1-016', 'MTR-007', 'Verifikasi Kendaraan pada Layanan Parkir Kampus', 'Verifikasi Kendaraan pada Layanan Parkir Kampus. Lingkup awal: baca plat nomor, pencocokan registrasi, aplikasi petugas, dasbor anomali, dan log akses. Mitra menyediakan narasumber dan data contoh selama semester 2026-1.', NULL, ARRAY['python', 'go', 'postgresql', 'flutter'], 'draf', NULL, now() - interval '4 days'),
    ('PRJ-2026-1-017', 'MTR-006', 'Modul Keuangan Platform Rantai Pasok', 'Modul Keuangan Platform Rantai Pasok. Lingkup awal: pencatatan transaksi, pembayaran daring, asuransi pengiriman, rekonsiliasi, dan laporan keuangan. Mitra menyediakan narasumber dan data contoh selama semester 2026-1.', NULL, ARRAY['go', 'postgresql', 'nextjs'], 'diajukan', NULL, now() - interval '3 days'),
    ('PRJ-2026-1-018', 'MTR-007', 'Skor Keamanan Ruang Berbasis Proteksi Kebakaran', 'Skor Keamanan Ruang Berbasis Proteksi Kebakaran. Lingkup awal: checklist proteksi, skor okupansi, peta risiko, jadwal inspeksi, dan laporan gedung. Mitra menyediakan narasumber dan data contoh selama semester 2026-1.', NULL, ARRAY['go', 'postgresql', 'react'], 'ditolak', 'Ruang lingkup fitur proteksi dan pemetaan risiko perlu diperjelas agar realistis dalam satu semester.', now() - interval '2 days');

WITH koor AS (
    SELECT id_pengguna FROM pengguna WHERE identitas = 'KOOR01'
),
p_diumumkan AS (
    INSERT INTO penugasan (kode_kelompok, kode_proyek, status, alasan, ditetapkan_oleh, dibuat_pada, diumumkan_pada)
    SELECT v.kode_kelompok, v.kode_proyek, 'diumumkan', NULL, koor.id_pengguna, now() - interval '3 days', now() - interval '2 days'
    FROM koor, (VALUES
        ('CP-2026-1-01', 'PRJ-2026-1-001'),
        ('CP-2026-1-02', 'PRJ-2026-1-002'),
        ('CP-2026-1-03', 'PRJ-2026-1-003'),
        ('CP-2026-1-04', 'PRJ-2026-1-004'),
        ('CP-2026-1-05', 'PRJ-2026-1-005'),
        ('CP-2026-1-06', 'PRJ-2026-1-006'),
        ('CP-2026-1-07', 'PRJ-2026-1-007')
    ) AS v(kode_kelompok, kode_proyek)
    RETURNING id_penugasan, kode_proyek, ditetapkan_oleh
),
p_draf AS (
    INSERT INTO penugasan (kode_kelompok, kode_proyek, status, alasan, ditetapkan_oleh, dibuat_pada, diumumkan_pada)
    SELECT 'CP-2026-1-08', 'PRJ-2026-1-008', 'draf', NULL, koor.id_pengguna, now() - interval '1 day', NULL
    FROM koor
    RETURNING id_penugasan, kode_proyek, ditetapkan_oleh
),
p_batal AS (
    INSERT INTO penugasan (kode_kelompok, kode_proyek, status, alasan, ditetapkan_oleh, dibuat_pada, diumumkan_pada)
    SELECT 'CP-2026-1-09', 'PRJ-2026-1-009', 'dibatalkan', 'Kelompok mengajukan peninjauan ulang kecocokan proyek.', koor.id_pengguna, now() - interval '4 days', NULL
    FROM koor
    RETURNING id_penugasan, kode_proyek, ditetapkan_oleh
)
INSERT INTO riwayat_penugasan (id_penugasan, aksi, dari_kode_proyek, ke_kode_proyek, alasan, oleh, waktu)
SELECT id_penugasan, 'buat', NULL, kode_proyek, NULL, ditetapkan_oleh, now() - interval '3 days' FROM p_diumumkan
UNION ALL
SELECT id_penugasan, 'umumkan', NULL, kode_proyek, NULL, ditetapkan_oleh, now() - interval '2 days' FROM p_diumumkan
UNION ALL
SELECT id_penugasan, 'buat', NULL, kode_proyek, NULL, ditetapkan_oleh, now() - interval '1 day' FROM p_draf
UNION ALL
SELECT id_penugasan, 'buat', NULL, kode_proyek, NULL, ditetapkan_oleh, now() - interval '4 days' FROM p_batal
UNION ALL
SELECT id_penugasan, 'batal', kode_proyek, NULL, 'Kelompok mengajukan peninjauan ulang kecocokan proyek.', ditetapkan_oleh, now() - interval '3 days' FROM p_batal;

COMMIT;
