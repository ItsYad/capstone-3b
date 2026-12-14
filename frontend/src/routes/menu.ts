import type { Peran } from '../api/tipe'

export interface ItemMenu {
  ke: string
  label: string
}

// Menu per peran hanya kenyamanan; 403 dari server tetap ditangani di tiap halaman.
export const menuPeran: Record<Peran, ItemMenu[]> = {
  mahasiswa: [
    { ke: '/katalog', label: 'Katalog' },
    { ke: '/penugasan-saya', label: 'Penugasan saya' },
  ],
  dosen: [
    { ke: '/katalog', label: 'Katalog' },
    { ke: '/penugasan-saya', label: 'Penugasan saya' },
  ],
  mitra: [
    { ke: '/proyek-saya', label: 'Proyek saya' },
    { ke: '/penugasan-saya', label: 'Penugasan saya' },
  ],
  koordinator: [
    { ke: '/katalog', label: 'Katalog' },
    { ke: '/moderasi', label: 'Moderasi' },
    { ke: '/penugasan', label: 'Penugasan' },
    { ke: '/rekap', label: 'Rekap' },
    { ke: '/riwayat', label: 'Riwayat' },
    { ke: '/impor', label: 'Impor' },
  ],
}
