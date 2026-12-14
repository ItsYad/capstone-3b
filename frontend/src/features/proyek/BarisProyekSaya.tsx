import { Link } from 'react-router-dom'
import type { Proyek } from '../../api/tipe'
import { LencanaStatus } from '../../components/LencanaStatus'
import { Tombol } from '../../components/Tombol'

interface Props {
  proyek: Proyek
  proses: boolean
  onAjukan: (kode: string) => void
}

export function BarisProyekSaya({ proyek: p, proses, onAjukan }: Props) {
  return (
    <li className="rounded-lg border border-garis-halus bg-white p-3">
      <div className="flex flex-wrap items-center gap-2">
        <Link to={`/katalog/${encodeURIComponent(p.kode_proyek)}`} className="font-medium text-utama underline">
          {p.judul}
        </Link>
        <LencanaStatus status={p.status} />
      </div>
      {p.alasan_penolakan && <p className="mt-1 text-sm text-galat-teks">Ditolak: {p.alasan_penolakan}</p>}
      {(p.status === 'draf' || p.status === 'ditolak') && (
        <div className="mt-2 flex gap-2">
          <Link
            to={`/proyek-saya/${encodeURIComponent(p.kode_proyek)}/ubah`}
            className="inline-flex h-10 items-center rounded-lg border border-sekunder-garis bg-sekunder px-4 text-base font-medium text-utama"
          >
            Ubah
          </Link>
          <Tombol proses={proses} labelProses="Mengajukan..." onClick={() => onAjukan(p.kode_proyek)}>
            Ajukan
          </Tombol>
        </div>
      )}
    </li>
  )
}
