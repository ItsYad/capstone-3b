// Alias nama dari skema kontrak resmi (src/api/schema.d.ts). Nama field tidak diubah.
import type { components } from './schema'

type S = components['schemas']

// Kontrak hanya menyebut status sebagai string, jadi union ini kita definisikan sendiri (UI-SPEC).
export type Peran = 'mahasiswa' | 'dosen' | 'mitra' | 'koordinator'
export type StatusProyek = 'draf' | 'diajukan' | 'terbit' | 'ditolak' | 'penuh' | 'ditutup'
export type StatusPenugasan = 'draf' | 'diumumkan' | 'dibatalkan'

export type LoginHasil = S['LoginResponse']
export type Proyek = Omit<S['ProyekV1'], 'status'> & { status: StatusProyek }
export type ProyekInput = S['ProyekRequest']
export type ModerasiInput = S['ModerasiRequest']
export type Penugasan = Omit<S['PenugasanItem'], 'status'> & { status: StatusPenugasan }
export type Rekap = S['RekapResponse']
export type DaftarRiwayat = S['DaftarRiwayatPenugasan']
export type Riwayat = DaftarRiwayat['data'][number]
export type HasilImpor = S['LaporanImpor']
export type HasilMassal = S['PenugasanMassalResponse']
export type HasilUmumkan = S['UmumkanResponse']

export interface Daftar<T> {
  data: T[]
  halaman: number
  per_halaman: number
  total: number
}
export interface Halaman {
  halaman?: number
  per_halaman?: number
}
