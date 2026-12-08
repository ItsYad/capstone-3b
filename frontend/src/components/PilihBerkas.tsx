import { useId, useRef } from 'react'
import { Tombol } from './Tombol'

interface Props {
  label: string
  bantuan?: string
  berkas: File | null
  onPilih: (f: File | null) => void
  labelKirim: string
  labelProses: string
  proses: boolean
  onKirim: () => void
}

export function PilihBerkas({ label, bantuan, berkas, onPilih, labelKirim, labelProses, proses, onKirim }: Props) {
  const id = useId()
  const input = useRef<HTMLInputElement>(null)
  return (
    <form
      onSubmit={(e) => {
        e.preventDefault()
        if (berkas) onKirim()
      }}
      className="flex flex-col gap-3"
    >
      <div className="flex flex-col gap-1">
        <label htmlFor={id} className="text-base font-medium">
          {label}
        </label>
        <input
          id={id}
          ref={input}
          type="file"
          accept=".csv,text/csv"
          onChange={(e) => onPilih(e.target.files?.[0] ?? null)}
          aria-describedby={bantuan ? `${id}-b` : undefined}
          className="text-base"
        />
        {bantuan && (
          <p id={`${id}-b`} className="text-sm text-teks-redup">
            {bantuan}
          </p>
        )}
      </div>
      <Tombol type="submit" disabled={!berkas} proses={proses} labelProses={labelProses} className="self-start">
        {labelKirim}
      </Tombol>
    </form>
  )
}
