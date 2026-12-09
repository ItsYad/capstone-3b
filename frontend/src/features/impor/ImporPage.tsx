import { useState } from 'react'
import { impor, type JenisImpor } from '../../api/impor'
import { LaporanBaris } from '../../components/LaporanBaris'
import { Banner } from '../../components/Keadaan'
import { PilihBerkas } from '../../components/PilihBerkas'
import { pesanGalat } from '../../components/pesanGalat'
import { useMutation } from '../../hooks/useMutation'

const jenisImpor: { jenis: JenisImpor; label: string; kolom: string }[] = [
  { jenis: 'pengguna', label: 'Pengguna', kolom: 'identitas,nama,email,peran,kata_sandi' },
  { jenis: 'mitra', label: 'Mitra', kolom: 'kode_mitra,nama,kontak_email' },
  { jenis: 'kelompok', label: 'Kelompok', kolom: 'kode_kelompok,nama,pembimbing' },
  { jenis: 'anggota', label: 'Anggota kelompok', kolom: 'kode_kelompok,nrp,nama,angkatan (angkatan opsional)' },
]

export default function ImporPage() {
  const [jenis, setJenis] = useState<JenisImpor>('pengguna')
  const [berkas, setBerkas] = useState<File | null>(null)
  const [hasil, setHasil] = useState<{ diproses: number; dibuat: number; diperbarui: number } | null>(null)
  const { jalankan, loading, error, reset } = useMutation(impor)
  const aktif = jenisImpor.find((j) => j.jenis === jenis)!

  const kirim = async () => {
    if (!berkas) return
    setHasil(null)
    reset()
    const h = await jalankan(jenis, berkas)
    if (h) {
      setHasil(h)
      setBerkas(null)
    }
  }

  return (
    <section className="flex max-w-2xl flex-col gap-4">
      <h1 className="text-xl font-semibold">Impor CSV</h1>
      <label className="flex flex-col gap-1 text-base font-medium text-utama">
        Jenis data
        <select
          value={jenis}
          onChange={(e) => {
            setJenis(e.target.value as JenisImpor)
            setHasil(null)
            reset()
          }}
          className="rounded-lg border border-garis bg-white px-3 py-2 font-normal"
        >
          {jenisImpor.map((j) => (
            <option key={j.jenis} value={j.jenis}>
              {j.label}
            </option>
          ))}
        </select>
      </label>
      <p className="text-base text-teks-redup">Satu baris salah menggagalkan seluruh impor. Impor idempoten: baris yang sudah ada diperbarui, bukan digandakan.</p>
      <PilihBerkas
        label="Berkas CSV"
        bantuan={`Kolom: ${aktif.kolom}. Maksimal 1 MB.`}
        berkas={berkas}
        onPilih={setBerkas}
        labelKirim="Impor"
        labelProses="Mengimpor..."
        proses={loading}
        onKirim={() => void kirim()}
      />
      {hasil && (
        <Banner info>
          {hasil.diproses} baris diproses: {hasil.dibuat} dibuat, {hasil.diperbarui} diperbarui.
        </Banner>
      )}
      {error?.status === 422 && <LaporanBaris galat={error} />}
      {error && error.status !== 422 && <Banner>{pesanGalat(error)}</Banner>}
    </section>
  )
}
