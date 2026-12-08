import { Link } from 'react-router-dom'
import type { ReactNode } from 'react'
import type { ApiError } from '../api/client'
import type { FetchState } from '../hooks/useFetch'
import { Galat, Memuat } from './Keadaan'

export function Terlarang() {
  return (
    <div className="mx-auto max-w-md p-8 text-center">
      <h1 className="text-xl font-semibold">Tidak berhak</h1>
      <p className="mt-2 text-teks-redup">Anda tidak berhak membuka halaman ini.</p>
      <Link to="/" className="mt-4 inline-block text-utama underline">
        Kembali ke beranda
      </Link>
    </div>
  )
}

export function TidakDitemukan({ teks = 'Halaman tidak ditemukan.', ke = '/', labelKe = 'Kembali ke beranda' }) {
  return (
    <div className="mx-auto max-w-md p-8 text-center">
      <h1 className="text-xl font-semibold">Tidak ditemukan</h1>
      <p className="mt-2 text-teks-redup">{teks}</p>
      <Link to={ke} className="mt-4 inline-block text-utama underline">
        {labelKe}
      </Link>
    </div>
  )
}

interface HasilProps<T> {
  state: FetchState<T>
  /** Tampil bila 404 dari server (mis. proyek belum terbit). */
  tidakDitemukan?: ReactNode
  children: (data: T) => ReactNode
}

/**
 * Satu tempat untuk keadaan memuat/galat/403/404 halaman data. 403 membuang data parsial:
 * halaman "tidak berhak" menggantikan seluruh isi.
 */
export function Hasil<T>({ state, tidakDitemukan, children }: HasilProps<T>) {
  const { data, error, loading, reload } = state
  if (error) return <GalatHalaman galat={error} reload={reload} tidakDitemukan={tidakDitemukan} />
  if (data === undefined || (loading && data === undefined)) return <Memuat />
  return <>{children(data)}</>
}

function GalatHalaman({ galat, reload, tidakDitemukan }: { galat: ApiError; reload: () => void; tidakDitemukan?: ReactNode }) {
  if (galat.status === 403) return <Terlarang />
  if (galat.status === 404) return <>{tidakDitemukan ?? <TidakDitemukan />}</>
  return <Galat galat={galat} cobaLagi={reload} />
}
