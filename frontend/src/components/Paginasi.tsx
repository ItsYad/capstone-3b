import { Tombol } from './Tombol'

interface Props {
  halaman: number
  perHalaman: number
  total: number
  /** Kata benda untuk jumlah total (default "proyek"). */
  satuan?: string
  onUbah: (halaman: number) => void
}

export function Paginasi({ halaman, perHalaman, total, satuan = 'proyek', onUbah }: Props) {
  const jumlah = Math.max(1, Math.ceil(total / perHalaman))
  return (
    <nav aria-label="Paginasi" className="mt-4 flex items-center justify-between gap-2 text-base">
      <Tombol varian="sekunder" disabled={halaman <= 1} onClick={() => onUbah(halaman - 1)}>
        Sebelumnya
      </Tombol>
      <span aria-live="polite">
        Halaman {halaman} dari {jumlah} ({total} {satuan})
      </span>
      <Tombol varian="sekunder" disabled={halaman >= jumlah} onClick={() => onUbah(halaman + 1)}>
        Berikutnya
      </Tombol>
    </nav>
  )
}
