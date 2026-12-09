import type { Daftar, Penugasan } from '../../api/tipe'
import { Kosong } from '../../components/Keadaan'
import { LencanaStatus } from '../../components/LencanaStatus'
import { Paginasi } from '../../components/Paginasi'
import { Tombol } from '../../components/Tombol'

interface Props {
  daftar: Daftar<Penugasan>
  onPindah: (p: Penugasan) => void
  onBatal: (p: Penugasan) => void
  onHalaman: (halaman: number) => void
}

export function DaftarPenugasan({ daftar, onPindah, onBatal, onHalaman }: Props) {
  if (daftar.data.length === 0) return <Kosong teks="Belum ada penugasan." />
  return (
    <>
      <ul className="flex flex-col gap-3">
        {daftar.data.map((p) => (
          <li key={p.id_penugasan} className="rounded-lg border border-garis bg-white p-3">
            <div className="flex flex-wrap items-center gap-x-3 gap-y-1">
              <strong>{p.kode_kelompok}</strong> {p.nama_kelompok} &rarr; {p.kode_proyek} {p.judul_proyek}
              <LencanaStatus status={p.status} />
            </div>
            {p.alasan && <p className="mt-1 text-teks-redup">Alasan: {p.alasan}</p>}
            {p.status !== 'dibatalkan' && (
              <div className="mt-2 flex gap-2">
                <Tombol varian="sekunder" onClick={() => onPindah(p)}>
                  Pindah
                </Tombol>
                <Tombol varian="bahaya" onClick={() => onBatal(p)}>
                  Batalkan
                </Tombol>
              </div>
            )}
          </li>
        ))}
      </ul>
      <Paginasi halaman={daftar.halaman} perHalaman={daftar.per_halaman} total={daftar.total} satuan="penugasan" onUbah={onHalaman} />
    </>
  )
}
