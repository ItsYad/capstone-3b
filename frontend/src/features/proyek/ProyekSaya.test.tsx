import { render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { http, HttpResponse } from 'msw'
import { createMemoryRouter, RouterProvider } from 'react-router-dom'
import { beforeEach, describe, expect, it } from 'vitest'
import { rute } from '../../routes/router'
import { pasangKlienAuth, useAuth } from '../../stores/auth'
import { API } from '../../test/handlers'
import { server } from '../../test/server'

const mitra = { email: 'uji@myif.id', identitas: 'M-1', nama: 'Mitra Uji', peran: 'mitra' as const }
const proyek = { kode_proyek: 'P-1', kode_mitra: 'M-1', mitra: 'PT Uji', judul: 'Judul Uji', deskripsi: 'x'.repeat(30), teknologi: ['go'], status: 'draf', sisa_kuota: 0, dibuat_pada: '2026-11-25T10:15:00+07:00' }

const tampil = (awal: string) => render(<RouterProvider router={createMemoryRouter(rute, { initialEntries: [awal] })} />)

beforeEach(() => {
  sessionStorage.clear()
  pasangKlienAuth()
  useAuth.setState({ token: 't', exp: Date.now() + 1e6, pengguna: mitra, pesan: null, kembaliKe: null })
})

describe('proyek saya', () => {
  it('Ajukan berhasil: pesan sukses tampil', async () => {
    server.use(
      http.get(`${API}/proyek`, () => HttpResponse.json({ halaman: 1, per_halaman: 20, total: 1, data: [proyek] })),
      http.post(`${API}/proyek/P-1/ajukan`, () => HttpResponse.json({ ...proyek, status: 'diajukan' })),
    )
    tampil('/proyek-saya')
    await userEvent.click(await screen.findByRole('button', { name: 'Ajukan' }))
    expect(await screen.findByText('Proyek "Judul Uji" diajukan untuk moderasi.')).toBeInTheDocument()
  })

  it('Ajukan 409 STATUS_TIDAK_VALID: pesan tampil dan daftar dimuat ulang', async () => {
    let gets = 0
    server.use(
      http.get(`${API}/proyek`, () => { gets++; return HttpResponse.json({ halaman: 1, per_halaman: 20, total: 1, data: [proyek] }) }),
      http.post(`${API}/proyek/P-1/ajukan`, () =>
        HttpResponse.json({ error: { kode: 'STATUS_TIDAK_VALID', pesan: 'Status proyek sudah berubah.', detail: {} } }, { status: 409 }),
      ),
    )
    tampil('/proyek-saya')
    await userEvent.click(await screen.findByRole('button', { name: 'Ajukan' }))
    expect(await screen.findByText('Status proyek sudah berubah.')).toBeInTheDocument()
    await waitFor(() => expect(gets).toBe(2))
  })

  it('daftar kosong: keadaan kosong', async () => {
    server.use(http.get(`${API}/proyek`, () => HttpResponse.json({ halaman: 1, per_halaman: 20, total: 0, data: [] })))
    tampil('/proyek-saya')
    expect(await screen.findByText('Anda belum punya proyek.')).toBeInTheDocument()
  })
})

describe('peran', () => {
  it('mitra membuka /katalog: halaman tidak berhak', () => {
    tampil('/katalog')
    expect(screen.getByText('Anda tidak berhak membuka halaman ini.')).toBeInTheDocument()
  })
})
