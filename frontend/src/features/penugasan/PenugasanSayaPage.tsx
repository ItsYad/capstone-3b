import { daftarPenugasan } from '../../api/penugasan'
import { Hasil } from '../../components/Halaman'
import { Kosong } from '../../components/Keadaan'
import { Paginasi } from '../../components/Paginasi'
import { formatWib } from '../../format'
import { useFetch } from '../../hooks/useFetch'
import { useQueryParams } from '../../hooks/useQueryParams'
import { useAuth } from '../../stores/auth'

export default function PenugasanSayaPage() {
  const peran = useAuth((s) => s.pengguna?.peran)
  const { bacaAngka, ubah } = useQueryParams()
  const halaman = bacaAngka('halaman', 1)
  const state = useFetch((s) => daftarPenugasan({ halaman, per_halaman: 20 }, s), [halaman])

  return (
    <section>
      <h1 className="text-xl font-semibold">Penugasan saya</h1>
      <div className="mt-4" aria-busy={state.loading}>
        <Hasil state={state}>
          {(d) =>
            d.data.length === 0 ? (
              <Kosong teks="Belum ada penugasan yang diumumkan." />
            ) : (
              <>
                <ul className="flex flex-col gap-3">
                  {d.data.map((p) => (
                    <li key={p.id_penugasan} className="rounded-lg border border-garis bg-white p-4 text-base">
                      <p className="font-medium">
                        {p.kode_kelompok} {p.nama_kelompok} &rarr; {p.judul_proyek}
                      </p>
                      <p className="text-teks-redup">
                        {p.kode_proyek}
                        {p.nama_mitra && <> &middot; {p.nama_mitra}</>} &middot; diumumkan {formatWib(p.diumumkan_pada)}
                      </p>
                      {/* Mitra melihat nama dan angkatan saja; API tidak mengirim NRP atau email. */}
                      {p.anggota && p.anggota.length > 0 && (
                        <>
                          <p className="mt-2 font-medium">{peran === 'mitra' ? 'Anggota kelompok' : 'Anggota'}</p>
                          <ul className="list-disc pl-5">
                            {p.anggota.map((a, i) => (
                              <li key={i}>
                                {a.nama}
                                {a.angkatan ? ` (angkatan ${a.angkatan})` : ''}
                              </li>
                            ))}
                          </ul>
                        </>
                      )}
                    </li>
                  ))}
                </ul>
                <Paginasi halaman={d.halaman} perHalaman={d.per_halaman} total={d.total} satuan="penugasan" onUbah={(h) => ubah({ halaman: h }, { tetapHalaman: true })} />
              </>
            )
          }
        </Hasil>
      </div>
    </section>
  )
}
