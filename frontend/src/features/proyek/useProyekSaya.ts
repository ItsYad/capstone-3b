import { useState } from 'react'
import { useLocation } from 'react-router-dom'
import { ajukanProyek, daftarProyek } from '../../api/proyek'
import { useFetch } from '../../hooks/useFetch'
import { useMutation } from '../../hooks/useMutation'
import { useQueryParams } from '../../hooks/useQueryParams'

/** Daftar proyek mitra, aksi Ajukan, dan pesan sukses (dari aksi ini atau dikirim lewat navigate state). */
export function useProyekSaya() {
  const { bacaAngka, ubah } = useQueryParams()
  const { state: navState } = useLocation() as { state: { pesan?: string } | null }
  const [pesan, setPesan] = useState(navState?.pesan)
  const halaman = bacaAngka('halaman', 1)
  const daftar = useFetch((s) => daftarProyek({ halaman, per_halaman: 20 }, s), [halaman])

  // Setelah aksi, berhasil atau gagal, daftar dimuat ulang: status bisa berubah di server (409).
  const ajukan = useMutation(async (kode: string) => {
    setPesan(undefined)
    try {
      const hasil = await ajukanProyek(kode)
      setPesan(`Proyek "${hasil.judul}" diajukan untuk moderasi.`)
      return hasil
    } finally {
      daftar.reload()
    }
  })

  return { daftar, ajukan, pesan, ubahHalaman: (h: number) => ubah({ halaman: h }, { tetapHalaman: true }) }
}
