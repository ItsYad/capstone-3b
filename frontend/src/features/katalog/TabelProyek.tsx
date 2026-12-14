import { Link } from 'react-router-dom'
import type { Proyek } from '../../api/tipe'
import { LencanaStatus } from '../../components/LencanaStatus'

// Tampilan tabel untuk layar md ke atas; layar kecil memakai KartuProyek.
export function TabelProyek({ data }: { data: Proyek[] }) {
  return (
    <table className="hidden w-full text-left text-base md:table">
      <caption className="sr-only">Daftar proyek</caption>
      <thead className="border-b border-garis text-teks-redup">
        <tr>
          <th scope="col" className="py-2">Judul</th>
          <th scope="col">Mitra</th>
          <th scope="col">Teknologi</th>
          <th scope="col">Status</th>
          <th scope="col">Sisa kuota</th>
        </tr>
      </thead>
      <tbody>
        {data.map((p) => (
          <tr key={p.kode_proyek} className="border-b border-garis-halus">
            <td className="py-2">
              <Link to={`/katalog/${encodeURIComponent(p.kode_proyek)}`} className="text-utama underline">
                {p.judul}
              </Link>
            </td>
            <td>{p.mitra}</td>
            <td>{p.teknologi.join(', ')}</td>
            <td><LencanaStatus status={p.status} /></td>
            <td>{p.sisa_kuota}</td>
          </tr>
        ))}
      </tbody>
    </table>
  )
}
