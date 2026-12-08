import { request } from './client'
import type { Daftar, Halaman, Penugasan, Riwayat, StatusPenugasan } from './tipe'

export const daftarPenugasan = (f: Halaman & { status?: StatusPenugasan } = {}, signal?: AbortSignal) =>
  request<Daftar<Penugasan>>('/penugasan', { query: { ...f }, signal })

export const tugaskan = (body: { kode_kelompok: string; kode_proyek: string }, signal?: AbortSignal) =>
  request<Penugasan>('/penugasan', { method: 'POST', body, signal })

export const pindahkan = (
  id: number,
  body: { kode_proyek_tujuan: string; alasan: string },
  signal?: AbortSignal,
) => request<Penugasan>(`/penugasan/${id}/pindah`, { method: 'POST', body, signal })

export const batalkan = (id: number, body: { alasan: string }, signal?: AbortSignal) =>
  request<Penugasan>(`/penugasan/${id}/batal`, { method: 'POST', body, signal })

export const umumkan = (signal?: AbortSignal) =>
  request<{ jumlah_diumumkan: number; diumumkan_pada: string }>('/penugasan/umumkan', {
    method: 'POST',
    signal,
  })

/** Unggah CSV penugasan massal; field multipart bernama "berkas". */
export const unggahPenugasanMassal = (berkas: File, signal?: AbortSignal) => {
  const body = new FormData()
  body.append('berkas', berkas)
  return request<{ dibuat: number }>('/penugasan/massal', { method: 'POST', body, signal })
}

export const riwayatPenugasan = (f: Halaman & { kode_kelompok?: string } = {}, signal?: AbortSignal) =>
  request<Daftar<Riwayat>>('/penugasan/riwayat', { query: { ...f }, signal })
