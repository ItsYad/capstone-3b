CREATE INDEX idx_kelompok_pembimbing ON kelompok(pembimbing);

CREATE INDEX idx_proyek_status    ON proyek(status);
CREATE INDEX idx_proyek_mitra     ON proyek(kode_mitra);
CREATE INDEX idx_proyek_teknologi ON proyek USING GIN (teknologi);

-- Satu kelompok maksimal memiliki satu penugasan aktif, dan satu proyek maksimal satu kelompok aktif.
CREATE UNIQUE INDEX uq_penugasan_aktif
    ON penugasan(kode_kelompok)
    WHERE status <> 'dibatalkan';

CREATE UNIQUE INDEX uq_penugasan_proyek_aktif
    ON penugasan(kode_proyek)
    WHERE status <> 'dibatalkan';

-- Riwayat penugasan bersifat append-only (hanya boleh bertambah).
CREATE FUNCTION tolak_ubah_riwayat() RETURNS trigger AS $$
BEGIN
    RAISE EXCEPTION 'riwayat_penugasan hanya boleh bertambah';
END
$$ LANGUAGE plpgsql;

CREATE TRIGGER riwayat_hanya_bertambah
    BEFORE UPDATE OR DELETE ON riwayat_penugasan
    FOR EACH ROW EXECUTE FUNCTION tolak_ubah_riwayat();
