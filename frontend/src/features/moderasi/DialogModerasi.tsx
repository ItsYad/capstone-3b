import type { ApiError } from '../../api/client'
import { DialogAlasan } from '../../components/DialogAlasan'
import { DialogKonfirmasi } from '../../components/DialogKonfirmasi'
import { Banner } from '../../components/Keadaan'
import { pesanGalat } from '../../components/pesanGalat'
import type { Aksi, Jenis } from './useModerasi'

interface Props {
  aksi: Aksi | null
  galat?: ApiError
  proses: boolean
  onJalankan: (jenis: Jenis, alasan?: string) => void
  onBatal: () => void
}

/** Dialog tolak (alasan wajib) dan dialog konfirmasi tutup proyek. */
export function DialogModerasi({ aksi, galat, proses, onJalankan, onBatal }: Props) {
  const galatAlasan = galat?.status === 422 ? (galat.detail.find((x) => x.field === 'alasan_penolakan')?.pesan ?? galat.pesan) : undefined
  return (
    <>
      <DialogAlasan
        terbuka={aksi?.jenis === 'tolak'}
        judul={`Tolak proyek "${aksi?.proyek.judul ?? ''}"`}
        min={10}
        labelOk="Tolak proyek"
        labelProses="Menolak..."
        varian="bahaya"
        proses={proses}
        galat={galat && galat.status !== 422 ? pesanGalat(galat) : undefined}
        galatAlasan={galatAlasan}
        onKirim={(alasan) => onJalankan('tolak', alasan)}
        onBatal={onBatal}
      />
      <DialogKonfirmasi
        terbuka={aksi?.jenis === 'tutup'}
        judul="Tutup proyek"
        labelOk="Tutup proyek"
        varian="bahaya"
        proses={proses}
        labelProses="Menutup..."
        onOk={() => onJalankan('tutup')}
        onBatal={onBatal}
      >
        <p>Proyek &quot;{aksi?.proyek.judul}&quot; ditutup dan tidak bisa ditugaskan lagi.</p>
        {galat && aksi?.jenis === 'tutup' && (
          <div className="mt-2">
            <Banner>{pesanGalat(galat)}</Banner>
          </div>
        )}
      </DialogKonfirmasi>
    </>
  )
}
