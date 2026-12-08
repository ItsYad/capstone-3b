import { request } from './client'
import type { Daftar, Halaman, ModerasiInput, Proyek, ProyekInput, StatusProyek } from './tipe'

export interface FilterProyek extends Halaman {
  teknologi?: string[]
  kode_mitra?: string
  q?: string
  urut?: 'terbaru' | 'judul'
  /** Hanya koordinator (antrean moderasi: 'diajukan'). */
  status?: StatusProyek
}

const p = (kode: string) => `/proyek/${encodeURIComponent(kode)}`

export const daftarProyek = (f: FilterProyek = {}, signal?: AbortSignal) =>
  request<Daftar<Proyek>>('/proyek', { query: { ...f }, signal })

export const detailProyek = (kode: string, signal?: AbortSignal) => request<Proyek>(p(kode), { signal })

export const buatProyek = (body: ProyekInput, signal?: AbortSignal) =>
  request<Proyek>('/proyek', { method: 'POST', body, signal })

export const ubahProyek = (kode: string, body: ProyekInput, signal?: AbortSignal) =>
  request<Proyek>(p(kode), { method: 'PUT', body, signal })

export const ajukanProyek = (kode: string, signal?: AbortSignal) =>
  request<Proyek>(`${p(kode)}/ajukan`, { method: 'POST', signal })

export const moderasiProyek = (kode: string, body: ModerasiInput, signal?: AbortSignal) =>
  request<Proyek>(`${p(kode)}/moderasi`, { method: 'POST', body, signal })

export const tutupProyek = (kode: string, signal?: AbortSignal) =>
  request<Proyek>(`${p(kode)}/tutup`, { method: 'POST', signal })
