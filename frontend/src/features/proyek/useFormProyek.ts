import { zodResolver } from '@hookform/resolvers/zod'
import { useRef } from 'react'
import { useForm } from 'react-hook-form'
import { useNavigate } from 'react-router-dom'
import { ajukanProyek, buatProyek, ubahProyek } from '../../api/proyek'
import type { ApiError } from '../../api/client'
import { petakanGalatKeField } from '../../hooks/galatForm'
import { useMutation } from '../../hooks/useMutation'
import { ambilIsian, hapusIsian, useSimpanIsian } from '../../stores/isian'
import { keInput, skemaProyek, type NilaiProyek } from './skema'

const FIELD = ['judul', 'deskripsi', 'teknologi', 'kebutuhan_tim'] as const

/** Logika formulir proyek: validasi Zod, simpan (+ajukan), lalu pindah ke Proyek saya membawa pesan sukses. */
export function useFormProyek(kode: string | undefined, awal: NilaiProyek) {
  const kunci = `proyek:${kode ?? 'baru'}`
  const navigate = useNavigate()
  const kodeDibuat = useRef(kode) // cegah POST kedua bila ajukan gagal setelah simpan

  const form = useForm<NilaiProyek>({
    resolver: zodResolver(skemaProyek),
    defaultValues: ambilIsian<NilaiProyek>(kunci) ?? awal,
  })
  const { handleSubmit, setError, setFocus, formState: { errors } } = form
  useSimpanIsian(kunci, form)

  const simpan = useMutation(
    async (nilai: NilaiProyek, ajukan: boolean) => {
      const input = keInput(nilai)
      const hasil = kodeDibuat.current ? await ubahProyek(kodeDibuat.current, input) : await buatProyek(input)
      kodeDibuat.current = hasil.kode_proyek
      if (ajukan) await ajukanProyek(hasil.kode_proyek)
      return hasil
    },
    {
      onError: (g: ApiError) => {
        if (g.status === 422) petakanGalatKeField(g, FIELD, setError, setFocus)
      },
    },
  )

  const kirim = (ajukan: boolean) =>
    handleSubmit(async (nilai) => {
      const hasil = await simpan.jalankan(nilai, ajukan)
      if (!hasil) return
      hapusIsian(kunci)
      const pesan = ajukan ? `Proyek "${hasil.judul}" diajukan untuk moderasi.` : 'Proyek disimpan sebagai draf.'
      navigate('/proyek-saya', { replace: true, state: { pesan } })
    })

  // Galat 422 yang tidak punya field cocok tetap ditampilkan sebagai banner.
  const galatUmum = simpan.error && !(simpan.error.status === 422 && Object.keys(errors).length > 0) ? simpan.error : undefined

  return { form, kirim, loading: simpan.loading, galatUmum }
}
