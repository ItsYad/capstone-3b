import { useState } from 'react'
import { daftarProyek, moderasiProyek, tutupProyek } from '../../api/proyek'
import type { ApiError } from '../../api/client'
import type { Proyek } from '../../api/tipe'
import { useFetch } from '../../hooks/useFetch'
import { useMutation } from '../../hooks/useMutation'
import { useQueryParams } from '../../hooks/useQueryParams'

export type Jenis = 'terbitkan' | 'tolak' | 'tutup'
export type Aksi = { jenis: 'tolak' | 'tutup'; proyek: Proyek }

const pesanSukses: Partial<Record<Jenis, (judul: string) => string>> = {
  terbitkan: (j) => `Proyek "${j}" diterbitkan.`,
  tolak: (j) => `Proyek "${j}" ditolak.`,
}

/** Antrean moderasi: filter status, aksi terbitkan/tolak/tutup, galat aksi, dan pesan sukses. */
export function useModerasi() {
  const { baca, bacaAngka, ubah } = useQueryParams()
  const status = baca('status') === 'terbit' ? 'terbit' : 'diajukan'
  const halaman = bacaAngka('halaman', 1)
  const daftar = useFetch((s) => daftarProyek({ status, halaman, per_halaman: 20 }, s), [status, halaman])
  const [aksi, setAksi] = useState<Aksi | null>(null)
  const [galatAksi, setGalatAksi] = useState<ApiError>()
  const [pesan, setPesan] = useState<string>()

  // Setelah aksi, berhasil atau gagal, antrean dimuat ulang: proyek bisa sudah dimoderasi koordinator lain.
  const kerjakan = useMutation(
    async (p: Proyek, jenis: Jenis, alasan?: string) => {
      try {
        return jenis === 'tutup'
          ? await tutupProyek(p.kode_proyek)
          : await moderasiProyek(p.kode_proyek, { keputusan: jenis, alasan_penolakan: alasan })
      } finally {
        daftar.reload()
      }
    },
    { onError: setGalatAksi },
  )

  const jalankan = async (p: Proyek, jenis: Jenis, alasan?: string) => {
    setGalatAksi(undefined)
    setPesan(undefined)
    const hasil = await kerjakan.jalankan(p, jenis, alasan)
    if (!hasil) return
    setAksi(null)
    setPesan(pesanSukses[jenis]?.(p.judul))
  }

  const buka = (jenis: 'tolak' | 'tutup', proyek: Proyek) => {
    setGalatAksi(undefined)
    setAksi({ jenis, proyek })
  }

  return {
    status, daftar, aksi, galatAksi, pesan, buka, jalankan,
    tutupDialog: () => setAksi(null),
    proses: kerjakan.loading,
    ubahStatus: (s: string) => ubah({ status: s }),
    ubahHalaman: (h: number) => ubah({ halaman: h }, { tetapHalaman: true }),
  }
}
