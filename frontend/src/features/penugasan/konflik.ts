import type { ApiError } from '../../api/client'

export interface Tindakan {
  pesan: string
  /** Pesan netral (biru), bukan galat. */
  info?: boolean
  kosongkanProyek?: boolean
  kosongkanKelompok?: boolean
}

/**
 * Perilaku antarmuka untuk tiap galat penugasan (proposal D2). Semua kasus memuat ulang rekap
 * dan daftar; yang dikembalikan di sini hanya pesan dan pilihan mana yang dikosongkan.
 * Mengembalikan null untuk galat yang bukan 409 khas modul.
 */
export function tindakanGalat(g: ApiError, kodeKelompok?: string): Tindakan | null {
  switch (g.kode) {
    case 'KUOTA_HABIS':
      return { pesan: g.pesan, kosongkanProyek: true } // pilihan kelompok tetap
    case 'PROYEK_BELUM_TERBIT':
      return { pesan: g.pesan, kosongkanProyek: true }
    case 'KELOMPOK_SUDAH_DITUGASKAN':
      return {
        pesan: `Kelompok ${kodeKelompok ?? ''} sudah ditugaskan. ${g.pesan}`.replace('  ', ' '),
        kosongkanKelompok: true,
      }
    case 'STATUS_TIDAK_VALID':
      return { pesan: g.pesan }
    case 'TIDAK_ADA_PENUGASAN':
      return { pesan: g.pesan || 'Tidak ada penugasan draf untuk diumumkan.', info: true }
    default:
      return null
  }
}
