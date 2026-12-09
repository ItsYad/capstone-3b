import { riwayatPenugasan } from '../../api/penugasan'
import { Isian } from '../../components/Field'
import { Hasil } from '../../components/Halaman'
import { Kosong } from '../../components/Keadaan'
import { Paginasi } from '../../components/Paginasi'
import { formatWib } from '../../format'
import { useFetch } from '../../hooks/useFetch'
import { useQueryParams } from '../../hooks/useQueryParams'

export default function RiwayatPage() {
  const { baca, bacaAngka, ubah } = useQueryParams()
  const kelompok = baca('kode_kelompok')
  const halaman = bacaAngka('halaman', 1)
  const state = useFetch(
    (s) => riwayatPenugasan({ kode_kelompok: kelompok, halaman, per_halaman: 20 }, s),
    [kelompok, halaman],
  )

  return (
    <section>
      <h1 className="text-xl font-semibold">Riwayat penugasan</h1>
      <div className="mt-3 max-w-xs">
        <Isian label="Kode kelompok" type="text" value={kelompok} onChange={(e) => ubah({ kode_kelompok: e.target.value.trim() })} />
      </div>
      <div className="mt-4" aria-busy={state.loading}>
        <Hasil state={state}>
          {(d) =>
            d.data.length === 0 ? (
              <Kosong teks="Belum ada riwayat." />
            ) : (
              <>
                <ul className="flex flex-col gap-2">
                  {d.data.map((r) => (
                    <li key={r.id_riwayat} className="rounded-lg border border-garis bg-white p-3 text-base">
                      <span className="font-medium">{r.aksi}</span> &middot; penugasan #{r.id_penugasan}
                      {r.dari_kode_proyek && <> &middot; dari {r.dari_kode_proyek}</>}
                      {r.ke_kode_proyek && <> &middot; ke {r.ke_kode_proyek}</>}
                      <p className="text-teks-redup">
                        oleh {r.oleh} &middot; {formatWib(r.waktu)}
                      </p>
                      {r.alasan && <p>Alasan: {r.alasan}</p>}
                    </li>
                  ))}
                </ul>
                <Paginasi halaman={d.halaman} perHalaman={d.per_halaman} total={d.total} satuan="riwayat" onUbah={(h) => ubah({ halaman: h }, { tetapHalaman: true })} />
              </>
            )
          }
        </Hasil>
      </div>
    </section>
  )
}
