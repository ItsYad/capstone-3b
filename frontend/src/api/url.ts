// Pembuat alamat permintaan API (basis + path + query string).
/** Dev: kosong (alamat relatif, lewat proxy Vite). Build: VITE_API_URL mutlak, tanpa garis miring akhir. */
const baseUrl = (): string => (import.meta.env.VITE_API_URL ?? '').replace(/\/+$/, '') + '/api/v1'

export type Query = Record<string, string | number | boolean | readonly (string | number)[] | null | undefined>

export function buildUrl(path: string, query?: Query): string {
  const params = new URLSearchParams()
  for (const [k, v] of Object.entries(query ?? {})) {
    if (v === undefined || v === null || v === '') continue
    if (Array.isArray(v)) v.forEach((x) => params.append(k, String(x)))
    else params.append(k, String(v))
  }
  const qs = params.toString()
  return baseUrl() + path + (qs ? `?${qs}` : '')
}

