import type { Rekap } from '../../api/tipe'
import { Kosong } from '../../components/Keadaan'
import { KelompokBaris, PesanKonflik } from './KelompokBaris'
import type { useTugaskan } from './useTugaskan'

interface Props {
  rekap: Rekap
  aksi: ReturnType<typeof useTugaskan>
}

export function KelompokDaftar({ rekap, aksi }: Props) {
  const { pilihan, pilih, pesan, aktif, loading, kirim, cobaLagi } = aksi
  const ada = rekap.kelompok_belum_ditugaskan.some((k) => k.kode_kelompok === pesan?.kode_kelompok)
  return (
    <div className="flex flex-col gap-3">
      <h2 className="text-lg font-semibold">Kelompok belum ditugaskan</h2>
      {/* Kelompok yang baru ditugaskan sudah hilang dari daftar; pesannya tetap tampil di sini. */}
      {pesan && !ada && <PesanKonflik pesan={pesan} proses={false} onCobaLagi={() => void cobaLagi(pesan.kode_kelompok)} />}
      {rekap.kelompok_belum_ditugaskan.length === 0 ? (
        <Kosong teks="Semua kelompok sudah ditugaskan." />
      ) : (
        <ul className="flex flex-col gap-3">
          {rekap.kelompok_belum_ditugaskan.map((k) => (
            <KelompokBaris
              key={k.kode_kelompok}
              kelompok={k}
              proyek={rekap.proyek_tersedia}
              pilihan={pilihan[k.kode_kelompok] ?? ''}
              pesan={pesan?.kode_kelompok === k.kode_kelompok ? pesan : undefined}
              proses={loading && aktif === k.kode_kelompok}
              onPilih={(p) => pilih(k.kode_kelompok, p)}
              onTugaskan={() => void kirim(k.kode_kelompok)}
              onCobaLagi={() => void cobaLagi(k.kode_kelompok)}
            />
          ))}
        </ul>
      )}
    </div>
  )
}
