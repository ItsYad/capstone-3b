import { render, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { delay, http, HttpResponse } from 'msw'
import { createMemoryRouter, RouterProvider } from 'react-router-dom'
import { beforeEach, describe, expect, it } from 'vitest'
import { rute } from '../../routes/router'
import { pasangKlienAuth, useAuth } from '../../stores/auth'
import { API } from '../../test/handlers'
import { server } from '../../test/server'

const koor = { email: 'uji@myif.id', identitas: 'K-1', nama: 'Koor', peran: 'koordinator' as const }
const galat = (kode: string, pesan: string, status: number) =>
  HttpResponse.json({ error: { kode, pesan, detail: {} } }, { status })

const K1 = { kode_kelompok: 'K-1', nama_kelompok: 'Kelompok Satu', pembimbing: 'Dosen A' }
const K2 = { kode_kelompok: 'K-2', nama_kelompok: 'Kelompok Dua', pembimbing: null }
const P1 = { kode_proyek: 'P-1', judul: 'Proyek Satu', kode_mitra: 'M-A' }
const P2 = { kode_proyek: 'P-2', judul: 'Proyek Dua', kode_mitra: 'M-B' }
const penugasan = (o = {}) => ({ id_penugasan: 7, kode_kelompok: 'K-9', nama_kelompok: 'Kel Sembilan', kode_proyek: 'P-3', judul_proyek: 'Proyek Tiga', status: 'draf', dibuat_pada: '2026-12-02T09:00:00+07:00', ...o })

// Keadaan server palsu, diubah per tes lalu dibaca ulang tiap GET (data selalu dimuat ulang).
let dunia: { kelompok: unknown[]; proyek: unknown[]; draf: number; daftar: unknown[] }
let counter: { rekap: number; daftar: number; post: number }

function pasangDasar() {
  server.use(
    http.get(`${API}/rekap`, () => {
      counter.rekap++
      return HttpResponse.json({ kelompok_belum_ditugaskan: dunia.kelompok, proyek_tersedia: dunia.proyek })
    }),
    http.get(`${API}/penugasan`, ({ request }) => {
      const q = new URL(request.url).searchParams
      // Jumlah draf diambil dari total GET /penugasan?status=draf&per_halaman=1 (rekap tidak memuatnya).
      if (q.get('per_halaman') === '1') {
        return HttpResponse.json({ halaman: 1, per_halaman: 1, total: dunia.draf, data: [] })
      }
      counter.daftar++
      const halaman = Number(q.get('halaman') ?? 1)
      const cocok = (dunia.daftar as { status: string }[]).filter((p) => p.status === q.get('status'))
      return HttpResponse.json({ halaman, per_halaman: 20, total: cocok.length, data: cocok.slice((halaman - 1) * 20, halaman * 20) })
    }),
  )
}

function tampil() {
  const router = createMemoryRouter(rute, { initialEntries: ['/penugasan'] })
  render(<RouterProvider router={router} />)
  return router
}

// Tiap baris kelompok punya pilihan proyek dan tombol Tugaskan sendiri.
async function pilih(u: ReturnType<typeof userEvent.setup>, kelompok = 'K-1', proyek = 'P-1') {
  await u.selectOptions(await screen.findByLabelText(`Proyek untuk ${kelompok}`), proyek)
}
const tombolTugaskan = (kelompok = 'K-1') => screen.getByRole('button', { name: `Tugaskan ${kelompok}` })

beforeEach(() => {
  sessionStorage.clear()
  dunia = { kelompok: [K1, K2], proyek: [P1, P2], draf: 0, daftar: [] }
  counter = { rekap: 0, daftar: 0, post: 0 }
  pasangKlienAuth()
  useAuth.setState({ token: 't', exp: Date.now() + 1e6, pengguna: koor, pesan: null, kembaliKe: null })
  pasangDasar()
})

describe('tugaskan', () => {
  it('201: kelompok dan proyek hilang dari pilihan, data dimuat ulang', async () => {
    server.use(
      http.post(`${API}/penugasan`, async ({ request }) => {
        counter.post++
        expect(await request.json()).toEqual({ kode_kelompok: 'K-1', kode_proyek: 'P-1' })
        dunia = { kelompok: [K2], proyek: [P2], draf: 1, daftar: [penugasan({ kode_kelompok: 'K-1', kode_proyek: 'P-1' })] }
        return HttpResponse.json(penugasan(), { status: 201 })
      }),
    )
    tampil()
    const u = userEvent.setup()
    await pilih(u)
    await u.click(tombolTugaskan())
    await waitFor(() => expect(screen.queryByLabelText('Proyek untuk K-1')).not.toBeInTheDocument()) // baris K-1 hilang
    expect(screen.queryByRole('option', { name: /P-1/ })).not.toBeInTheDocument()
    expect(await screen.findByText('1', { selector: 'strong' })).toBeInTheDocument() // penghitung draf
  })

  it('30 kelompok: 10 baris per halaman, Berikutnya menampilkan 10 berikutnya', async () => {
    dunia.kelompok = Array.from({ length: 30 }, (_, i) => ({ kode_kelompok: `K-${i + 1}`, nama_kelompok: `Kelompok ${i + 1}`, pembimbing: null }))
    tampil()
    const u = userEvent.setup()
    expect(await screen.findByLabelText('Proyek untuk K-1')).toBeInTheDocument()
    expect(screen.getAllByRole('button', { name: /^Tugaskan K-/ })).toHaveLength(10)
    expect(screen.getByText(/Halaman 1 dari 3 \(30 kelompok\)/)).toBeInTheDocument()
    await u.click(screen.getByRole('button', { name: 'Berikutnya' }))
    expect(screen.getByLabelText('Proyek untuk K-11')).toBeInTheDocument()
    expect(screen.queryByLabelText('Proyek untuk K-1')).not.toBeInTheDocument()
    expect(screen.getAllByRole('button', { name: /^Tugaskan K-/ })).toHaveLength(10)
  })

  // FT3 #2
  it('Tugaskan diklik 5 kali cepat: tepat 1 POST', async () => {
    server.use(
      http.post(`${API}/penugasan`, async () => {
        counter.post++
        await delay(150)
        return HttpResponse.json(penugasan(), { status: 201 })
      }),
    )
    tampil()
    const u = userEvent.setup()
    await pilih(u)
    const tombol = tombolTugaskan()
    for (let i = 0; i < 5; i++) await u.click(tombol)
    await waitFor(() => expect(counter.post).toBe(1))
    await new Promise((r) => setTimeout(r, 250))
    expect(counter.post).toBe(1)
  })

  // FT3 #3 (1/5): D2 KUOTA_HABIS
  it('409 KUOTA_HABIS: pesan, muat ulang, proyek dikosongkan dan terfokus, kelompok tetap', async () => {
    server.use(
      http.post(`${API}/penugasan`, () => {
        dunia.proyek = [P2] // P-1 sudah diambil koordinator lain
        return galat('KUOTA_HABIS', 'Proyek P-1 sudah ditugaskan ke kelompok lain.', 409)
      }),
    )
    tampil()
    const u = userEvent.setup()
    await pilih(u)
    const sebelum = counter.rekap
    await u.click(tombolTugaskan())
    const pesan = await screen.findByText('Proyek P-1 sudah ditugaskan ke kelompok lain.')
    expect(pesan.closest('li')).toContainElement(screen.getByLabelText('Proyek untuk K-1')) // di bawah baris K-1
    expect(screen.getByLabelText('Proyek untuk K-2').closest('li')).not.toContainElement(pesan)
    await waitFor(() => expect(counter.rekap).toBe(sebelum + 1))
    await waitFor(() => expect(screen.queryByRole('option', { name: /P-1/ })).not.toBeInTheDocument())
    const proyek = screen.getByLabelText('Proyek untuk K-1')
    expect(proyek).toHaveValue('')
    expect(proyek).toHaveFocus()
    expect(tombolTugaskan()).toBeDisabled()
  })

  // FT3 #3 (2/5)
  it('409 KELOMPOK_SUDAH_DITUGASKAN: pesan menyebut kode kelompok dan kelompok hilang dari daftar', async () => {
    server.use(
      http.post(`${API}/penugasan`, () => {
        dunia.kelompok = [K2]
        return galat('KELOMPOK_SUDAH_DITUGASKAN', 'Sudah punya penugasan aktif.', 409)
      }),
    )
    tampil()
    const u = userEvent.setup()
    await pilih(u)
    await u.click(tombolTugaskan())
    // Pesan pindah dari baris ke atas daftar saat data dimuat ulang, jadi periksa ulang, bukan satu elemen.
    await waitFor(() => expect(screen.getByText(/Kelompok K-1 sudah ditugaskan/)).toBeInTheDocument())
    await waitFor(() => expect(screen.queryByLabelText('Proyek untuk K-1')).not.toBeInTheDocument())
  })

  // FT3 #3 (3/5)
  it('409 PROYEK_BELUM_TERBIT: pesan dan proyek hilang dari pilihan', async () => {
    server.use(
      http.post(`${API}/penugasan`, () => {
        dunia.proyek = [P2]
        return galat('PROYEK_BELUM_TERBIT', 'Proyek P-1 sudah ditutup.', 409)
      }),
    )
    tampil()
    const u = userEvent.setup()
    await pilih(u)
    await u.click(tombolTugaskan())
    expect(await screen.findByText('Proyek P-1 sudah ditutup.')).toBeInTheDocument()
    await waitFor(() => expect(screen.queryByRole('option', { name: /P-1/ })).not.toBeInTheDocument())
    expect(screen.getByLabelText('Proyek untuk K-1')).toHaveValue('')
  })

  it('jaringan putus: pesan + Coba lagi; bila ternyata sudah tersimpan, POST tidak diulang', async () => {
    server.use(
      http.post(`${API}/penugasan`, () => {
        counter.post++
        dunia = { ...dunia, kelompok: [K2], draf: 1 } // server sempat menyimpan
        return HttpResponse.error()
      }),
    )
    tampil()
    const u = userEvent.setup()
    await pilih(u)
    await u.click(tombolTugaskan())
    await waitFor(() => expect(screen.getByText(/Tidak dapat menghubungi server/)).toBeInTheDocument())
    await waitFor(() => expect(screen.queryByLabelText('Proyek untuk K-1')).not.toBeInTheDocument()) // baris hilang, pesan pindah ke atas daftar
    await u.click(screen.getByRole('button', { name: 'Coba lagi' }))
    expect(await screen.findByText('Kelompok K-1 sudah tercatat ditugaskan.')).toBeInTheDocument()
    expect(counter.post).toBe(1)
  })
})

describe('umumkan', () => {
  it('dialog menyebut jumlah draf; 5 klik cepat pada Umumkan = 1 POST', async () => {
    dunia.draf = 3
    server.use(
      http.post(`${API}/penugasan/umumkan`, async () => {
        counter.post++
        await delay(150)
        dunia.draf = 0
        return HttpResponse.json({ jumlah_diumumkan: 3, diumumkan_pada: '2026-12-02T09:00:00+07:00' })
      }),
    )
    tampil()
    const u = userEvent.setup()
    await u.click(await screen.findByRole('button', { name: 'Umumkan semua' }))
    const dlg = await screen.findByRole('dialog')
    expect(within(dlg).getByText(/3 penugasan draf akan diumumkan/)).toBeInTheDocument()
    const ok = within(dlg).getByRole('button', { name: 'Umumkan' })
    for (let i = 0; i < 5; i++) await u.click(ok)
    expect(await screen.findByText('3 penugasan diumumkan.')).toBeInTheDocument()
    expect(counter.post).toBe(1)
  })

  // FT3 #3 (4/5)
  it('409 TIDAK_ADA_PENUGASAN: pesan informatif (bukan galat), penghitung 0, tombol nonaktif', async () => {
    dunia.draf = 2 // data lama di layar; server sudah 0
    server.use(
      http.post(`${API}/penugasan/umumkan`, () => {
        dunia.draf = 0
        return galat('TIDAK_ADA_PENUGASAN', 'Tidak ada penugasan draf.', 409)
      }),
    )
    tampil()
    const u = userEvent.setup()
    await u.click(await screen.findByRole('button', { name: 'Umumkan semua' }))
    await u.click(within(await screen.findByRole('dialog')).getByRole('button', { name: 'Umumkan' }))
    const pesan = await screen.findByText('Tidak ada penugasan draf.')
    expect(pesan.closest('[role="status"]')).not.toBeNull() // info, bukan role=alert
    await waitFor(() => expect(screen.getByRole('button', { name: 'Umumkan semua' })).toBeDisabled())
    expect(screen.getByText('0', { selector: 'strong' })).toBeInTheDocument()
  })
})

describe('pindah dan batal', () => {
  // FT3 #3 (5/5)
  it('409 STATUS_TIDAK_VALID saat membatalkan: pesan di dialog dan daftar dimuat ulang', async () => {
    dunia.daftar = [penugasan()]
    server.use(
      http.post(`${API}/penugasan/7/batal`, () => {
        dunia.daftar = [penugasan({ status: 'dibatalkan' })]
        return galat('STATUS_TIDAK_VALID', 'Penugasan sudah dibatalkan.', 409)
      }),
    )
    tampil()
    const u = userEvent.setup()
    await u.click(await screen.findByRole('button', { name: 'Batalkan' }))
    const dlg = await screen.findByRole('dialog')
    await u.type(within(dlg).getByLabelText('Alasan'), 'salah tempat')
    const sebelum = counter.daftar
    await u.click(within(dlg).getByRole('button', { name: 'Batalkan penugasan' }))
    expect(await within(dlg).findByText('Penugasan sudah dibatalkan.')).toBeInTheDocument()
    await waitFor(() => expect(counter.daftar).toBe(sebelum + 1))
    // baris pindah ke tab Dibatalkan, jadi hilang dari tab Draf
    await waitFor(() => expect(screen.queryByRole('button', { name: 'Pindah' })).not.toBeInTheDocument())
  })

  it('pindah: alasan kurang dari 5 karakter ditolak, lalu terkirim dengan proyek tujuan', async () => {
    dunia.daftar = [penugasan()]
    let body: unknown
    server.use(
      http.post(`${API}/penugasan/7/pindah`, async ({ request }) => {
        body = await request.json()
        return HttpResponse.json(penugasan({ kode_proyek: 'P-2' }), { status: 201 })
      }),
    )
    tampil()
    const u = userEvent.setup()
    await u.click(await screen.findByRole('button', { name: 'Pindah' }))
    const dlg = await screen.findByRole('dialog')
    await u.selectOptions(within(dlg).getByLabelText('Proyek tujuan'), 'P-2')
    await u.type(within(dlg).getByLabelText('Alasan'), 'abc')
    await u.click(within(dlg).getByRole('button', { name: 'Pindahkan' }))
    expect(await within(dlg).findByText('Alasan minimal 5 karakter')).toBeInTheDocument()
    await u.type(within(dlg).getByLabelText('Alasan'), 'defg')
    await u.click(within(dlg).getByRole('button', { name: 'Pindahkan' }))
    await waitFor(() => expect(body).toEqual({ ke_kode_proyek: 'P-2', alasan: 'abcdefg' }))
  })
})

describe('filter status', () => {
  const banyak = (jumlah: number, status: string) =>
    Array.from({ length: jumlah }, (_, i) => penugasan({ id_penugasan: i + 1, kode_kelompok: `T-${i + 1}`, status }))
  const baris = () => within(screen.getByRole('table')).getAllByRole('row').slice(1) // tanpa baris judul

  it('bawaan Draf; yang dibatalkan hanya tampil di tab Dibatalkan, tanpa tombol aksi', async () => {
    dunia.daftar = [
      penugasan({ id_penugasan: 1, kode_kelompok: 'T-1' }),
      penugasan({ id_penugasan: 2, kode_kelompok: 'T-2', status: 'dibatalkan', alasan: 'salah proyek' }),
    ]
    const router = tampil()
    const u = userEvent.setup()
    expect(await screen.findByText('T-1')).toBeInTheDocument()
    expect(screen.queryByText('T-2')).not.toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Draf' })).toHaveAttribute('aria-pressed', 'true')

    await u.click(screen.getByRole('button', { name: 'Dibatalkan' }))
    expect(await screen.findByText('T-2')).toBeInTheDocument()
    expect(screen.getByText('Alasan: salah proyek')).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Pindah' })).not.toBeInTheDocument()
    expect(router.state.location.search).toBe('?status=dibatalkan')
  })

  it('30 penugasan: 20 baris per halaman; ganti tab kembali ke halaman 1', async () => {
    dunia.daftar = banyak(30, 'draf')
    const router = tampil()
    const u = userEvent.setup()
    expect(await screen.findByText(/Halaman 1 dari 2 \(30 penugasan\)/)).toBeInTheDocument()
    expect(baris()).toHaveLength(20)
    await u.click(screen.getByRole('button', { name: 'Berikutnya' }))
    await waitFor(() => expect(baris()).toHaveLength(10))
    await u.click(screen.getByRole('button', { name: 'Diumumkan' }))
    expect(await screen.findByText('Tidak ada penugasan dengan status ini.')).toBeInTheDocument()
    expect(router.state.location.search).toBe('?status=diumumkan')
  })
})

describe('sesi', () => {
  // FT3 #4 untuk penugasan
  it('401 saat Tugaskan: setelah login ulang pilihan proyek tiap baris pulih', async () => {
    server.use(
      http.post(`${API}/penugasan`, () => galat('TOKEN_TIDAK_VALID', 'x', 401)),
      http.post(`${API}/auth/login`, () =>
        HttpResponse.json({ token: 't2', kedaluwarsa_pada: '2099-01-01T00:00:00Z', pengguna: koor }),
      ),
    )
    const router = tampil()
    const u = userEvent.setup()
    await pilih(u, 'K-2', 'P-2')
    await u.click(tombolTugaskan('K-2'))
    await waitFor(() => expect(router.state.location.pathname).toBe('/login'))
    await u.type(screen.getByLabelText('Identitas'), 'K-1')
    await u.type(screen.getByLabelText('Kata sandi'), 'rahasia')
    await u.click(screen.getByRole('button', { name: 'Masuk' }))
    await waitFor(() => expect(router.state.location.pathname).toBe('/penugasan'))
    expect(await screen.findByLabelText('Proyek untuk K-2')).toHaveValue('P-2')
    expect(screen.getByLabelText('Proyek untuk K-1')).toHaveValue('')
  })
})
