import { render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { delay, http, HttpResponse } from 'msw'
import { createMemoryRouter, RouterProvider } from 'react-router-dom'
import { beforeEach, describe, expect, it } from 'vitest'
import { rute } from '../../routes/router'
import { pasangKlienAuth, useAuth } from '../../stores/auth'
import { API } from '../../test/handlers'
import { server } from '../../test/server'

const proyek = (judul: string) => ({
  kode_proyek: 'P-1',
  kode_mitra: 'M-1',
  mitra: 'PT Uji',
  judul,
  deskripsi: 'Deskripsi proyek uji yang cukup panjang.',
  teknologi: ['go'],
  status: 'terbit',
  sisa_kuota: 1,
  dibuat_pada: '2026-11-25T10:15:00+07:00',
})
const daftar = (judul: string) => ({ halaman: 1, per_halaman: 20, total: 1, data: [proyek(judul)] })

function tampil(awal: string) {
  const router = createMemoryRouter(rute, { initialEntries: [awal] })
  render(<RouterProvider router={router} />)
  return router
}

beforeEach(() => {
  pasangKlienAuth()
  useAuth.setState({
    token: 't',
    exp: Date.now() + 1e6,
    pengguna: { email: 'uji@myif.id', identitas: '1', nama: 'Mhs', peran: 'mahasiswa' },
  })
})

describe('katalog', () => {
  // FT3 #1: respons lambat (800 ms) tiba sesudah respons cepat (50 ms) dan tidak boleh tampil.
  it('0 respons usang tampil saat filter berganti cepat', async () => {
    server.use(
      http.get(`${API}/proyek`, async ({ request }) => {
        const q = new URL(request.url).searchParams.get('q')
        await delay(q === 'lama' ? 800 : 50)
        return HttpResponse.json(daftar(q === 'lama' ? 'Judul LAMA' : 'Judul BARU'))
      }),
    )
    tampil('/katalog?q=lama')
    const u = userEvent.setup()
    const kotak = screen.getByRole('searchbox', { name: 'Cari' })
    await u.clear(kotak)
    await u.type(kotak, 'b')
    expect((await screen.findAllByText('Judul BARU')).length).toBeGreaterThan(0)
    await new Promise((r) => setTimeout(r, 900))
    expect(screen.queryByText('Judul LAMA')).not.toBeInTheDocument()
    expect(screen.getAllByText('Judul BARU').length).toBeGreaterThan(0)
  })

  it('menulis filter ke URL dan kembali ke halaman 1', async () => {
    server.use(http.get(`${API}/proyek`, () => HttpResponse.json(daftar('Judul A'))))
    const router = tampil('/katalog?halaman=3')
    const u = userEvent.setup()
    await u.type(screen.getByRole('searchbox', { name: 'Cari' }), 'go')
    await waitFor(() => expect(router.state.location.search).toContain('q=go'))
    expect(router.state.location.search).not.toContain('halaman')
  })

  it('daftar kosong: keadaan kosong; galat jaringan: pesan dan Coba lagi', async () => {
    server.use(http.get(`${API}/proyek`, () => HttpResponse.json({ halaman: 1, per_halaman: 20, total: 0, data: [] })))
    tampil('/katalog')
    expect(await screen.findByText('Tidak ada proyek yang cocok dengan filter.')).toBeInTheDocument()
  })

  it('galat jaringan: pesan galat dengan Coba lagi yang memuat ulang', async () => {
    let n = 0
    server.use(
      http.get(`${API}/proyek`, () => (++n === 1 ? HttpResponse.error() : HttpResponse.json(daftar('Pulih')))),
    )
    tampil('/katalog')
    expect(await screen.findByText('Tidak dapat menghubungi server.')).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Coba lagi' }))
    expect((await screen.findAllByText('Pulih')).length).toBeGreaterThan(0)
  })

  it('403 dari server: halaman tidak berhak menggantikan isi', async () => {
    server.use(
      http.get(`${API}/proyek`, () =>
        HttpResponse.json({ error: { kode: 'DILARANG', pesan: 'x', detail: {} } }, { status: 403 }),
      ),
    )
    tampil('/katalog')
    expect(await screen.findByText('Anda tidak berhak membuka halaman ini.')).toBeInTheDocument()
  })
})

describe('detail proyek', () => {
  it('404: pesan proyek tidak ditemukan dengan tautan kembali', async () => {
    server.use(
      http.get(`${API}/proyek/P-9`, () =>
        HttpResponse.json({ error: { kode: 'TIDAK_DITEMUKAN', pesan: 'x', detail: {} } }, { status: 404 }),
      ),
    )
    tampil('/katalog/P-9')
    expect(await screen.findByText('Proyek tidak ditemukan.')).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Kembali ke daftar proyek' })).toHaveAttribute('href', '/katalog')
  })

  it('menampilkan detail', async () => {
    server.use(http.get(`${API}/proyek/P-1`, () => HttpResponse.json(proyek('Sistem Antrean'))))
    tampil('/katalog/P-1')
    expect(await screen.findByRole('heading', { name: 'Sistem Antrean' })).toBeInTheDocument()
  })
})
