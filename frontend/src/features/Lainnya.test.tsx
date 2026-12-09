import { render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { http, HttpResponse } from 'msw'
import { createMemoryRouter, RouterProvider } from 'react-router-dom'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { Peran } from '../api/tipe'
import { rute } from '../routes/router'
import { pasangKlienAuth, useAuth } from '../stores/auth'
import { API } from '../test/handlers'
import { server } from '../test/server'

function masukSebagai(peran: Peran) {
  pasangKlienAuth()
  useAuth.setState({ token: 't', exp: Date.now() + 1e6, pengguna: { id_pengguna: 1, identitas: 'X', nama: 'Uji', peran } })
}
const tampil = (awal: string) => render(<RouterProvider router={createMemoryRouter(rute, { initialEntries: [awal] })} />)

beforeEach(() => sessionStorage.clear())

describe('riwayat', () => {
  beforeEach(() => masukSebagai('koordinator'))

  it('menampilkan waktu dalam WIB dan memfilter lewat kode_kelompok', async () => {
    let kelompok: string | null = ''
    server.use(
      http.get(`${API}/penugasan/riwayat`, ({ request }) => {
        kelompok = new URL(request.url).searchParams.get('kode_kelompok')
        return HttpResponse.json({ halaman: 1, per_halaman: 20, total: 1, data: [
          { id_riwayat: 1, id_penugasan: 7, aksi: 'pindah', dari_kode_proyek: 'P-1', ke_kode_proyek: 'P-2', alasan: 'bentrok jadwal', oleh: 'K-1', waktu: '2026-12-02T02:00:00Z' },
        ] })
      }),
    )
    tampil('/riwayat')
    expect(await screen.findByText(/09\.00 WIB|09:00 WIB/)).toBeInTheDocument() // 02:00Z = 09:00 WIB
    expect(screen.getByText('Alasan: bentrok jadwal')).toBeInTheDocument()
    await userEvent.type(screen.getByLabelText('Kode kelompok'), 'K-3')
    await waitFor(() => expect(kelompok).toBe('K-3'))
  })
})

describe('penugasan saya', () => {
  it('mitra: kode, nama kelompok, nama dan angkatan anggota; tanpa NRP atau email', async () => {
    masukSebagai('mitra')
    server.use(
      http.get(`${API}/penugasan`, () =>
        HttpResponse.json({ halaman: 1, per_halaman: 20, total: 1, data: [
          { id_penugasan: 1, kode_kelompok: 'K-1', nama_kelompok: 'Kelompok Satu', kode_proyek: 'P-1', judul_proyek: 'Proyek Satu', status: 'diumumkan', anggota: [{ nama: 'Budi', angkatan: 2023 }], dibuat_pada: '2026-12-01T00:00:00Z', diumumkan_pada: '2026-12-02T02:00:00Z' },
        ] }),
      ),
    )
    tampil('/penugasan-saya')
    expect(await screen.findByText('Budi (angkatan 2023)')).toBeInTheDocument()
    expect(screen.getByText(/K-1 Kelompok Satu/)).toBeInTheDocument()
    expect(document.body.textContent).not.toMatch(/nrp|@/i)
  })

  it('sebelum pengumuman: keadaan kosong', async () => {
    masukSebagai('mahasiswa')
    server.use(http.get(`${API}/penugasan`, () => HttpResponse.json({ halaman: 1, per_halaman: 20, total: 0, data: [] })))
    tampil('/penugasan-saya')
    expect(await screen.findByText('Belum ada penugasan yang diumumkan.')).toBeInTheDocument()
  })

  it('koordinator membuka /penugasan-saya: tidak berhak', () => {
    masukSebagai('koordinator')
    tampil('/penugasan-saya')
    expect(screen.getByText('Anda tidak berhak membuka halaman ini.')).toBeInTheDocument()
  })
})

describe('rekap', () => {
  it('menampilkan ringkasan dan mengunduh CSV', async () => {
    masukSebagai('koordinator')
    const buat = vi.fn(() => 'blob:x')
    URL.createObjectURL = buat
    URL.revokeObjectURL = vi.fn()
    server.use(
      http.get(`${API}/rekap`, () => HttpResponse.json({ kelompok_belum_ditugaskan: [{ kode_kelompok: 'K-1', nama_kelompok: 'Satu', jumlah_anggota: 4 }], proyek_tersedia: [], jumlah_penugasan_draf: 5 })),
      http.get(`${API}/penugasan/ekspor`, () => new HttpResponse('kode_kelompok,kode_proyek\nK-1,P-1\n', { headers: { 'Content-Type': 'text/csv' } })),
    )
    tampil('/rekap')
    expect(await screen.findByText(/K-1 - Satu/)).toBeInTheDocument()
    expect(screen.getByText('Tidak ada proyek tersedia.')).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Ekspor CSV penugasan' }))
    expect(await screen.findByText('Berkas penugasan.csv diunduh.')).toBeInTheDocument()
    expect(buat).toHaveBeenCalled()
  })
})
