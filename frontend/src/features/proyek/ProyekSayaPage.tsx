import { Link } from 'react-router-dom'
import { Hasil } from '../../components/Halaman'
import { Banner, Kosong } from '../../components/Keadaan'
import { Paginasi } from '../../components/Paginasi'
import { pesanGalat } from '../../components/pesanGalat'
import { BarisProyekSaya } from './BarisProyekSaya'
import { useProyekSaya } from './useProyekSaya'

export default function ProyekSayaPage() {
  const { daftar, ajukan, pesan, ubahHalaman } = useProyekSaya()

  return (
    <section>
      <div className="flex items-center justify-between gap-2">
        <h1 className="text-xl font-semibold">Proyek saya</h1>
        <Link
          to="/proyek-saya/baru"
          className="inline-flex h-10 items-center rounded-lg bg-utama px-4 text-base font-medium text-white hover:bg-utama-hover"
        >
          Proyek baru
        </Link>
      </div>
      <div className="mt-3 flex flex-col gap-3 empty:hidden">
        {pesan && <Banner varian="sukses">{pesan}</Banner>}
        {ajukan.error && <Banner>{pesanGalat(ajukan.error)}</Banner>}
      </div>
      <div className="mt-4">
        <Hasil state={daftar}>
          {(d) =>
            d.data.length === 0 ? (
              <Kosong teks="Anda belum punya proyek." />
            ) : (
              <>
                <ul className="flex flex-col gap-3">
                  {d.data.map((p) => (
                    <BarisProyekSaya key={p.kode_proyek} proyek={p} proses={ajukan.loading} onAjukan={(k) => void ajukan.jalankan(k)} />
                  ))}
                </ul>
                <Paginasi halaman={d.halaman} perHalaman={d.per_halaman} total={d.total} onUbah={ubahHalaman} />
              </>
            )
          }
        </Hasil>
      </div>
    </section>
  )
}
