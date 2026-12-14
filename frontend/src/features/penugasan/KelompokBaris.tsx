import { useEffect, useRef } from 'react'
import type { Rekap } from '../../api/tipe'
import { Banner } from '../../components/Keadaan'
import { Tombol } from '../../components/Tombol'
import type { PesanBaris } from './useTugaskan'
import { PilihProyek } from './PilihProyek'

interface Props {
  kelompok: Rekap['kelompok_belum_ditugaskan'][number]
  proyek: Rekap['proyek_tersedia']
  pilihan: string
  pesan?: PesanBaris
  proses: boolean
  onPilih: (kode_proyek: string) => void
  onTugaskan: () => void
  onCobaLagi: () => void
}

export function KelompokBaris({ kelompok, proyek, pilihan, pesan, proses, onPilih, onTugaskan, onCobaLagi }: Props) {
  const ref = useRef<HTMLSelectElement>(null)
  // Proyek yang ditolak server dikosongkan; fokus kembali ke pilihan proyek baris ini.
  useEffect(() => {
    if (pesan?.kosongkanProyek) ref.current?.focus()
  }, [pesan])

  const { kode_kelompok } = kelompok
  return (
    <li className="flex flex-col gap-2 rounded-lg border border-garis bg-white p-3">
      <p className="text-base">
        <strong>{kode_kelompok}</strong> {kelompok.nama_kelompok} (pembimbing: {kelompok.pembimbing ?? '-'})
      </p>
      <div className="flex flex-wrap items-end gap-2">
        <div className="min-w-0 flex-1 basis-60">
          <PilihProyek ref={ref} label={`Proyek untuk ${kode_kelompok}`} sembunyikanLabel proyek={proyek} value={pilihan} onChange={onPilih} />
        </div>
        <Tombol aria-label={`Tugaskan ${kode_kelompok}`} disabled={!pilihan} proses={proses} labelProses="Menugaskan..." onClick={onTugaskan}>
          Tugaskan
        </Tombol>
      </div>
      {pesan && <PesanKonflik pesan={pesan} proses={proses} onCobaLagi={onCobaLagi} />}
    </li>
  )
}

export function PesanKonflik({ pesan, proses, onCobaLagi }: { pesan: PesanBaris; proses: boolean; onCobaLagi: () => void }) {
  return (
    <Banner info={pesan.info}>
      {pesan.pesan}
      {pesan.jaringan && (
        <Tombol varian="sekunder" className="ml-2" onClick={onCobaLagi} proses={proses}>
          Coba lagi
        </Tombol>
      )}
    </Banner>
  )
}
