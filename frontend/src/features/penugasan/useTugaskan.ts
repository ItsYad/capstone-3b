import { useEffect, useRef, useState } from 'react'
import { tugaskan } from '../../api/penugasan'
import { ambilRekap } from '../../api/rekap'
import { pesanGalat } from '../../components/pesanGalat'
import { useMutation } from '../../hooks/useMutation'
import { ambilIsian, hapusIsian, simpanIsian } from '../../stores/isian'
import { tindakanGalat, type Tindakan } from './konflik'

const KUNCI = 'penugasan:pilihan'
type Pilihan = Record<string, string> // kode_kelompok -> kode_proyek
export interface PesanBaris extends Tindakan {
  kode_kelompok: string
  jaringan?: boolean
}

/** Pilihan proyek per kelompok, pengiriman Tugaskan, dan pesan konflik tepat di baris yang ditekan. */
export function useTugaskan(muatUlang: () => void) {
  const [pilihan, setPilihan] = useState<Pilihan>(() => ambilIsian<Pilihan>(KUNCI) ?? {})
  const [pesan, setPesan] = useState<PesanBaris | null>(null)
  const [aktif, setAktif] = useState('') // kelompok yang sedang dikirim

  // Pilihan disimpan ke sessionStorage supaya pulih setelah 401 lalu login ulang.
  useEffect(() => {
    if (Object.keys(pilihan).length) simpanIsian(KUNCI, pilihan)
    else hapusIsian(KUNCI)
  }, [pilihan])
  // Pembaruan fungsional: onError berjalan setelah await, jadi tidak boleh membaca state basi.
  const pilih = (kelompok: string, proyek: string) => setPilihan((p) => ({ ...p, [kelompok]: proyek }))
  const lepas = (kelompok: string) => setPilihan((p) => Object.fromEntries(Object.entries(p).filter(([k]) => k !== kelompok)))
  // Kelompok yang sedang dikirim, dibaca sinkron oleh onError (state belum tentu sudah dirender).
  const aktifRef = useRef('')

  // Setiap aksi, berhasil atau gagal, diikuti muat ulang: tidak ada data lama yang dipercaya.
  const kirimM = useMutation(
    async (kelompok: string, proyek: string) => {
      try {
        return await tugaskan({ kode_kelompok: kelompok, kode_proyek: proyek })
      } finally {
        muatUlang()
      }
    },
    {
      onError: (g) => {
        const aktif = aktifRef.current
        const t = tindakanGalat(g, aktif)
        setPesan({ ...(t ?? { pesan: pesanGalat(g) }), kode_kelompok: aktif, jaringan: g.status === 0 || g.status >= 500 })
        if (t?.kosongkanProyek) pilih(aktif, '')
        if (t?.kosongkanKelompok) lepas(aktif)
      },
    },
  )

  const kirim = async (kelompok: string) => {
    setPesan(null)
    aktifRef.current = kelompok
    setAktif(kelompok)
    if (await kirimM.jalankan(kelompok, pilihan[kelompok])) lepas(kelompok)
  }

  // Jaringan putus: server mungkin sudah menyimpan. Periksa rekap dulu; POST hanya diulang bila
  // kelompok itu masih belum ditugaskan.
  const cobaLagi = async (kelompok: string) => {
    try {
      const r = await ambilRekap()
      muatUlang()
      if (r.kelompok_belum_ditugaskan.some((k) => k.kode_kelompok === kelompok)) return await kirim(kelompok)
      setPesan({ kode_kelompok: kelompok, pesan: `Kelompok ${kelompok} sudah tercatat ditugaskan.`, info: true })
      lepas(kelompok)
    } catch {
      setPesan({ kode_kelompok: kelompok, pesan: 'Tidak dapat menghubungi server.' })
    }
  }

  return { pilihan, pilih, pesan, aktif, loading: kirimM.loading, kirim, cobaLagi }
}
