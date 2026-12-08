import { zodResolver } from '@hookform/resolvers/zod'
import { useEffect, useRef, type ReactNode } from 'react'
import { useForm } from 'react-hook-form'
import { z } from 'zod'
import { AreaTeks } from './Field'
import { Banner } from './Keadaan'
import { Tombol } from './Tombol'

interface Props {
  terbuka: boolean
  judul: string
  /** Batas panjang alasan (E6: pindah/batal 5-500, tolak 10-500). */
  min: number
  max?: number
  labelOk: string
  labelProses: string
  proses?: boolean
  /** Galat server (bukan 422 per field) yang ditampilkan di dalam dialog. */
  galat?: string
  /** Galat 422 pada field alasan dari server. */
  galatAlasan?: string
  varian?: 'utama' | 'bahaya'
  /** Isian tambahan di atas alasan (mis. pilihan proyek tujuan). */
  tambahan?: ReactNode
  onKirim: (alasan: string) => void
  onBatal: () => void
}

/** Dialog dengan satu isian alasan wajib. Dipasang ulang tiap dibuka, sehingga isiannya bersih. */
export function DialogAlasan(p: Props) {
  const ref = useRef<HTMLDialogElement>(null)
  useEffect(() => {
    const d = ref.current
    if (!d) return
    if (p.terbuka && !d.open) d.showModal()
    if (!p.terbuka && d.open) d.close()
  }, [p.terbuka])

  return (
    <dialog
      ref={ref}
      aria-labelledby="dlg-alasan-judul"
      onCancel={(e) => {
        e.preventDefault()
        if (!p.proses) p.onBatal()
      }}
      className="m-auto w-[calc(100%-2rem)] max-w-md rounded-lg bg-white p-6 text-utama backdrop:bg-black/40"
    >
      {p.terbuka && <IsiDialog {...p} />}
    </dialog>
  )
}

function IsiDialog({ judul, min, max = 500, labelOk, labelProses, proses, galat, galatAlasan, varian, tambahan, onKirim, onBatal }: Props) {
  const skema = z.object({
    alasan: z.string().trim().min(min, `Alasan minimal ${min} karakter`).max(max, `Alasan maksimal ${max} karakter`),
  })
  const { register, handleSubmit, formState: { errors } } = useForm<z.infer<typeof skema>>({
    resolver: zodResolver(skema),
    defaultValues: { alasan: '' },
  })
  return (
    <form onSubmit={handleSubmit((v) => onKirim(v.alasan))} noValidate className="flex flex-col gap-4">
      <h2 id="dlg-alasan-judul" className="text-lg font-semibold">
        {judul}
      </h2>
      {galat && <Banner>{galat}</Banner>}
      {tambahan}
      <AreaTeks label="Alasan" rows={4} galat={errors.alasan?.message ?? galatAlasan} {...register('alasan')} />
      <div className="flex justify-end gap-2">
        <Tombol varian="sekunder" onClick={onBatal} disabled={proses}>
          Batal
        </Tombol>
        <Tombol type="submit" varian={varian} proses={proses} labelProses={labelProses}>
          {labelOk}
        </Tombol>
      </div>
    </form>
  )
}
