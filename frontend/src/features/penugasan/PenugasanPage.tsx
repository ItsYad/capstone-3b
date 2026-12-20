import { Link } from 'react-router-dom'
import { daftarPenugasan } from '../../api/penugasan'
import { ambilRekap } from '../../api/rekap'
import type { StatusPenugasan } from '../../api/tipe'
import { Hasil } from '../../components/Halaman'
import { useFetch } from '../../hooks/useFetch'
import { useJumlahDraf } from '../../hooks/useJumlahDraf'
import { useQueryParams } from '../../hooks/useQueryParams'
import { DaftarPenugasan } from './DaftarPenugasan'
import { DialogPenugasan } from './DialogPenugasan'
import { KartuUmumkan } from './KartuUmumkan'
import { KelompokDaftar } from './KelompokDaftar'
import { TabStatus } from './TabStatus'
import { useDialogPenugasan } from './useDialogPenugasan'
import { useTugaskan } from './useTugaskan'
import { useUmumkan } from './useUmumkan'

export default function PenugasanPage() {
  const { baca, bacaAngka, ubah } = useQueryParams()
  const halaman = bacaAngka('halaman', 1)
  // ?status= kosong atau tidak dikenal jatuh ke draf.
  const q = baca('status')
  const status: StatusPenugasan = q === 'diumumkan' || q === 'dibatalkan' ? q : 'draf'
  const rekap = useFetch((s) => ambilRekap(s), [])
  const draf = useJumlahDraf()
  const daftar = useFetch((s) => daftarPenugasan({ status, halaman, per_halaman: 20 }, s), [status, halaman])

  const muatUlang = () => {
    rekap.reload()
    draf.reload()
    daftar.reload()
  }
  const tugaskan = useTugaskan(muatUlang)
  const umumkan = useUmumkan(muatUlang)
  const dialog = useDialogPenugasan(muatUlang)

  return (
    <section className="flex flex-col gap-6">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <h1 className="text-xl font-semibold">Penugasan</h1>
        <Link to="/penugasan/massal" className="text-utama underline">
          Penugasan massal (CSV)
        </Link>
      </div>

      <Hasil state={rekap}>
        {(r) => (
          <div className="grid items-start gap-6 lg:grid-cols-[2fr_1fr]">
            <KelompokDaftar rekap={r} aksi={tugaskan} />
            <KartuUmumkan draf={draf.data ?? 0} aksi={umumkan} />
          </div>
        )}
      </Hasil>

      <div aria-busy={daftar.loading}>
        <h2 className="mb-2 text-lg font-semibold">Daftar penugasan</h2>
        <TabStatus aktif={status} onPilih={(s) => ubah({ status: s })} />
        <Hasil state={daftar}>
          {(d) => (
            <div className={daftar.loading ? 'pointer-events-none opacity-50' : undefined}>
              <DaftarPenugasan
                daftar={d}
                onPindah={(p) => dialog.buka('pindah', p)}
                onBatal={(p) => dialog.buka('batal', p)}
                onHalaman={(h) => ubah({ halaman: h }, { tetapHalaman: true })}
              />
            </div>
          )}
        </Hasil>
      </div>

      <DialogPenugasan proyek={rekap.data?.proyek_tersedia ?? []} aksi={dialog} />
    </section>
  )
}
