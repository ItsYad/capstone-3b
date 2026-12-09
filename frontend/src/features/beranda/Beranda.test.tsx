import { render, screen } from '@testing-library/react'
import { http, HttpResponse } from 'msw'
import { createMemoryRouter, RouterProvider } from 'react-router-dom'
import { beforeEach, expect, it } from 'vitest'
import { rute } from '../../routes/router'
import { pasangKlienAuth, useAuth } from '../../stores/auth'
import { API } from '../../test/handlers'
import { server } from '../../test/server'

beforeEach(() => {
  pasangKlienAuth()
  useAuth.setState({
    token: 't',
    exp: Date.now() + 1e6,
    pengguna: { email: 'uji@myif.id', identitas: 'M-1', nama: 'Mitra Uji', peran: 'mitra' },
  })
})

it('beranda mitra: sapaan, jumlah proyek, dan menu sesuai peran', async () => {
  server.use(http.get(`${API}/proyek`, () => HttpResponse.json({ halaman: 1, per_halaman: 1, total: 4, data: [] })))
  render(<RouterProvider router={createMemoryRouter(rute, { initialEntries: ['/'] })} />)
  expect(await screen.findByText('Halo, Mitra Uji')).toBeInTheDocument()
  expect(await screen.findByText('4')).toBeInTheDocument()
  expect(screen.getAllByRole('link', { name: 'Proyek saya' }).length).toBeGreaterThan(0)
  expect(screen.queryByRole('link', { name: 'Moderasi' })).not.toBeInTheDocument()
})
