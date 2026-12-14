import { request } from './client'
import type { HasilImpor } from './tipe'

export type JenisImpor = 'pengguna' | 'mitra' | 'kelompok' | 'anggota'

/** Unggah CSV impor; field multipart bernama "file" (UploadCSV). */
export const impor = (jenis: JenisImpor, berkas: File, signal?: AbortSignal) => {
  const body = new FormData()
  body.append('file', berkas)
  return request<HasilImpor>(`/impor/${jenis}`, { method: 'POST', body, signal })
}
