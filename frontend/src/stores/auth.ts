import { useSyncExternalStore } from 'react'
import { configureClient } from '../api/client'
import type { LoginHasil, Peran } from '../api/tipe'

export interface Pengguna {
  id_pengguna: number
  identitas: string
  nama: string
  peran: Peran
}

interface AuthData {
  token: string | null
  pengguna: Pengguna | null
  /** Epoch ms dari kedaluwarsa_pada. */
  exp: number | null
  /** Pesan untuk halaman login ("Sesi berakhir, ..."), dibaca sekali. */
  pesan: string | null
  /** Hash rute tempat sesi berakhir; login berhasil kembali ke sini. */
  kembaliKe: string | null
}

interface AuthState extends AuthData {
  masuk: (h: LoginHasil) => void
  keluar: () => void
  /** Sesi habis (401 atau exp lewat): hapus token, ingat halaman dan beri pesan. */
  sesiBerakhir: () => void
  hapusPesan: () => void
}

const KUNCI = 'auth'
const kosong: AuthData = { token: null, pengguna: null, exp: null, pesan: null, kembaliKe: null }

// Sesi disimpan di sessionStorage: bertahan saat reload, hilang saat tab ditutup (proposal bagian E).
function bacaSesi(): AuthData {
  try {
    const teks = sessionStorage.getItem(KUNCI)
    return teks ? { ...kosong, ...JSON.parse(teks) } : kosong
  } catch {
    return kosong
  }
}

function simpanSesi(d: AuthData): void {
  try {
    sessionStorage.setItem(KUNCI, JSON.stringify(d))
  } catch {
    // sessionStorage tidak tersedia: sesi tetap jalan di memori
  }
}

// Store sederhana: satu objek `state` + daftar pendengar.
// Setiap kali state berubah, kita simpan ke sessionStorage dan beri tahu semua pendengar.
const pendengar = new Set<() => void>()

function ubah(sebagian: Partial<AuthData>): void {
  const { token, pengguna, exp, pesan, kembaliKe } = { ...state, ...sebagian }
  state = { ...state, token, pengguna, exp, pesan, kembaliKe }
  simpanSesi({ token, pengguna, exp, pesan, kembaliKe })
  pendengar.forEach((p) => p())
}

let state: AuthState = {
  ...bacaSesi(),
  masuk: (h) =>
    ubah({ token: h.token, pengguna: h.pengguna, exp: Date.parse(h.kedaluwarsa_pada), pesan: null }),
  keluar: () => ubah(kosong),
  sesiBerakhir: () => {
    if (!state.token) return // sudah ditangani; hindari menimpa kembaliKe oleh 401 beruntun
    const hash = window.location.hash.replace(/^#/, '')
    ubah({
      ...kosong,
      pesan: 'Sesi berakhir, silakan masuk lagi.',
      kembaliKe: hash && !hash.startsWith('/login') ? hash : null,
    })
  },
  hapusPesan: () => ubah({ pesan: null }),
}

function langgan(p: () => void): () => void {
  pendengar.add(p)
  return () => pendengar.delete(p)
}

/** Di komponen: useAuth((s) => s.token). Di luar komponen: useAuth.getState(). */
export function useAuth<T>(pilih: (s: AuthState) => T): T {
  return useSyncExternalStore(langgan, () => pilih(state))
}
useAuth.getState = (): AuthState => state
useAuth.setState = (sebagian: Partial<AuthData>): void => ubah(sebagian)

/** Klien API membaca sesi di luar komponen lewat fungsi ini. Dipanggil sekali di main.tsx. */
export function pasangKlienAuth(): void {
  configureClient({
    getToken: () => useAuth.getState().token,
    isTokenExpired: () => {
      const { token, exp } = useAuth.getState()
      return token !== null && exp !== null && Date.now() >= exp
    },
    onUnauthorized: () => useAuth.getState().sesiBerakhir(),
  })
}
