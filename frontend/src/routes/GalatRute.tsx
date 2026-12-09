import { isRouteErrorResponse, Link, useRouteError } from 'react-router-dom'
import { Terlarang, TidakDitemukan } from '../components/Halaman'

/** errorElement di rute akar: galat render tidak boleh menghasilkan layar kosong. */
export function GalatRute() {
  const e = useRouteError()
  if (isRouteErrorResponse(e) && e.status === 404) return <TidakDitemukan />
  if (isRouteErrorResponse(e) && e.status === 403) return <Terlarang />
  return (
    <div role="alert" className="mx-auto max-w-md p-8 text-center">
      <h1 className="text-xl font-semibold">Terjadi kesalahan</h1>
      <p className="mt-2 text-teks-redup">Halaman gagal ditampilkan. Coba muat ulang.</p>
      <Link to="/" reloadDocument className="mt-4 inline-block text-utama underline">
        Kembali ke beranda
      </Link>
    </div>
  )
}
