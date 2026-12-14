import { render, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { http, HttpResponse } from 'msw'
import { createMemoryRouter, RouterProvider } from 'react-router-dom'
import { beforeEach, describe, expect, it } from 'vitest'
import { rute } from '../../routes/router'
import { pasangKlienAuth, useAuth } from '../../stores/auth'
import { API } from '../../test/handlers'
import { server } from '../../test/server'

const proyek = { kode_proyek: 'P-1', kode_mitra: 'M-1', mitra: 'PT Uji', judul: 'Judul Uji', deskripsi: 'x'.repeat(30), teknologi: ['go'], status: 'diajukan', sisa_kuota: 0, dibuat_pada: '2026-11-25T10:15:00+07:00' }
const daftar = (data: unknown[]) => ({ halaman: 1, per_halaman: 20, total: data.length, data })
const galat = (kode: string, pesan: string, status: number, detail: Record<string, unknown> = {}) => HttpResponse.json({ error: { kode, pesan, detail } }, { status })

function tampil() {
  render(<RouterProvider router={createMemoryRouter(rute, { initialEntries: ['/moderasi'] })} />)
}

beforeEach(() => {
  pasangKlienAuth()
  useAuth.setState({ token: 't', exp: Date.now() + 1e6, pengguna: { email: 'uji@myif.id', identitas: 'K-1', nama: 'Koor', peran: 'koordinator' } })
})

describe('moderasi', () => {
  it('meminta antrean berstatus diajukan dan menerbitkan lalu memuat ulang', async () => {
    let status = ''
    let gets = 0
    let body: unknown
    server.use(
      http.get(`${API}/proyek`, ({ request }) => {
        gets++
        status = new URL(request.url).searchParams.get('status') ?? ''
        return HttpResponse.json(daftar(gets === 1 ? [proyek] : []))
      }),
      http.post(`${API}/proyek/P-1/moderasi`, async ({ request }) => {
        body = await request.json()
        return HttpResponse.json({ ...proyek, status: 'terbit' })
      }),
    )
    tampil()
    await userEvent.click(await screen.findByRole('button', { name: 'Terbitkan' }))
    expect(await screen.findByText('Tidak ada proyek yang menunggu moderasi.')).toBeInTheDocument()
    expect(status).toBe('diajukan')
    expect(body).toEqual({ keputusan: 'terbitkan' })
    expect(screen.getByText('Proyek "Judul Uji" diterbitkan.')).toBeInTheDocument()
  })

  it('tolak: alasan kurang dari 10 karakter ditolak di dialog, lalu terkirim dengan alasan', async () => {
    let body: unknown
    let posts = 0
    server.use(
      http.get(`${API}/proyek`, () => HttpResponse.json(daftar([proyek]))),
      http.post(`${API}/proyek/P-1/moderasi`, async ({ request }) => {
        posts++
        body = await request.json()
        return HttpResponse.json({ ...proyek, status: 'ditolak' })
      }),
    )
    tampil()
    const u = userEvent.setup()
    await u.click(await screen.findByRole('button', { name: 'Tolak' }))
    const dlg = await screen.findByRole('dialog')
    await u.type(within(dlg).getByLabelText('Alasan'), 'pendek')
    await u.click(within(dlg).getByRole('button', { name: 'Tolak proyek' }))
    expect(await within(dlg).findByText('Alasan minimal 10 karakter')).toBeInTheDocument()
    expect(posts).toBe(0)
    await u.type(within(dlg).getByLabelText('Alasan'), ' sekali lengkap')
    await u.click(within(dlg).getByRole('button', { name: 'Tolak proyek' }))
    await waitFor(() => expect(posts).toBe(1))
    expect(body).toEqual({ keputusan: 'tolak', alasan_penolakan: 'pendek sekali lengkap' })
    expect(await screen.findByText('Proyek "Judul Uji" ditolak.')).toBeInTheDocument()
  })

  // D2: proyek sudah dimoderasi koordinator lain.
  it('409 STATUS_TIDAK_VALID: pesan tampil dan antrean dimuat ulang', async () => {
    let gets = 0
    server.use(
      http.get(`${API}/proyek`, () => { gets++; return HttpResponse.json(daftar(gets === 1 ? [proyek] : [])) }),
      http.post(`${API}/proyek/P-1/moderasi`, () => galat('STATUS_TIDAK_VALID', 'Proyek sudah dimoderasi.', 409)),
    )
    tampil()
    await userEvent.click(await screen.findByRole('button', { name: 'Terbitkan' }))
    expect(await screen.findByText('Proyek sudah dimoderasi.')).toBeInTheDocument()
    await waitFor(() => expect(gets).toBe(2))
    expect(await screen.findByText('Tidak ada proyek yang menunggu moderasi.')).toBeInTheDocument()
  })

  it('Terbitkan diklik 5 kali cepat: tepat 1 POST', async () => {
    let posts = 0
    server.use(
      http.get(`${API}/proyek`, () => HttpResponse.json(daftar([proyek]))),
      http.post(`${API}/proyek/P-1/moderasi`, async () => { posts++; await new Promise((r) => setTimeout(r, 400)); return HttpResponse.json({ ...proyek, status: 'terbit' }) }),
    )
    tampil()
    // delay: null = klik tanpa jeda; POST ditahan 400 ms supaya kelima klik pasti terjadi
    // selama POST pertama berjalan (tanpa ini tes bisa goyah di mesin yang lambat).
    const u = userEvent.setup({ delay: null })
    const tombol = await screen.findByRole('button', { name: 'Terbitkan' })
    for (let i = 0; i < 5; i++) await u.click(tombol)
    await waitFor(() => expect(posts).toBe(1))
    // setelah POST selesai tetap hanya 1, dan tidak ada POST susulan
    await new Promise((r) => setTimeout(r, 600))
    expect(posts).toBe(1)
  })

  it('tutup proyek terbit lewat dialog konfirmasi', async () => {
    let tutup = 0
    server.use(
      http.get(`${API}/proyek`, () => HttpResponse.json(daftar([{ ...proyek, status: 'terbit' }]))),
      http.post(`${API}/proyek/P-1/tutup`, () => { tutup++; return HttpResponse.json({ ...proyek, status: 'ditutup' }) }),
    )
    tampil()
    const u = userEvent.setup()
    await u.click(await screen.findByRole('button', { name: 'Terbit' }))
    await u.click(await screen.findByRole('button', { name: 'Tutup proyek' }))
    const dlg = await screen.findByRole('dialog')
    await u.click(within(dlg).getByRole('button', { name: 'Tutup proyek' }))
    await waitFor(() => expect(tutup).toBe(1))
  })
})
