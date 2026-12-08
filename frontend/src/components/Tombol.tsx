import type { ButtonHTMLAttributes } from 'react'

interface Props extends ButtonHTMLAttributes<HTMLButtonElement> {
  /** Saat true: nonaktif dan menampilkan labelProses (mis. "Menugaskan..."). */
  proses?: boolean
  labelProses?: string
  varian?: 'utama' | 'sekunder' | 'bahaya'
}

const gaya = {
  utama: 'bg-utama text-white hover:bg-utama-hover',
  sekunder: 'border border-sekunder-garis bg-sekunder text-utama hover:bg-info-bg',
  bahaya: 'bg-bahaya text-white hover:opacity-90',
}

export function Tombol({ proses, labelProses, varian = 'utama', disabled, children, className = '', ...rest }: Props) {
  return (
    <button
      type="button"
      {...rest}
      disabled={disabled || proses}
      aria-busy={proses || undefined}
      className={`inline-flex h-10 items-center justify-center gap-2 rounded-lg px-4 text-base font-medium disabled:cursor-not-allowed disabled:border-transparent disabled:bg-nonaktif-bg disabled:text-nonaktif-teks ${gaya[varian]} ${className}`}
    >
      {proses ? (labelProses ?? 'Memproses...') : children}
    </button>
  )
}
