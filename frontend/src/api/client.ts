import { buildUrl, type Query } from './url'

/** Detail galat sesuai kontrak: peta field -> pesan; CSV massal 422 memakai baris_gagal[{baris, alasan}]. */
export type GalatDetail = Record<string, unknown>
export interface BarisGagal {
  baris: number
  alasan: string
}

/** Galat dari server atau jaringan. status 0 = tidak ada respons (jaringan putus). */
export class ApiError extends Error {
  readonly status: number
  readonly kode: string
  readonly pesan: string
  readonly detail: GalatDetail
  /** Detik, dari header Retry-After (dipakai untuk 429). */
  readonly retryAfter?: number

  constructor(init: { status: number; kode: string; pesan: string; detail?: GalatDetail; retryAfter?: number }) {
    super(init.pesan)
    this.name = 'ApiError'
    this.status = init.status
    this.kode = init.kode
    this.pesan = init.pesan
    this.detail = init.detail ?? {}
    this.retryAfter = init.retryAfter
  }
}

/** Pesan galat untuk satu field (detail[field] bila berupa teks). */
export const pesanField = (g: ApiError, field: string): string | undefined =>
  typeof g.detail[field] === 'string' ? g.detail[field] : undefined

export const barisGagal = (g: ApiError): BarisGagal[] =>
  Array.isArray(g.detail.baris_gagal) ? (g.detail.baris_gagal as BarisGagal[]) : []

export const KODE_JARINGAN = 'JARINGAN'

export function isAbortError(e: unknown): boolean {
  // Tanpa instanceof: DOMException milik jsdom dan Node adalah kelas berbeda.
  return typeof e === 'object' && e !== null && (e as { name?: unknown }).name === 'AbortError'
}

// Klien tidak mengimpor store auth; store memasang pengait ini lewat configureClient (lihat stores/auth.ts).
export interface ClientConfig {
  getToken: () => string | null
  /** true bila token sudah lewat exp; diperiksa sebelum tiap permintaan bertoken. */
  isTokenExpired: () => boolean
  /** Dipanggil pada 401 (dan token kedaluwarsa) di endpoint selain login. */
  onUnauthorized: () => void
}

let config: ClientConfig = {
  getToken: () => null,
  isTokenExpired: () => false,
  onUnauthorized: () => {},
}

export function configureClient(c: Partial<ClientConfig>): void {
  config = { ...config, ...c }
}

export interface RequestOptions {
  method?: 'GET' | 'POST' | 'PUT' | 'DELETE'
  query?: Query
  /** Objek dikirim sebagai JSON; FormData dikirim apa adanya (multipart). */
  body?: unknown
  signal?: AbortSignal
  /** false untuk endpoint publik (login): tanpa Bearer, 401 tidak memicu onUnauthorized. */
  auth?: boolean
  /** 'blob' untuk unduhan (CSV ekspor). */
  as?: 'json' | 'blob'
}

async function toApiError(res: Response): Promise<ApiError> {
  let kode = res.status >= 500 ? 'GALAT_SERVER' : 'GALAT_TAK_DIKENAL'
  let pesan = res.status >= 500 ? 'Terjadi kesalahan pada server.' : 'Permintaan ditolak.'
  let detail: GalatDetail = {}
  try {
    const j = (await res.json()) as { error?: { kode?: string; pesan?: string; detail?: GalatDetail } }
    if (j.error) {
      kode = j.error.kode ?? kode
      pesan = j.error.pesan ?? pesan
      detail = j.error.detail ?? {}
    }
  } catch {
    /* badan bukan JSON: pakai nilai bawaan */
  }
  const ra = Number(res.headers.get('Retry-After'))
  return new ApiError({ status: res.status, kode, pesan, detail, retryAfter: ra > 0 ? ra : undefined })
}

export async function request<T>(path: string, opts: RequestOptions = {}): Promise<T> {
  const { method = 'GET', query, body, signal, auth = true, as = 'json' } = opts
  const headers: Record<string, string> = {}

  if (auth) {
    if (config.isTokenExpired()) {
      config.onUnauthorized()
      throw new ApiError({ status: 401, kode: 'TOKEN_TIDAK_VALID', pesan: 'Sesi berakhir, silakan masuk lagi.' })
    }
    const token = config.getToken()
    if (token) headers.Authorization = `Bearer ${token}`
  }

  let payload: BodyInit | undefined
  if (body instanceof FormData) {
    payload = body // browser mengisi Content-Type + boundary
  } else if (body !== undefined) {
    headers['Content-Type'] = 'application/json'
    payload = JSON.stringify(body)
  }

  let res: Response
  try {
    res = await fetch(buildUrl(path, query), { method, headers, body: payload, signal })
  } catch (e) {
    if (isAbortError(e)) throw e
    throw new ApiError({ status: 0, kode: KODE_JARINGAN, pesan: 'Tidak dapat menghubungi server.' })
  }

  if (!res.ok) {
    const err = await toApiError(res)
    if (res.status === 401 && auth) config.onUnauthorized() // bercabang pada status, bukan kode
    throw err
  }
  if (res.status === 204) return undefined as T
  return (as === 'blob' ? await res.blob() : await res.json()) as T
}
