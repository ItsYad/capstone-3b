import type { Rekap } from '../../api/tipe'
import { DialogAlasan } from '../../components/DialogAlasan'
import { PilihProyek } from './PilihProyek'
import type { useDialogPenugasan } from './useDialogPenugasan'

interface Props {
  proyek: Rekap['proyek_tersedia']
  aksi: ReturnType<typeof useDialogPenugasan>
}

export function DialogPenugasan({ proyek, aksi }: Props) {
  const { galat, galatAlasan } = aksi
  return (
    <>
      <DialogAlasan
        terbuka={aksi.jenis === 'pindah'}
        judul="Pindahkan penugasan"
        min={5}
        labelOk="Pindahkan"
        labelProses="Memindahkan..."
        proses={aksi.memindah}
        galat={galat}
        galatAlasan={galatAlasan}
        tambahan={<PilihProyek label="Proyek tujuan" proyek={proyek} value={aksi.tujuan} onChange={aksi.setTujuan} />}
        onKirim={(alasan) => void aksi.kirimPindah(alasan)}
        onBatal={aksi.tutup}
      />
      <DialogAlasan
        terbuka={aksi.jenis === 'batal'}
        judul="Batalkan penugasan"
        min={5}
        labelOk="Batalkan penugasan"
        labelProses="Membatalkan..."
        varian="bahaya"
        proses={aksi.membatalkan}
        galat={galat}
        galatAlasan={galatAlasan}
        onKirim={(alasan) => void aksi.kirimBatal(alasan)}
        onBatal={aksi.tutup}
      />
    </>
  )
}
