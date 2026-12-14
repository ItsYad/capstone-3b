import { useState } from 'react'
import { Link } from 'react-router-dom'
import { barisGagal } from '../../api/client'
import { unggahPenugasanMassal } from '../../api/penugasan'
import { LaporanBaris } from '../../components/LaporanBaris'
import { Banner } from '../../components/Keadaan'
import { PilihBerkas } from '../../components/PilihBerkas'
import { pesanGalat } from '../../components/pesanGalat'
import { useMutation } from '../../hooks/useMutation'

export default function MassalPage() {
  const [berkas, setBerkas] = useState<File | null>(null)
  const [dibuat, setDibuat] = useState<number | null>(null)
  const { jalankan, loading, error, reset } = useMutation(unggahPenugasanMassal)

  const kirim = async () => {
    if (!berkas) return
    setDibuat(null)
    reset()
    const h = await jalankan(berkas)
    if (h) {
      setDibuat(h.jumlah_dibuat)
      setBerkas(null)
    }
  }

  return (
    <section className="flex max-w-2xl flex-col gap-4">
      <Link to="/penugasan" className="text-base text-utama underline">
        &larr; Penugasan
      </Link>
      <h1 className="text-xl font-semibold">Penugasan massal (CSV)</h1>
      <p className="text-base text-teks-redup">
        Semua atau tidak sama sekali: bila ada satu baris bermasalah, tidak ada penugasan yang disimpan.
      </p>
      <PilihBerkas
        label="Berkas CSV"
        bantuan="Header: kode_kelompok,kode_proyek. Maksimal 1 MB."
        berkas={berkas}
        onPilih={setBerkas}
        labelKirim="Unggah"
        labelProses="Mengunggah..."
        proses={loading}
        onKirim={() => void kirim()}
      />
      {dibuat !== null && (
        <Banner info>
          {dibuat} penugasan dibuat sebagai draf. <Link to="/penugasan" className="underline">Lihat penugasan</Link>
        </Banner>
      )}
      {error && barisGagal(error).length > 0 && <LaporanBaris pesan={error.pesan} baris={barisGagal(error)} />}
      {error && barisGagal(error).length === 0 && <Banner>{pesanGalat(error)}</Banner>}
    </section>
  )
}
