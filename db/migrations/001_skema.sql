CREATE TABLE pengguna (
    id_pengguna     SERIAL PRIMARY KEY,
    identitas       VARCHAR(30)  NOT NULL UNIQUE,
    nama            VARCHAR(100) NOT NULL,
    email           VARCHAR(120) NOT NULL UNIQUE,
    peran           VARCHAR(12)  NOT NULL
                    CHECK (peran IN ('mahasiswa', 'dosen', 'mitra', 'koordinator')),
    kata_sandi_hash VARCHAR(100) NOT NULL
);

CREATE TABLE mitra (
    kode_mitra   VARCHAR(30)  PRIMARY KEY REFERENCES pengguna(identitas),
    nama         VARCHAR(100) NOT NULL,
    kontak_email VARCHAR(120) NOT NULL,
    deskripsi    TEXT,
    status       VARCHAR(10)  NOT NULL DEFAULT 'aktif'
                 CHECK (status IN ('aktif', 'nonaktif'))
);

CREATE TABLE kelompok (
    kode_kelompok VARCHAR(20)  PRIMARY KEY,
    nama_kelompok VARCHAR(100) NOT NULL,
    pembimbing    VARCHAR(30)  REFERENCES pengguna(identitas)
);

CREATE TABLE anggota_kelompok (
    kode_kelompok VARCHAR(20) NOT NULL REFERENCES kelompok(kode_kelompok) ON DELETE CASCADE,
    nrp           VARCHAR(30) NOT NULL UNIQUE REFERENCES pengguna(identitas),
    peran_tim     VARCHAR(30),
    angkatan      SMALLINT CHECK (angkatan BETWEEN 2000 AND 2100),
    PRIMARY KEY (kode_kelompok, nrp)
);

CREATE TABLE proyek (
    kode_proyek      VARCHAR(20)  PRIMARY KEY,
    kode_mitra       VARCHAR(30)  NOT NULL REFERENCES mitra(kode_mitra),
    judul            VARCHAR(150) NOT NULL,
    deskripsi        TEXT NOT NULL CHECK (char_length(deskripsi) BETWEEN 20 AND 2000),
    kebutuhan_tim    TEXT CHECK (char_length(kebutuhan_tim) <= 500),
    teknologi        TEXT[] NOT NULL DEFAULT '{}' CHECK (cardinality(teknologi) <= 10),
    status           VARCHAR(10) NOT NULL DEFAULT 'draf'
                     CHECK (status IN ('draf', 'diajukan', 'terbit', 'ditolak', 'penuh', 'ditutup')),
    alasan_penolakan TEXT,
    dibuat_pada      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE penugasan (
    id_penugasan    BIGSERIAL PRIMARY KEY,
    kode_kelompok   VARCHAR(20) NOT NULL REFERENCES kelompok(kode_kelompok),
    kode_proyek     VARCHAR(20) NOT NULL REFERENCES proyek(kode_proyek),
    status          VARCHAR(10) NOT NULL DEFAULT 'draf'
                    CHECK (status IN ('draf', 'diumumkan', 'dibatalkan')),
    alasan          TEXT,
    ditetapkan_oleh INT NOT NULL REFERENCES pengguna(id_pengguna),
    dibuat_pada     TIMESTAMPTZ NOT NULL DEFAULT now(),
    diumumkan_pada  TIMESTAMPTZ,
    CHECK (status <> 'diumumkan' OR diumumkan_pada IS NOT NULL)
);

CREATE TABLE riwayat_penugasan (
    id_riwayat       BIGSERIAL PRIMARY KEY,
    id_penugasan     BIGINT NOT NULL REFERENCES penugasan(id_penugasan),
    aksi             VARCHAR(10) NOT NULL
                     CHECK (aksi IN ('buat', 'tetapkan', 'pindah', 'batal', 'umumkan')),
    dari_kode_proyek VARCHAR(20) REFERENCES proyek(kode_proyek),
    ke_kode_proyek   VARCHAR(20) REFERENCES proyek(kode_proyek),
    alasan           TEXT,
    oleh             INT NOT NULL REFERENCES pengguna(id_pengguna),
    waktu            TIMESTAMPTZ NOT NULL DEFAULT now()
);
