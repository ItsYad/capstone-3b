import type { ApiError } from '../api/client'

/** Pesan galat ramah untuk galat jaringan/5xx, selain itu pesan dari server. */
export function pesanGalat(e: ApiError): string {
  if (e.status === 0) return 'Tidak dapat menghubungi server.'
  if (e.status >= 500) return 'Terjadi kesalahan pada server.'
  return e.pesan
}
