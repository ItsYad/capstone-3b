import { useState } from 'react'
import { batalkan, pindahkan } from '../../api/penugasan'
import type { ApiError } from '../../api/client'
import type { Penugasan } from '../../api/tipe'
import { pesanGalat } from '../../components/pesanGalat'
import { useMutation } from '../../hooks/useMutation'
import { tindakanGalat } from './konflik'

type Dialog = { jenis: 'pindah' | 'batal'; p: Penugasan } | null

/** Dialog pindah dan batal untuk satu penugasan; galatnya tampil di dalam dialog. */
export function useDialogPenugasan(muatUlang: () => void) {
  const [dialog, setDialog] = useState<Dialog>(null)
  const [tujuan, setTujuan] = useState('')
  const [galat, setGalat] = useState<ApiError>()

  const pindahM = useMutation(
    async (id: number, proyek: string, alasan: string) => {
      try {
        return await pindahkan(id, { kode_proyek_tujuan: proyek, alasan })
      } finally {
        muatUlang()
      }
    },
    {
      onError: (g) => {
        setGalat(g)
        if (tindakanGalat(g)?.kosongkanProyek) setTujuan('')
      },
    },
  )
  const batalM = useMutation(
    async (id: number, alasan: string) => {
      try {
        return await batalkan(id, { alasan })
      } finally {
        muatUlang()
      }
    },
    { onError: setGalat },
  )

  const buka = (jenis: 'pindah' | 'batal', p: Penugasan) => {
    setGalat(undefined)
    setTujuan('')
    setDialog({ jenis, p })
  }
  const kirimPindah = async (alasan: string) => {
    if (dialog?.jenis !== 'pindah' || !tujuan) return setGalat(undefined)
    if (await pindahM.jalankan(dialog.p.id_penugasan, tujuan, alasan)) setDialog(null)
  }
  const kirimBatal = async (alasan: string) => {
    if (dialog?.jenis !== 'batal') return
    if (await batalM.jalankan(dialog.p.id_penugasan, alasan)) setDialog(null)
  }

  return {
    jenis: dialog?.jenis,
    tujuan,
    setTujuan,
    buka,
    tutup: () => setDialog(null),
    kirimPindah,
    kirimBatal,
    memindah: pindahM.loading,
    membatalkan: batalM.loading,
    galat: galat && galat.status !== 422 ? (tindakanGalat(galat)?.pesan ?? pesanGalat(galat)) : undefined,
    galatAlasan: galat?.status === 422 ? (galat.detail.find((d) => d.field === 'alasan')?.pesan ?? galat.pesan) : undefined,
  }
}
