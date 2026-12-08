import type { ReactNode } from 'react'
import type { ApiError } from '../api/client'
import { Ikon, type JenisIkon } from './Ikon'
import { Tombol } from './Tombol'
import { pesanGalat } from './pesanGalat'

export function Memuat({ teks = 'Memuat...' }: { teks?: string }) {
  return (
    <p role="status" className="p-6 text-center text-teks-redup">
      {teks}
    </p>
  )
}

export function Kosong({ teks, aksi }: { teks: string; aksi?: ReactNode }) {
  return (
    <div className="p-6 text-center text-teks-redup">
      <p>{teks}</p>
      {aksi && <div className="mt-3">{aksi}</div>}
    </div>
  )
}

export function Galat({ galat, cobaLagi }: { galat: ApiError; cobaLagi?: () => void }) {
  return (
    <div role="alert" className="rounded-lg border border-galat-garis bg-galat-bg p-4 text-galat-teks">
      <p>{pesanGalat(galat)}</p>
      {cobaLagi && (
        <Tombol varian="sekunder" className="mt-3" onClick={cobaLagi}>
          Coba lagi
        </Tombol>
      )}
    </div>
  )
}

const gayaBanner: Record<JenisIkon, string> = {
  galat: 'border-galat-garis bg-galat-bg text-galat-teks',
  info: 'border-info-garis bg-info-bg text-info-teks',
  sukses: 'border-sukses-garis bg-sukses-bg text-sukses-teks',
  peringatan: 'border-peringatan-garis bg-peringatan-bg text-peringatan-teks',
}

interface BannerProps {
  children: ReactNode
  varian?: JenisIkon
  /** Singkatan varian="info" (pesan netral, mis. TIDAK_ADA_PENUGASAN). */
  info?: boolean
}

/** Banner di dekat aksi; tanpa varian = galat. Galat/peringatan memakai role alert, lainnya status. */
export function Banner({ children, varian, info }: BannerProps) {
  const v = varian ?? (info ? 'info' : 'galat')
  return (
    <div
      role={v === 'galat' || v === 'peringatan' ? 'alert' : 'status'}
      className={`flex items-start gap-2 rounded-lg border p-3 text-base ${gayaBanner[v]}`}
    >
      <Ikon jenis={v} />
      <div>{children}</div>
    </div>
  )
}
