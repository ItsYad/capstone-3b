import { Link } from 'react-router-dom'
import type { Proyek } from '../../api/tipe'
import { LencanaStatus } from '../../components/LencanaStatus'

// Tampilan kartu untuk layar kecil; layar md ke atas memakai TabelProyek.
export function KartuProyek({ data }: { data: Proyek[] }) {
  return (
    <ul className="flex flex-col gap-3 md:hidden">
      {data.map((p) => (
        <li key={p.kode_proyek} className="rounded-lg border border-garis-halus bg-white p-4">
          <Link to={`/katalog/${encodeURIComponent(p.kode_proyek)}`} className="font-medium text-utama underline">
            {p.judul}
          </Link>
          <p className="text-sm text-teks-redup">{p.mitra}</p>
          <p className="text-sm text-teks-redup">{p.teknologi.join(', ')}</p>
          <p className="mt-1 flex items-center gap-2 text-sm">
            <LencanaStatus status={p.status} /> sisa kuota {p.sisa_kuota}
          </p>
        </li>
      ))}
    </ul>
  )
}
