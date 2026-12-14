import { useState } from 'react'
import { umumkan } from '../../api/penugasan'
import { pesanGalat } from '../../components/pesanGalat'
import { useMutation } from '../../hooks/useMutation'
import { tindakanGalat, type Tindakan } from './konflik'

/** Dialog konfirmasi Umumkan dan pesan hasilnya di kartu Umumkan. */
export function useUmumkan(muatUlang: () => void) {
  const [terbuka, setTerbuka] = useState(false)
  const [pesan, setPesan] = useState<Tindakan | null>(null)

  const umumkanM = useMutation(
    async () => {
      try {
        return await umumkan()
      } finally {
        muatUlang()
      }
    },
    {
      onError: (g) => {
        setTerbuka(false)
        setPesan(tindakanGalat(g) ?? { pesan: pesanGalat(g) })
      },
    },
  )

  const kirim = async () => {
    setPesan(null)
    const h = await umumkanM.jalankan()
    if (h) {
      setTerbuka(false)
      setPesan({ pesan: `${h.jumlah_diumumkan} penugasan diumumkan.`, info: true })
    }
  }

  return { terbuka, buka: () => setTerbuka(true), tutup: () => setTerbuka(false), pesan, loading: umumkanM.loading, kirim }
}
