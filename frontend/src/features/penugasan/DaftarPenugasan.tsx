import type { Daftar, Penugasan } from '../../api/tipe'
import { Kosong } from '../../components/Keadaan'
import { Paginasi } from '../../components/Paginasi'
import { Tombol } from '../../components/Tombol'

interface Props {
  daftar: Daftar<Penugasan>
  onPindah: (p: Penugasan) => void
  onBatal: (p: Penugasan) => void
  onHalaman: (halaman: number) => void
}

export function DaftarPenugasan({ daftar, onPindah, onBatal, onHalaman }: Props) {
  return (
    <>
      {daftar.data.length === 0 ? (
        <Kosong teks="Tidak ada penugasan dengan status ini." />
      ) : (
        <div className="overflow-x-auto rounded-lg border border-garis bg-white">
          <table className="w-full text-left text-sm">
            <caption className="sr-only">Daftar penugasan</caption>
            <thead>
              <tr className="border-b border-garis">
                <th scope="col" className="px-2 sm:px-3 py-2">Kelompok</th>
                <th scope="col" className="px-2 sm:px-3 py-2">Proyek</th>
                <th scope="col" className="px-2 sm:px-3 py-2 text-right">Aksi</th>
              </tr>
            </thead>
            <tbody>
              {daftar.data.map((p) => (
                <tr key={p.id_penugasan} className="border-b border-garis-halus last:border-0 even:bg-latar">
                  <td className="px-2 sm:px-3 py-1">
                    <strong className="whitespace-nowrap">{p.kode_kelompok}</strong> {p.nama_kelompok}
                  </td>
                  <td className="px-2 sm:px-3 py-1">
                    {p.kode_proyek} {p.judul_proyek}
                    {p.alasan && <p className="text-teks-redup">Alasan: {p.alasan}</p>}
                  </td>
                  <td className="px-2 sm:px-3 py-1">
                    {/* Dibatalkan hanya riwayat, tanpa aksi. Di HP tombol ditumpuk supaya muat 360 px. */}
                    {p.status === 'dibatalkan' ? (
                      <p className="text-right text-teks-redup">-</p>
                    ) : (
                      <div className="flex flex-col items-end gap-1 sm:flex-row sm:justify-end sm:gap-2">
                        <Tombol varian="sekunder" ukuran="kecil" onClick={() => onPindah(p)}>
                          Pindah
                        </Tombol>
                        <Tombol varian="bahaya" ukuran="kecil" onClick={() => onBatal(p)}>
                          Batalkan
                        </Tombol>
                      </div>
                    )}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
      {/* total > 0 dengan data kosong: halaman terakhir baru saja habis, tombol Sebelumnya tetap ada. */}
      {daftar.total > 0 && (
        <Paginasi halaman={daftar.halaman} perHalaman={daftar.per_halaman} total={daftar.total} satuan="penugasan" onUbah={onHalaman} />
      )}
    </>
  )
}
