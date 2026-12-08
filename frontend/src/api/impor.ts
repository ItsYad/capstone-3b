import { request } from './client'

export type JenisImpor = 'pengguna' | 'mitra' | 'kelompok' | 'anggota'
export interface HasilImpor {
  diproses: number
  dibuat: number
  diperbarui: number
}

/** Unggah CSV impor; field multipart bernama "berkas". */
export const impor = (jenis: JenisImpor, berkas: File, signal?: AbortSignal) => {
  const body = new FormData()
  body.append('berkas', berkas)
  return request<HasilImpor>(`/impor/${jenis}`, { method: 'POST', body, signal })
}
