import type { StatusPenugasan } from '../../api/tipe'
import { Tombol } from '../../components/Tombol'

const TAB: { status: StatusPenugasan; label: string }[] = [
  { status: 'draf', label: 'Draf' },
  { status: 'diumumkan', label: 'Diumumkan' },
  { status: 'dibatalkan', label: 'Dibatalkan' },
]

export function TabStatus({ aktif, onPilih }: { aktif: StatusPenugasan; onPilih: (status: StatusPenugasan) => void }) {
  return (
    <div role="group" aria-label="Filter status" className="mb-2 flex flex-wrap gap-2">
      {TAB.map((t) => (
        <Tombol
          key={t.status}
          ukuran="kecil"
          varian={t.status === aktif ? 'utama' : 'sekunder'}
          aria-pressed={t.status === aktif}
          onClick={() => onPilih(t.status)}
        >
          {t.label}
        </Tombol>
      ))}
    </div>
  )
}
