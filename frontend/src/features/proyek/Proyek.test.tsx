import { render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { delay, http, HttpResponse } from 'msw'
import { createMemoryRouter, RouterProvider } from 'react-router-dom'
import { beforeEach, describe, expect, it } from 'vitest'
import { rute } from '../../routes/router'
import { pasangKlienAuth, useAuth } from '../../stores/auth'
import { API } from '../../test/handlers'
import { server } from '../../test/server'

const mitra = { id_pengguna: 3, identitas: 'M-1', nama: 'Mitra Uji', peran: 'mitra' as const }
const proyek = { kode_proyek: 'P-1', kode_mitra: 'M-1', mitra: 'PT Uji', judul: 'Judul Uji', deskripsi: 'x'.repeat(30), teknologi: ['go'], status: 'draf', sisa_kuota: 0, dibuat_pada: '2026-11-25T10:15:00+07:00' }
const DESKRIPSI = 'Deskripsi proyek uji yang cukup panjang.'

function tampil(awal: string) {
  const router = createMemoryRouter(rute, { initialEntries: [awal] })
  render(<RouterProvider router={router} />)
  return router
}

async function isiForm(deskripsi = DESKRIPSI) {
  const u = userEvent.setup()
  await u.type(screen.getByLabelText('Judul'), 'Sistem Antrean')
  await u.type(screen.getByLabelText('Deskripsi'), deskripsi)
  await u.type(screen.getByLabelText('Teknologi'), 'Go, React')
  return u
}

beforeEach(() => {
  sessionStorage.clear()
  pasangKlienAuth()
  useAuth.setState({ token: 't', exp: Date.now() + 1e6, pengguna: mitra, pesan: null, kembaliKe: null })
})

describe('formulir proyek mitra', () => {
  it('deskripsi 10 karakter: galat di field, tidak ada permintaan', async () => {
    let posts = 0
    server.use(http.post(`${API}/proyek`, () => { posts++; return HttpResponse.json(proyek, { status: 201 }) }))
    tampil('/proyek-saya/baru')
    const u = await isiForm('0123456789')
    await u.click(screen.getByRole('button', { name: 'Simpan draf' }))
    expect(await screen.findByText('Deskripsi minimal 20 karakter')).toBeInTheDocument()
    expect(posts).toBe(0)
  })

  it('422 dari server dipetakan ke field dan fokus pindah ke sana', async () => {
    server.use(
      http.post(`${API}/proyek`, () =>
        HttpResponse.json(
          { error: { kode: 'VALIDASI_GAGAL', pesan: 'Data tidak valid.', detail: [{ field: 'judul', pesan: 'Judul sudah dipakai' }] } },
          { status: 422 },
        ),
      ),
    )
    tampil('/proyek-saya/baru')
    const u = await isiForm()
    await u.click(screen.getByRole('button', { name: 'Simpan draf' }))
    expect(await screen.findByText('Judul sudah dipakai')).toBeInTheDocument()
    expect(screen.getByLabelText('Judul')).toHaveFocus()
  })

  // FT3 #2: Ajukan diklik 5 kali cepat = tepat 1 POST simpan dan 1 POST ajukan.
  it('Simpan dan ajukan: 5 klik cepat hanya mengirim satu permintaan per endpoint', async () => {
    let simpan = 0
    let ajukan = 0
    server.use(
      http.post(`${API}/proyek`, async () => { simpan++; await delay(100); return HttpResponse.json(proyek, { status: 201 }) }),
      http.post(`${API}/proyek/P-1/ajukan`, () => { ajukan++; return HttpResponse.json({ ...proyek, status: 'diajukan' }) }),
      http.get(`${API}/proyek`, () => HttpResponse.json({ halaman: 1, per_halaman: 20, total: 0, data: [] })),
    )
    const router = tampil('/proyek-saya/baru')
    const u = await isiForm()
    const tombol = screen.getByRole('button', { name: 'Simpan dan ajukan' })
    for (let i = 0; i < 5; i++) await u.click(tombol)
    await waitFor(() => expect(router.state.location.pathname).toBe('/proyek-saya'))
    expect(simpan).toBe(1)
    expect(ajukan).toBe(1)
    expect(await screen.findByText('Proyek "Judul Uji" diajukan untuk moderasi.')).toBeInTheDocument()
  })

  it('Simpan draf: pindah ke Proyek saya dengan pesan sukses', async () => {
    server.use(
      http.post(`${API}/proyek`, () => HttpResponse.json(proyek, { status: 201 })),
      http.get(`${API}/proyek`, () => HttpResponse.json({ halaman: 1, per_halaman: 20, total: 1, data: [proyek] })),
    )
    const router = tampil('/proyek-saya/baru')
    const u = await isiForm()
    await u.click(screen.getByRole('button', { name: 'Simpan draf' }))
    await waitFor(() => expect(router.state.location.pathname).toBe('/proyek-saya'))
    expect(await screen.findByText('Proyek disimpan sebagai draf.')).toBeInTheDocument()
  })

  // FT3 #4: 401 saat kirim, login ulang, kembali ke halaman semula, isian pulih.
  it('401 saat kirim: setelah login ulang isian pulih dan pengguna kembali ke formulir', async () => {
    server.use(
      http.post(`${API}/proyek`, () =>
        HttpResponse.json({ error: { kode: 'TOKEN_TIDAK_VALID', pesan: 'x', detail: [] } }, { status: 401 }),
      ),
      http.post(`${API}/auth/login`, () =>
        HttpResponse.json({ token: 't2', kedaluwarsa_pada: '2099-01-01T00:00:00Z', pengguna: mitra }),
      ),
    )
    const router = tampil('/proyek-saya/baru')
    const u = await isiForm()
    await u.click(screen.getByRole('button', { name: 'Simpan draf' }))
    await waitFor(() => expect(router.state.location.pathname).toBe('/login'))
    expect(screen.getByText('Sesi berakhir, silakan masuk lagi.')).toBeInTheDocument()

    await u.type(screen.getByLabelText('Identitas'), 'M-1')
    await u.type(screen.getByLabelText('Kata sandi'), 'rahasia')
    await u.click(screen.getByRole('button', { name: 'Masuk' }))
    await waitFor(() => expect(router.state.location.pathname).toBe('/proyek-saya/baru'))
    expect(await screen.findByLabelText('Judul')).toHaveValue('Sistem Antrean')
    expect(screen.getByLabelText('Deskripsi')).toHaveValue(DESKRIPSI)
    expect(screen.getByLabelText('Teknologi')).toHaveValue('Go, React')
  })
})
