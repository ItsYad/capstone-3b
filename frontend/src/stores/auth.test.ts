import { beforeEach, describe, expect, it } from 'vitest'
import { request } from '../api/client'
import { pasangKlienAuth, useAuth } from './auth'

const hasil = (kedaluwarsa_pada: string) => ({
  token: 'tok',
  kedaluwarsa_pada,
  pengguna: { email: 'uji@myif.id', identitas: 'K-1', nama: 'Koor', peran: 'koordinator' as const },
})

beforeEach(() => {
  useAuth.getState().keluar()
  window.location.hash = ''
  pasangKlienAuth()
})

describe('store auth', () => {
  it('masuk menyimpan token, pengguna, dan exp; keluar menghapusnya', () => {
    useAuth.getState().masuk(hasil('2099-01-01T00:00:00Z'))
    expect(useAuth.getState().token).toBe('tok')
    expect(useAuth.getState().exp).toBe(Date.parse('2099-01-01T00:00:00Z'))
    useAuth.getState().keluar()
    expect(useAuth.getState().token).toBeNull()
  })

  it('sesiBerakhir menghapus token, mengingat halaman, dan memberi pesan', () => {
    window.location.hash = '#/penugasan'
    useAuth.getState().masuk(hasil('2099-01-01T00:00:00Z'))
    useAuth.getState().sesiBerakhir()
    const s = useAuth.getState()
    expect(s.token).toBeNull()
    expect(s.kembaliKe).toBe('/penugasan')
    expect(s.pesan).toMatch(/Sesi berakhir/)
  })

  it('token kedaluwarsa: request ditolak 401 tanpa menembak jaringan dan sesi diakhiri', async () => {
    useAuth.getState().masuk(hasil('2000-01-01T00:00:00Z'))
    await expect(request('/proyek')).rejects.toMatchObject({ status: 401 })
    expect(useAuth.getState().token).toBeNull()
  })
})
