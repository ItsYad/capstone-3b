import { render, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { http, HttpResponse } from 'msw'
import { createMemoryRouter, RouterProvider } from 'react-router-dom'
import { beforeEach, describe, expect, it } from 'vitest'
import { rute } from '../../routes/router'
import { pasangKlienAuth, useAuth } from '../../stores/auth'
import { API } from '../../test/handlers'
import { server } from '../../test/server'

const hasilLogin = {
  token: 'tok',
  kedaluwarsa_pada: '2099-01-01T00:00:00Z',
  pengguna: { email: 'uji@myif.id', identitas: 'K-1', nama: 'Koordinator Uji', peran: 'koordinator' },
}

function tampil(awal = '/login') {
  const router = createMemoryRouter(rute, { initialEntries: [awal] })
  render(<RouterProvider router={router} />)
  return router
}

async function isi(id = 'K-1', sandi = 'rahasia') {
  const u = userEvent.setup()
  await u.type(screen.getByLabelText('Identitas'), id)
  await u.type(screen.getByLabelText('Kata sandi'), sandi)
  await u.click(screen.getByRole('button', { name: 'Masuk' }))
}

beforeEach(() => {
  useAuth.getState().keluar()
  pasangKlienAuth()
})

describe('login', () => {
  it('berhasil: menyimpan sesi dan pindah ke beranda dengan menu peran', async () => {
    server.use(http.post(`${API}/auth/login`, () => HttpResponse.json(hasilLogin)))
    tampil()
    await isi()
    const menu = await screen.findByRole('navigation', { name: 'Menu utama' })
    expect(within(menu).getByRole('link', { name: 'Moderasi' })).toBeInTheDocument()
    expect(useAuth.getState().token).toBe('tok')
  })

  it('401: pesan di atas formulir dan kata sandi dikosongkan', async () => {
    server.use(
      http.post(`${API}/auth/login`, () =>
        HttpResponse.json({ error: { kode: 'KREDENSIAL_SALAH', pesan: 'x', detail: {} } }, { status: 401 }),
      ),
    )
    tampil()
    await isi()
    expect(await screen.findByText('Identitas atau kata sandi salah')).toBeInTheDocument()
    expect(screen.getByLabelText('Kata sandi')).toHaveValue('')
    expect(screen.getByLabelText('Identitas')).toHaveValue('K-1')
  })

  it('429: tombol nonaktif dengan hitung mundur dari Retry-After', async () => {
    server.use(
      http.post(`${API}/auth/login`, () =>
        HttpResponse.json(
          { error: { kode: 'TERLALU_BANYAK_PERCOBAAN', pesan: 'x', detail: {} } },
          { status: 429, headers: { 'Retry-After': '30' } },
        ),
      ),
    )
    tampil()
    await isi()
    expect(await screen.findByText('Terlalu banyak percobaan')).toBeInTheDocument()
    const tombol = screen.getByRole('button', { name: /Coba lagi dalam/ })
    expect(tombol).toBeDisabled()
    expect(tombol).toHaveTextContent('30')
  })

  it('sesi berakhir: setelah login kembali ke halaman semula', async () => {
    server.use(http.post(`${API}/auth/login`, () => HttpResponse.json(hasilLogin)))
    useAuth.setState({ kembaliKe: '/moderasi', pesan: 'Sesi berakhir, silakan masuk lagi.' })
    const router = tampil()
    expect(screen.getByText('Sesi berakhir, silakan masuk lagi.')).toBeInTheDocument()
    await isi()
    await waitFor(() => expect(router.state.location.pathname).toBe('/moderasi'))
  })
})

describe('rute terlindungi', () => {
  it('tanpa login: dialihkan ke /login', () => {
    const router = tampil('/penugasan')
    expect(router.state.location.pathname).toBe('/login')
  })

  it('keluar lalu masuk sebagai peran lain: mendarat di beranda, bukan halaman pengguna sebelumnya', async () => {
    const mhs = { ...hasilLogin, pengguna: { ...hasilLogin.pengguna, identitas: '1', peran: 'mahasiswa' } }
    server.use(http.post(`${API}/auth/login`, () => HttpResponse.json(mhs)))
    useAuth.setState({
      token: 't',
      exp: Date.now() + 1e6,
      pengguna: hasilLogin.pengguna as never,
    })
    const router = tampil('/penugasan')
    await userEvent.setup().click(await screen.findByRole('button', { name: 'Keluar' }))
    await waitFor(() => expect(router.state.location.pathname).toBe('/login'))
    await isi('1')
    await waitFor(() => expect(router.state.location.pathname).toBe('/'))
  })

  it('peran salah: halaman tidak berhak', () => {
    useAuth.setState({
      token: 't',
      exp: Date.now() + 1e6,
      pengguna: { email: 'uji@myif.id', identitas: '1', nama: 'Mhs', peran: 'mahasiswa' },
    })
    tampil('/penugasan')
    expect(screen.getByText('Anda tidak berhak membuka halaman ini.')).toBeInTheDocument()
  })

  it('rute tak dikenal: halaman 404', () => {
    useAuth.setState({
      token: 't',
      exp: Date.now() + 1e6,
      pengguna: { email: 'uji@myif.id', identitas: '1', nama: 'Mhs', peran: 'mahasiswa' },
    })
    tampil('/tidak-ada')
    expect(screen.getByRole('heading', { name: 'Tidak ditemukan' })).toBeInTheDocument()
  })
})
