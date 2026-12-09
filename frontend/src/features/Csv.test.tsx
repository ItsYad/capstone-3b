import { fireEvent, render, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { http, HttpResponse } from 'msw'
import { createMemoryRouter, RouterProvider } from 'react-router-dom'
import { beforeEach, describe, expect, it } from 'vitest'
import { rute } from '../routes/router'
import { pasangKlienAuth, useAuth } from '../stores/auth'
import { API } from '../test/handlers'
import { server } from '../test/server'

function masukSebagaiKoordinator() {
  pasangKlienAuth()
  useAuth.setState({ token: 't', exp: Date.now() + 1e6, pengguna: { id_pengguna: 1, identitas: 'X', nama: 'Uji', peran: 'koordinator' } })
}
const tampil = (awal: string) => render(<RouterProvider router={createMemoryRouter(rute, { initialEntries: [awal] })} />)
const csv = () => new File(['kode_kelompok,kode_proyek\nK-1,P-1\n'], 'p.csv', { type: 'text/csv' })

beforeEach(() => {
  sessionStorage.clear()
  masukSebagaiKoordinator()
})

describe('penugasan massal (CSV)', () => {
  it('422: semua baris bermasalah tampil sebagai tabel baris, kolom, alasan', async () => {
    server.use(
      http.post(`${API}/penugasan/massal`, () =>
        HttpResponse.json(
          { error: { kode: 'VALIDASI_GAGAL', pesan: 'Ada baris bermasalah.', detail: [
            { baris: 2, field: 'kode_proyek', pesan: 'Proyek tidak ada' },
            { baris: 5, field: 'kode_kelompok', pesan: 'Kelompok sudah ditugaskan' },
          ] } },
          { status: 422 },
        ),
      ),
    )
    tampil('/penugasan/massal')
    const u = userEvent.setup()
    await u.upload(screen.getByLabelText('Berkas CSV'), csv())
    await u.click(screen.getByRole('button', { name: 'Unggah' }))
    const tabel = await screen.findByRole('table', { name: 'Baris bermasalah' })
    expect(within(tabel).getAllByRole('row')).toHaveLength(3) // header + 2 baris
    expect(within(tabel).getByText('Proyek tidak ada')).toBeInTheDocument()
    expect(within(tabel).getByText('5')).toBeInTheDocument()
  })

  // FT3 #2: unggah CSV
  it('Unggah diklik 5 kali cepat: tepat 1 POST', async () => {
    let posts = 0
    server.use(
      // Tanpa penundaan respons: FormData jsdom + fetch Node menghasilkan RequestContentLengthMismatchError
      // bila respons ditunda (batasan lingkungan tes, bukan aplikasi). Klik dikirim serempak lewat fireEvent.
      http.post(`${API}/penugasan/massal`, async () => {
        posts++
        return HttpResponse.json({ dibuat: 3 }, { status: 201 })
      }),
    )
    tampil('/penugasan/massal')
    const u = userEvent.setup()
    await u.upload(screen.getByLabelText('Berkas CSV'), csv())
    const tombol = screen.getByRole('button', { name: 'Unggah' })
    for (let i = 0; i < 5; i++) fireEvent.click(tombol)
    expect(await screen.findByText(/3 penugasan dibuat/)).toBeInTheDocument()
    expect(posts).toBe(1)
  })

  it('409 KUOTA_HABIS pada CSV: pesan server tampil', async () => {
    server.use(
      http.post(`${API}/penugasan/massal`, () =>
        HttpResponse.json({ error: { kode: 'KUOTA_HABIS', pesan: 'Proyek P-1 sudah penuh.', detail: [] } }, { status: 409 }),
      ),
    )
    tampil('/penugasan/massal')
    const u = userEvent.setup()
    await u.upload(screen.getByLabelText('Berkas CSV'), csv())
    await u.click(screen.getByRole('button', { name: 'Unggah' }))
    expect(await screen.findByText('Proyek P-1 sudah penuh.')).toBeInTheDocument()
  })
})

describe('impor', () => {
  it('mengirim ke jenis yang dipilih dan menampilkan hasil', async () => {
    let jalur = ''
    server.use(
      http.post(`${API}/impor/mitra`, ({ request }) => {
        jalur = new URL(request.url).pathname
        return HttpResponse.json({ diproses: 9, dibuat: 7, diperbarui: 2 })
      }),
    )
    tampil('/impor')
    const u = userEvent.setup()
    await u.selectOptions(screen.getByLabelText('Jenis data'), 'mitra')
    await u.upload(screen.getByLabelText('Berkas CSV'), new File(['x'], 'm.csv', { type: 'text/csv' }))
    await u.click(screen.getByRole('button', { name: 'Impor' }))
    expect(await screen.findByText('9 baris diproses: 7 dibuat, 2 diperbarui.')).toBeInTheDocument()
    expect(jalur).toContain('/impor/mitra')
  })

  it('tombol Impor nonaktif sampai berkas dipilih', () => {
    tampil('/impor')
    expect(screen.getByRole('button', { name: 'Impor' })).toBeDisabled()
  })
})
