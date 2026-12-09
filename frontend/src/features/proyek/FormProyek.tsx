import { Link } from 'react-router-dom'
import { AreaTeks, Isian } from '../../components/Field'
import { Banner } from '../../components/Keadaan'
import { pesanGalat } from '../../components/pesanGalat'
import { Tombol } from '../../components/Tombol'
import type { NilaiProyek } from './skema'
import { useFormProyek } from './useFormProyek'

/** Formulir proyek untuk mode baru (tanpa kode) dan ubah (dengan kode). */
export function FormProyek({ kode, awal }: { kode?: string; awal: NilaiProyek }) {
  const { form, kirim, loading, galatUmum } = useFormProyek(kode, awal)
  const { register, formState: { errors } } = form

  return (
    <form onSubmit={kirim(false)} noValidate className="flex max-w-2xl flex-col gap-4">
      <Link to="/proyek-saya" className="text-sm text-utama underline">
        &larr; Proyek saya
      </Link>
      <h1 className="text-xl font-semibold">{kode ? 'Ubah proyek' : 'Proyek baru'}</h1>
      {galatUmum && <Banner>{pesanGalat(galatUmum)}</Banner>}
      <Isian label="Judul" galat={errors.judul?.message} {...register('judul')} />
      <AreaTeks label="Deskripsi" rows={6} galat={errors.deskripsi?.message} {...register('deskripsi')} />
      <Isian
        label="Teknologi"
        bantuan="Pisahkan dengan koma, maksimal 10 label."
        galat={errors.teknologi?.message}
        {...register('teknologi')}
      />
      <AreaTeks label="Kebutuhan tim (opsional)" rows={3} galat={errors.kebutuhan_tim?.message} {...register('kebutuhan_tim')} />
      <div className="flex flex-wrap gap-2">
        <Tombol type="submit" varian="sekunder" proses={loading} labelProses="Menyimpan...">
          Simpan draf
        </Tombol>
        <Tombol proses={loading} labelProses="Menyimpan..." onClick={() => void kirim(true)()}>
          Simpan dan ajukan
        </Tombol>
      </div>
    </form>
  )
}
