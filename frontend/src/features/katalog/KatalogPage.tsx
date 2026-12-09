import { useState } from 'react'
import { daftarProyek } from '../../api/proyek'
import { Hasil } from '../../components/Halaman'
import { Kosong } from '../../components/Keadaan'
import { Paginasi } from '../../components/Paginasi'
import { Tombol } from '../../components/Tombol'
import { useFetch } from '../../hooks/useFetch'
import { useQueryParams } from '../../hooks/useQueryParams'
import { FilterKatalog } from './FilterKatalog'
import { KartuProyek } from './KartuProyek'
import { TabelProyek } from './TabelProyek'

const PER_HALAMAN = 20

export default function KatalogPage() {
  const { baca, bacaBanyak, bacaAngka, ubah } = useQueryParams()
  const [versi, setVersi] = useState(0)
  const q = baca('q')
  const teknologi = bacaBanyak('teknologi')
  const kodeMitra = baca('kode_mitra')
  const urut = baca('urut') === 'judul' ? 'judul' : 'terbaru'
  const halaman = bacaAngka('halaman', 1)
  const perHalaman = bacaAngka('per_halaman', PER_HALAMAN)

  const state = useFetch(
    (signal) =>
      daftarProyek({ q, teknologi, kode_mitra: kodeMitra, urut, halaman, per_halaman: perHalaman }, signal),
    [q, teknologi, kodeMitra, urut, halaman, perHalaman],
  )

  // Kosongkan filter pencarian (urutan tetap) dan segarkan isian Teknologi.
  function hapusFilter() {
    ubah({ q: '', teknologi: [], kode_mitra: '' })
    setVersi((v) => v + 1)
  }

  return (
    <section>
      <h1 className="text-2xl font-semibold">Katalog proyek</h1>
      <FilterKatalog q={q} teknologi={teknologi} kodeMitra={kodeMitra} urut={urut} versi={versi} ubah={ubah} />
      <div className="mt-4" aria-busy={state.loading}>
        <Hasil state={state}>
          {(d) =>
            d.data.length === 0 ? (
              <Kosong
                teks="Tidak ada proyek yang cocok dengan filter."
                aksi={<Tombol varian="sekunder" onClick={hapusFilter}>Hapus filter</Tombol>}
              />
            ) : (
              <>
                <TabelProyek data={d.data} />
                <KartuProyek data={d.data} />
                <Paginasi
                  halaman={d.halaman}
                  perHalaman={d.per_halaman}
                  total={d.total}
                  onUbah={(h) => ubah({ halaman: h }, { tetapHalaman: true })}
                />
              </>
            )
          }
        </Hasil>
      </div>
    </section>
  )
}
