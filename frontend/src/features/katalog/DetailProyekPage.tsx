import { Link, useParams } from 'react-router-dom'
import { detailProyek } from '../../api/proyek'
import { Hasil, TidakDitemukan } from '../../components/Halaman'
import { LencanaStatus } from '../../components/LencanaStatus'
import { useFetch } from '../../hooks/useFetch'
import { useAuth } from '../../stores/auth'

export default function DetailProyekPage() {
  const { kode_proyek = '' } = useParams()
  const peran = useAuth((s) => s.pengguna?.peran)
  const state = useFetch((signal) => detailProyek(kode_proyek, signal), [kode_proyek])
  const kembali = peran === 'mitra' ? '/proyek-saya' : '/katalog'

  return (
    <Hasil
      state={state}
      tidakDitemukan={<TidakDitemukan teks="Proyek tidak ditemukan." ke={kembali} labelKe="Kembali ke daftar proyek" />}
    >
      {(p) => (
        <article className="max-w-3xl">
          <Link to={kembali} className="text-base text-utama underline">
            &larr; Kembali
          </Link>
          <h1 className="mt-2 text-2xl font-semibold">{p.judul}</h1>
          <p className="mt-1 flex items-center gap-2 text-base text-teks-redup">
            {p.kode_proyek} &middot; {p.mitra} <LencanaStatus status={p.status} />
          </p>
          {/* Teks dari server tampil sebagai teks biasa (tanpa dangerouslySetInnerHTML). */}
          <p className="mt-4 whitespace-pre-line">{p.deskripsi}</p>
          <dl className="mt-4 grid gap-2 text-base sm:grid-cols-[10rem_1fr]">
            <dt className="font-medium">Teknologi</dt>
            <dd>{p.teknologi.length ? p.teknologi.join(', ') : '-'}</dd>
            <dt className="font-medium">Kebutuhan tim</dt>
            <dd>{p.kebutuhan_tim || '-'}</dd>
            <dt className="font-medium">Sisa kuota</dt>
            <dd>{p.sisa_kuota}</dd>
            {p.alasan_penolakan && (
              <>
                <dt className="font-medium">Alasan penolakan</dt>
                <dd className="text-galat-teks">{p.alasan_penolakan}</dd>
              </>
            )}
          </dl>
          {peran === 'mitra' && (p.status === 'draf' || p.status === 'ditolak') && (
            <Link
              to={`/proyek-saya/${encodeURIComponent(p.kode_proyek)}/ubah`}
              className="mt-4 inline-block text-utama underline"
            >
              Ubah proyek
            </Link>
          )}
        </article>
      )}
    </Hasil>
  )
}
