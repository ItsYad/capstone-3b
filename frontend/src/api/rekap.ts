import { request } from './client'
import type { Rekap } from './tipe'

export const ambilRekap = (signal?: AbortSignal) => request<Rekap>('/rekap', { signal })

/** CSV ekspor penugasan sebagai Blob (text/csv). */
export const ekspor = (signal?: AbortSignal) =>
  request<Blob>('/penugasan/ekspor', { as: 'blob', signal })
