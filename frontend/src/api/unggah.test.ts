import { afterEach, describe, expect, it, vi } from 'vitest'
import { impor } from './impor'
import { unggahPenugasanMassal } from './penugasan'

// Body FormData dibaca dari fetch yang dimata-matai: field multipart harus bernama "file" (UploadCSV).
async function badanTerkirim(panggil: () => Promise<unknown>): Promise<FormData> {
  const fetchPalsu = vi.fn(() => Promise.resolve(new Response('{}', { headers: { 'Content-Type': 'application/json' } })))
  vi.stubGlobal('fetch', fetchPalsu)
  await panggil()
  const init = (fetchPalsu.mock.calls[0] as unknown as [unknown, RequestInit])[1]
  return init.body as FormData
}

const csv = new File(['x'], 'a.csv', { type: 'text/csv' })

afterEach(() => vi.unstubAllGlobals())

describe('unggah CSV', () => {
  it('impor memakai field "file"', async () => {
    const body = await badanTerkirim(() => impor('mitra', csv))
    expect(body.get('file')).toBeInstanceOf(File)
    expect(body.has('berkas')).toBe(false)
  })

  it('penugasan massal memakai field "file"', async () => {
    const body = await badanTerkirim(() => unggahPenugasanMassal(csv))
    expect(body.get('file')).toBeInstanceOf(File)
    expect(body.has('berkas')).toBe(false)
  })
})
