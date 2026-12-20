import type { ButtonHTMLAttributes } from 'react'

interface Props extends ButtonHTMLAttributes<HTMLButtonElement> {
  /** Saat true: nonaktif dan menampilkan labelProses (mis. "Menugaskan..."). */
  proses?: boolean
  labelProses?: string
  varian?: 'utama' | 'sekunder' | 'bahaya'
  /** kecil: untuk baris tabel dan filter. */
  ukuran?: 'biasa' | 'kecil'
}

const gaya = {
  utama: 'bg-utama text-white hover:bg-utama-hover',
  sekunder: 'border border-sekunder-garis bg-sekunder text-utama hover:bg-info-bg',
  bahaya: 'bg-bahaya text-white hover:opacity-90',
}

const dimensi = {
  biasa: 'h-10 px-4 text-base',
  kecil: 'h-8 px-3 text-sm',
}

export function Tombol({ proses, labelProses, varian = 'utama', ukuran = 'biasa', disabled, children, className = '', ...rest }: Props) {
  return (
    <button
      type="button"
      {...rest}
      disabled={disabled || proses}
      aria-busy={proses || undefined}
      className={`inline-flex items-center justify-center gap-2 rounded-lg font-medium disabled:cursor-not-allowed disabled:border-transparent disabled:bg-nonaktif-bg disabled:text-nonaktif-teks ${dimensi[ukuran]} ${gaya[varian]} ${className}`}
    >
      {proses ? (labelProses ?? 'Memproses...') : children}
    </button>
  )
}
