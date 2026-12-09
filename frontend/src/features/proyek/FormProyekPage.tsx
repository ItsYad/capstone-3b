import { useParams } from 'react-router-dom'
import { detailProyek } from '../../api/proyek'
import { Hasil } from '../../components/Halaman'
import { useFetch } from '../../hooks/useFetch'
import { FormProyek } from './FormProyek'
import { kosongProyek } from './skema'

export default function FormProyekPage() {
  const { kode_proyek } = useParams()
  return kode_proyek ? <FormUbah kode={kode_proyek} /> : <FormProyek awal={kosongProyek} />
}

// Mode ubah: muat dulu data proyek, lalu pasang formulir (nilai awal = isian tersimpan bila ada).
function FormUbah({ kode }: { kode: string }) {
  const state = useFetch((s) => detailProyek(kode, s), [kode])
  return (
    <Hasil state={state}>
      {(p) => (
        <FormProyek
          kode={kode}
          awal={{
            judul: p.judul,
            deskripsi: p.deskripsi,
            teknologi: p.teknologi.join(', '),
            kebutuhan_tim: p.kebutuhan_tim ?? '',
          }}
        />
      )}
    </Hasil>
  )
}
