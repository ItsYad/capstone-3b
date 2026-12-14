import type { StatusPenugasan, StatusProyek } from '../api/tipe'

const info = 'bg-info-bg text-info-teks'
const sukses = 'bg-sukses-bg text-sukses-teks'
const netral = 'bg-nonaktif-bg text-utama'

const gaya: Record<StatusProyek | StatusPenugasan, string> = {
  terbit: sukses,
  penuh: 'bg-peringatan-bg text-peringatan-teks',
  draf: netral,
  diajukan: info,
  ditolak: 'bg-galat-bg text-galat-teks',
  ditutup: netral,
  diumumkan: sukses,
  dibatalkan: 'bg-galat-bg text-galat-teks',
}

export function LencanaStatus({ status }: { status: StatusProyek | StatusPenugasan }) {
  return <span className={`rounded px-2 py-0.5 text-sm font-medium ${gaya[status]}`}>{status}</span>
}
