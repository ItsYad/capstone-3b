// Alias nama dari skema kontrak (src/api/schema.d.ts). Nama field tidak diubah.
import type { components } from './schema'

type S = components['schemas']

export type Peran = S['Peran']
export type StatusProyek = S['StatusProyek']
export type StatusPenugasan = S['StatusPenugasan']
export type LoginHasil = S['LoginHasil']
export type Proyek = S['Proyek']
export type ProyekInput = S['ProyekInput']
export type ModerasiInput = S['ModerasiInput']
export type Penugasan = S['Penugasan']
export type Rekap = S['Rekap']
export type Riwayat = S['Riwayat']
export type MetaPaginasi = S['MetaPaginasi']

export type Daftar<T> = MetaPaginasi & { data: T[] }
export interface Halaman {
  halaman?: number
  per_halaman?: number
}
