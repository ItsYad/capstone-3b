import { DialogKonfirmasi } from '../../components/DialogKonfirmasi'
import { Banner } from '../../components/Keadaan'
import { Tombol } from '../../components/Tombol'
import type { useUmumkan } from './useUmumkan'

interface Props {
  draf: number
  aksi: ReturnType<typeof useUmumkan>
}

export function KartuUmumkan({ draf, aksi }: Props) {
  return (
    <div className="flex flex-col gap-3 rounded-lg border border-garis bg-white p-4">
      <h2 className="text-lg font-semibold">Umumkan</h2>
      <p>
        Penugasan draf: <strong>{draf}</strong>
      </p>
      <Tombol disabled={draf === 0} proses={aksi.loading} labelProses="Mengumumkan..." onClick={aksi.buka}>
        Umumkan semua
      </Tombol>
      {aksi.pesan && <Banner info={aksi.pesan.info}>{aksi.pesan.pesan}</Banner>}
      <DialogKonfirmasi
        terbuka={aksi.terbuka}
        judul="Umumkan semua penugasan"
        labelOk="Umumkan"
        proses={aksi.loading}
        labelProses="Mengumumkan..."
        onOk={() => void aksi.kirim()}
        onBatal={aksi.tutup}
      >
        <p>{draf} penugasan draf akan diumumkan ke mahasiswa, dosen, dan mitra.</p>
      </DialogKonfirmasi>
    </div>
  )
}
