import { request } from './client'
import type { Daftar, Halaman, HasilMassal, HasilUmumkan, Penugasan, Riwayat, StatusPenugasan } from './tipe'

export const daftarPenugasan = (f: Halaman & { status?: StatusPenugasan } = {}, signal?: AbortSignal) =>
  request<Daftar<Penugasan>>('/penugasan', { query: { ...f }, signal })

export const tugaskan = (body: { kode_kelompok: string; kode_proyek: string }, signal?: AbortSignal) =>
  request<Penugasan>('/penugasan', { method: 'POST', body, signal })

export const pindahkan = (
  id: number,
  body: { ke_kode_proyek: string; alasan: string },
  signal?: AbortSignal,
) => request<Penugasan>(`/penugasan/${id}/pindah`, { method: 'POST', body, signal })

export const batalkan = (id: number, body: { alasan: string }, signal?: AbortSignal) =>
  request<Penugasan>(`/penugasan/${id}/batal`, { method: 'POST', body, signal })

export const umumkan = (signal?: AbortSignal) =>
  request<HasilUmumkan>('/penugasan/umumkan', { method: 'POST', signal })

/** Unggah CSV penugasan massal; field multipart bernama "file" (UploadCSV). */
export const unggahPenugasanMassal = (berkas: File, signal?: AbortSignal) => {
  const body = new FormData()
  body.append('file', berkas)
  return request<HasilMassal>('/penugasan/massal', { method: 'POST', body, signal })
}

export const riwayatPenugasan = (f: Halaman = {}, signal?: AbortSignal) =>
  request<Daftar<Riwayat>>('/penugasan/riwayat', { query: { ...f }, signal })
