import { IkonPengguna } from '../../components/Ikon'

export function KartuAngka({ label, angka }: { label: string; angka: number }) {
  return (
    <div className="flex items-center gap-3 rounded-lg border border-garis-halus bg-white p-4">
      <span className="flex size-10 items-center justify-center rounded-lg bg-sekunder text-utama">
        <IkonPengguna />
      </span>
      <div>
        <p className="text-sm text-teks-redup">{label}</p>
        <p className="text-2xl font-semibold">{angka}</p>
      </div>
    </div>
  )
}
