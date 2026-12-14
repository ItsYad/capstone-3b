import { useState } from 'react'
import { ekspor, ambilRekap } from '../../api/rekap'
import { Hasil } from '../../components/Halaman'
import { Banner, Kosong } from '../../components/Keadaan'
import { Tombol } from '../../components/Tombol'
import { pesanGalat } from '../../components/pesanGalat'
import { useFetch } from '../../hooks/useFetch'
import { useJumlahDraf } from '../../hooks/useJumlahDraf'
import { useMutation } from '../../hooks/useMutation'

export default function RekapPage() {
  const state = useFetch((s) => ambilRekap(s), [])
  const draf = useJumlahDraf()
  const [selesai, setSelesai] = useState(false)
  const unduh = useMutation(async () => {
    const blob = await ekspor()
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = 'penugasan.csv'
    a.click()
    URL.revokeObjectURL(url)
    return true
  })

  return (
    <section className="flex flex-col gap-4">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <h1 className="text-xl font-semibold">Rekap</h1>
        <Tombol
          varian="sekunder"
          proses={unduh.loading}
          labelProses="Mengunduh..."
          onClick={async () => {
            setSelesai(false)
            setSelesai(Boolean(await unduh.jalankan()))
          }}
        >
          Ekspor CSV penugasan
        </Tombol>
      </div>
      {unduh.error && <Banner>{pesanGalat(unduh.error)}</Banner>}
      {selesai && <Banner info>Berkas penugasan.csv diunduh.</Banner>}
      <Hasil state={state}>
        {(r) => (
          <div className="grid gap-4 md:grid-cols-2">
            <section className="rounded-lg border border-garis bg-white p-4" aria-labelledby="rk-kel">
              <h2 id="rk-kel" className="text-lg font-semibold">
                Kelompok belum ditugaskan ({r.kelompok_belum_ditugaskan.length})
              </h2>
              {r.kelompok_belum_ditugaskan.length === 0 ? (
                <Kosong teks="Semua kelompok sudah ditugaskan." />
              ) : (
                <ul className="mt-2 text-base">
                  {r.kelompok_belum_ditugaskan.map((k) => (
                    <li key={k.kode_kelompok}>
                      {k.kode_kelompok} - {k.nama_kelompok} (pembimbing: {k.pembimbing ?? '-'})
                    </li>
                  ))}
                </ul>
              )}
            </section>
            <section className="rounded-lg border border-garis bg-white p-4" aria-labelledby="rk-pry">
              <h2 id="rk-pry" className="text-lg font-semibold">
                Proyek tersedia ({r.proyek_tersedia.length})
              </h2>
              {r.proyek_tersedia.length === 0 ? (
                <Kosong teks="Tidak ada proyek tersedia." />
              ) : (
                <ul className="mt-2 text-base">
                  {r.proyek_tersedia.map((p) => (
                    <li key={p.kode_proyek}>
                      {p.kode_proyek} - {p.judul} ({p.kode_mitra})
                    </li>
                  ))}
                </ul>
              )}
            </section>
            <p className="rounded-lg border border-garis bg-white p-4 text-base md:col-span-2">
              Penugasan draf (belum diumumkan): <strong>{draf.data ?? '-'}</strong>
            </p>
          </div>
        )}
      </Hasil>
    </section>
  )
}
