import { z } from 'zod'
import type { ProyekInput } from '../../api/tipe'

/** Pisahkan "go, React" menjadi label huruf kecil; label kosong dibuang. */
export function pecahTeknologi(teks: string): string[] {
  return teks
    .split(',')
    .map((t) => t.trim().toLowerCase())
    .filter(Boolean)
}

// Aturan mengikuti E6 proposal backend. Server tetap penentu: 422 dipetakan lewat setError.
export const skemaProyek = z
  .object({
    judul: z.string().trim().min(3, 'Judul minimal 3 karakter').max(150, 'Judul maksimal 150 karakter'),
    deskripsi: z.string().trim().min(20, 'Deskripsi minimal 20 karakter').max(2000, 'Deskripsi maksimal 2000 karakter'),
    teknologi: z.string(),
    kebutuhan_tim: z.string().max(500, 'Kebutuhan tim maksimal 500 karakter'),
  })
  .superRefine((v, ctx) => {
    const label = pecahTeknologi(v.teknologi)
    let pesan: string | undefined
    if (label.length > 10) pesan = 'Teknologi maksimal 10 label'
    else if (label.some((l) => l.length > 30)) pesan = 'Tiap label teknologi maksimal 30 karakter'
    else if (new Set(label).size !== label.length) pesan = 'Label teknologi tidak boleh ganda'
    if (pesan) ctx.addIssue({ code: 'custom', path: ['teknologi'], message: pesan })
  })

export type NilaiProyek = z.infer<typeof skemaProyek>

export const kosongProyek: NilaiProyek = { judul: '', deskripsi: '', teknologi: '', kebutuhan_tim: '' }

export function keInput(v: NilaiProyek): ProyekInput {
  return {
    judul: v.judul.trim(),
    deskripsi: v.deskripsi.trim(),
    teknologi: pecahTeknologi(v.teknologi),
    kebutuhan_tim: v.kebutuhan_tim.trim() || null,
  }
}
