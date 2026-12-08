import type { ApiError } from '../api/client'

/** Laporan 422 untuk CSV: semua baris bermasalah sebagai tabel (baris, kolom, alasan). */
export function LaporanBaris({ galat }: { galat: ApiError }) {
  const baris = galat.detail
  return (
    <div role="alert" className="rounded-lg border border-galat-garis bg-galat-bg p-4 text-galat-teks">
      <p className="font-medium">{galat.pesan}</p>
      {baris.length > 0 && (
        <div className="mt-2 overflow-x-auto">
          <table className="w-full text-left text-sm">
            <caption className="sr-only">Baris bermasalah</caption>
            <thead>
              <tr className="border-b border-galat-garis">
                <th scope="col" className="py-1 pr-3">Baris</th>
                <th scope="col" className="pr-3">Kolom</th>
                <th scope="col">Alasan</th>
              </tr>
            </thead>
            <tbody>
              {baris.map((b, i) => (
                <tr key={i} className="border-b border-galat-garis/50">
                  <td className="py-1 pr-3">{b.baris ?? '-'}</td>
                  <td className="pr-3">{b.field ?? '-'}</td>
                  <td>{b.pesan ?? '-'}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </div>
  )
}
