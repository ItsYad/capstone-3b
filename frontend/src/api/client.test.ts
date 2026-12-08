import { http, HttpResponse } from 'msw'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { API } from '../test/handlers'
import { server } from '../test/server'
import { ApiError, configureClient, isAbortError, request } from './client'
import { login } from './auth'
import { daftarProyek } from './proyek'

afterEach(() =>
  configureClient({ getToken: () => null, isTokenExpired: () => false, onUnauthorized: () => {} }),
)

describe('request', () => {
  it('mengirim header Bearer dan query berulang untuk teknologi', async () => {
    let auth: string | null = null
    let url = ''
    server.use(
      http.get(`${API}/proyek`, ({ request: r }) => {
        auth = r.headers.get('Authorization')
        url = r.url
        return HttpResponse.json({ halaman: 1, per_halaman: 20, total: 0, data: [] })
      }),
    )
    configureClient({ getToken: () => 'tok123' })
    await daftarProyek({ teknologi: ['go', 'react'], q: '', halaman: 2 })
    expect(auth).toBe('Bearer tok123')
    expect(url).toContain('teknologi=go&teknologi=react')
    expect(url).toContain('halaman=2')
    expect(url).not.toContain('q=')
  })

  it('mengubah amplop galat menjadi ApiError dan memanggil onUnauthorized pada 401', async () => {
    const onUnauthorized = vi.fn()
    configureClient({ onUnauthorized })
    server.use(
      http.get(`${API}/proyek`, () =>
        HttpResponse.json(
          { error: { kode: 'TOKEN_TIDAK_VALID', pesan: 'Sesi berakhir.', detail: [] } },
          { status: 401 },
        ),
      ),
    )
    const e = await daftarProyek().catch((x: unknown) => x)
    expect(e).toBeInstanceOf(ApiError)
    expect(e).toMatchObject({ status: 401, kode: 'TOKEN_TIDAK_VALID', pesan: 'Sesi berakhir.' })
    expect(onUnauthorized).toHaveBeenCalledOnce()
  })

  it('401 pada login tidak memicu onUnauthorized dan tanpa Bearer', async () => {
    const onUnauthorized = vi.fn()
    let auth: string | null = 'belum'
    configureClient({ onUnauthorized, getToken: () => 'tok' })
    server.use(
      http.post(`${API}/auth/login`, ({ request: r }) => {
        auth = r.headers.get('Authorization')
        return HttpResponse.json(
          { error: { kode: 'KREDENSIAL_SALAH', pesan: 'Salah.', detail: [] } },
          { status: 401 },
        )
      }),
    )
    await expect(login({ identitas: 'x', kata_sandi: 'y' })).rejects.toMatchObject({ kode: 'KREDENSIAL_SALAH' })
    expect(onUnauthorized).not.toHaveBeenCalled()
    expect(auth).toBeNull()
  })

  it('menyimpan detail 422 dan Retry-After 429', async () => {
    server.use(
      http.get(`${API}/proyek`, () =>
        HttpResponse.json(
          { error: { kode: 'VALIDASI_GAGAL', pesan: 'Data tidak valid.', detail: [{ field: 'judul', pesan: 'Terlalu pendek' }] } },
          { status: 422 },
        ),
      ),
    )
    await expect(daftarProyek()).rejects.toMatchObject({ status: 422, detail: [{ field: 'judul' }] })

    server.use(
      http.get(`${API}/proyek`, () =>
        HttpResponse.json(
          { error: { kode: 'TERLALU_BANYAK_PERCOBAAN', pesan: 'Tunggu.', detail: [] } },
          { status: 429, headers: { 'Retry-After': '30' } },
        ),
      ),
    )
    await expect(daftarProyek()).rejects.toMatchObject({ status: 429, retryAfter: 30 })
  })

  it('jaringan putus menjadi ApiError status 0', async () => {
    server.use(http.get(`${API}/proyek`, () => HttpResponse.error()))
    await expect(daftarProyek()).rejects.toMatchObject({ status: 0, kode: 'JARINGAN' })
  })

  it('5xx tanpa badan JSON tetap menjadi ApiError', async () => {
    server.use(http.get(`${API}/proyek`, () => new HttpResponse('boom', { status: 502 })))
    await expect(daftarProyek()).rejects.toMatchObject({ status: 502, kode: 'GALAT_SERVER' })
  })

  it('token kedaluwarsa: tidak mengirim permintaan, memanggil onUnauthorized', async () => {
    const onUnauthorized = vi.fn()
    let dipanggil = false
    server.use(http.get(`${API}/proyek`, () => ((dipanggil = true), HttpResponse.json({}))))
    configureClient({ isTokenExpired: () => true, onUnauthorized })
    await expect(daftarProyek()).rejects.toMatchObject({ status: 401 })
    expect(onUnauthorized).toHaveBeenCalledOnce()
    expect(dipanggil).toBe(false)
  })

  it('AbortSignal membatalkan permintaan dan tidak menjadi ApiError', async () => {
    server.use(
      http.get(`${API}/proyek`, async () => {
        await new Promise((r) => setTimeout(r, 200))
        return HttpResponse.json({})
      }),
    )
    const ac = new AbortController()
    const p = request('/proyek', { signal: ac.signal }).catch((x: unknown) => x)
    ac.abort()
    const e = await p
    expect(isAbortError(e)).toBe(true)
  })
})
