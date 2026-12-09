import { act, renderHook, waitFor } from '@testing-library/react'
import { delay, http, HttpResponse } from 'msw'
import { describe, expect, it } from 'vitest'
import { daftarProyek } from '../api/proyek'
import { tugaskan } from '../api/penugasan'
import { API } from '../test/handlers'
import { server } from '../test/server'
import { useFetch } from './useFetch'
import { useMutation } from './useMutation'

const daftar = (judul: string) => ({
  halaman: 1,
  per_halaman: 20,
  total: 1,
  data: [{ kode_proyek: judul, judul }],
})

describe('useFetch', () => {
  // FT3 #1: respons pertama (lambat, 800 ms) tiba sesudah respons kedua (cepat, 50 ms).
  it('tidak menampilkan respons usang saat filter berganti cepat dan membatalkan permintaan lama', async () => {
    const sinyal: Record<string, AbortSignal> = {}
    server.use(
      http.get(`${API}/proyek`, async ({ request }) => {
        const q = new URL(request.url).searchParams.get('q') ?? ''
        await delay(q === 'lama' ? 800 : 50)
        return HttpResponse.json(daftar(q))
      }),
    )
    const { result, rerender } = renderHook(({ q }) => useFetch((s) => {
        sinyal[q] = s
        return daftarProyek({ q }, s)
      }, [q]), {
      initialProps: { q: 'lama' },
    })
    rerender({ q: 'baru' })
    await waitFor(() => expect(result.current.data?.data[0].judul).toBe('baru'))
    await new Promise((r) => setTimeout(r, 900)) // beri waktu respons lama tiba
    expect(result.current.data?.data[0].judul).toBe('baru')
    expect(sinyal.lama.aborted).toBe(true) // permintaan lama dibatalkan
    expect(sinyal.baru.aborted).toBe(false)
  })

  it('memuat ulang dengan reload() dan melaporkan ApiError', async () => {
    let n = 0
    server.use(
      http.get(`${API}/proyek`, () => {
        n++
        return n === 1
          ? HttpResponse.json({ error: { kode: 'GALAT_SERVER', pesan: 'x', detail: {} } }, { status: 500 })
          : HttpResponse.json(daftar('ok'))
      }),
    )
    const { result } = renderHook(() => useFetch((s) => daftarProyek({}, s), []))
    await waitFor(() => expect(result.current.error?.status).toBe(500))
    act(() => result.current.reload())
    await waitFor(() => expect(result.current.data?.data[0].judul).toBe('ok'))
    expect(result.current.error).toBeUndefined()
  })
})

describe('useMutation', () => {
  // FT3 #2: 5 klik cepat = tepat 1 POST.
  it('hanya mengirim satu POST saat dipanggil 5 kali cepat', async () => {
    let posts = 0
    server.use(
      http.post(`${API}/penugasan`, async () => {
        posts++
        await delay(100)
        return HttpResponse.json({ id_penugasan: 1 }, { status: 201 })
      }),
    )
    const { result } = renderHook(() => useMutation(tugaskan))
    await act(async () => {
      await Promise.all(
        Array.from({ length: 5 }, () => result.current.jalankan({ kode_kelompok: 'K-1', kode_proyek: 'P-1' })),
      )
    })
    expect(posts).toBe(1)
    expect(result.current.loading).toBe(false)
  })

  it('menyimpan ApiError dan boleh dipanggil lagi setelah selesai', async () => {
    server.use(
      http.post(`${API}/penugasan`, () =>
        HttpResponse.json({ error: { kode: 'KUOTA_HABIS', pesan: 'Penuh', detail: {} } }, { status: 409 }),
      ),
    )
    const { result } = renderHook(() => useMutation(tugaskan))
    let hasil: unknown = 'belum'
    await act(async () => {
      hasil = await result.current.jalankan({ kode_kelompok: 'K-1', kode_proyek: 'P-1' })
    })
    expect(hasil).toBeUndefined()
    expect(result.current.error?.kode).toBe('KUOTA_HABIS')
  })
})
