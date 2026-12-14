import type { Ref } from 'react'
import type { Rekap } from '../../api/tipe'

interface Props {
  label: string
  /** Label tetap dibaca pembaca layar, hanya disembunyikan dari tampilan (untuk baris). */
  sembunyikanLabel?: boolean
  proyek: Rekap['proyek_tersedia']
  value: string
  onChange: (kode: string) => void
  ref?: Ref<HTMLSelectElement>
}

export function PilihProyek({ label, sembunyikanLabel, proyek, value, onChange, ref }: Props) {
  return (
    <label className="flex flex-col gap-1 text-base font-medium text-utama">
      <span className={sembunyikanLabel ? 'sr-only' : undefined}>{label}</span>
      <select
        ref={ref}
        value={value}
        onChange={(e) => onChange(e.target.value)}
        className="w-full rounded-lg border border-garis bg-white px-3 py-2 text-base font-normal"
      >
        <option value="">Pilih proyek</option>
        {proyek.map((p) => (
          <option key={p.kode_proyek} value={p.kode_proyek}>
            {p.kode_proyek} - {p.judul} ({p.kode_mitra})
          </option>
        ))}
      </select>
    </label>
  )
}
