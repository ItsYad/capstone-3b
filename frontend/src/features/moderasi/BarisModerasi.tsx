import { Link } from 'react-router-dom'
import type { Proyek } from '../../api/tipe'
import { LencanaStatus } from '../../components/LencanaStatus'
import { Tombol } from '../../components/Tombol'

interface Props {
  proyek: Proyek
  proses: boolean
  onTerbitkan: () => void
  onTolak: () => void
  onTutup: () => void
}

export function BarisModerasi({ proyek: p, proses, onTerbitkan, onTolak, onTutup }: Props) {
  return (
    <li className="rounded-lg border border-garis-halus bg-white p-3">
      <div className="flex flex-wrap items-center gap-2">
        <Link to={`/katalog/${encodeURIComponent(p.kode_proyek)}`} className="font-medium text-utama underline">
          {p.judul}
        </Link>
        <LencanaStatus status={p.status} />
        <span className="text-sm text-teks-redup">{p.mitra}</span>
      </div>
      <p className="mt-1 line-clamp-2 text-sm text-teks-redup">{p.deskripsi}</p>
      <div className="mt-2 flex flex-wrap gap-2">
        {p.status === 'diajukan' && (
          <>
            <Tombol proses={proses} labelProses="Memproses..." onClick={onTerbitkan}>
              Terbitkan
            </Tombol>
            <Tombol varian="bahaya" disabled={proses} onClick={onTolak}>
              Tolak
            </Tombol>
          </>
        )}
        {p.status === 'terbit' && (
          <Tombol varian="sekunder" disabled={proses} onClick={onTutup}>
            Tutup proyek
          </Tombol>
        )}
      </div>
    </li>
  )
}
