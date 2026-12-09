import { daftarProyek } from '../../api/proyek'
import { ambilRekap } from '../../api/rekap'
import { Hasil } from '../../components/Halaman'
import { useFetch } from '../../hooks/useFetch'
import { KartuAngka } from './KartuAngka'

// Tiga angka ringkas koordinator: antrean moderasi, kelompok belum ditugaskan, penugasan draf.
export function AngkaKoordinator() {
  const moderasi = useFetch((s) => daftarProyek({ status: 'diajukan', halaman: 1, per_halaman: 1 }, s), [])
  const rekap = useFetch((s) => ambilRekap(s), [])

  return (
    <div className="mt-4 grid gap-3 sm:grid-cols-3">
      <Hasil state={moderasi}>{(d) => <KartuAngka label="Menunggu moderasi" angka={d.total} />}</Hasil>
      <Hasil state={rekap}>
        {(r) => (
          <>
            <KartuAngka label="Kelompok belum ditugaskan" angka={r.kelompok_belum_ditugaskan.length} />
            <KartuAngka label="Penugasan draf" angka={r.jumlah_penugasan_draf} />
          </>
        )}
      </Hasil>
    </div>
  )
}
