import { useEffect, useRef, type ReactNode } from 'react'
import { Tombol } from './Tombol'

interface Props {
  terbuka: boolean
  judul: string
  children: ReactNode
  labelOk: string
  proses?: boolean
  labelProses?: string
  varian?: 'utama' | 'bahaya'
  onOk: () => void
  onBatal: () => void
}

/** Dialog modal memakai <dialog> bawaan: fokus terperangkap dan Esc menutup tanpa kode tambahan. */
export function DialogKonfirmasi({ terbuka, judul, children, labelOk, proses, labelProses, varian, onOk, onBatal }: Props) {
  const ref = useRef<HTMLDialogElement>(null)
  useEffect(() => {
    const d = ref.current
    if (!d) return
    if (terbuka && !d.open) d.showModal()
    if (!terbuka && d.open) d.close()
  }, [terbuka])

  return (
    <dialog
      ref={ref}
      aria-labelledby="dlg-judul"
      onCancel={(e) => {
        e.preventDefault()
        if (!proses) onBatal()
      }}
      className="m-auto w-[calc(100%-2rem)] max-w-md rounded-lg bg-white p-6 text-utama backdrop:bg-black/40"
    >
      <h2 id="dlg-judul" className="text-lg font-semibold">
        {judul}
      </h2>
      <div className="mt-2 text-base text-teks-redup">{children}</div>
      <div className="mt-5 flex justify-end gap-2">
        <Tombol varian="sekunder" onClick={onBatal} disabled={proses}>
          Batal
        </Tombol>
        <Tombol varian={varian} onClick={onOk} proses={proses} labelProses={labelProses}>
          {labelOk}
        </Tombol>
      </div>
    </dialog>
  )
}
