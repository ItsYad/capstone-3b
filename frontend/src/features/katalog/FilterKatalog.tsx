import { Isian } from '../../components/Field'
import { IkonCari } from '../../components/Ikon'

interface Props {
  q: string
  teknologi: string[]
  kodeMitra: string
  urut: string
  /** Mengganti key isian Teknologi (tak terkendali) agar ikut kosong saat filter dihapus. */
  versi: number
  ubah: (perubahan: Record<string, string | string[]>) => void
}

const kelasKotak = 'w-full rounded-lg border border-garis bg-white px-3 py-2 text-base'

export function FilterKatalog({ q, teknologi, kodeMitra, urut, versi, ubah }: Props) {
  return (
    <form role="search" onSubmit={(e) => e.preventDefault()} className="mt-4 grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
      <label className="flex flex-col gap-1 text-base font-medium">
        Cari
        <span className="relative">
          <span className="pointer-events-none absolute inset-y-0 left-3 flex items-center text-teks-redup">
            <IkonCari />
          </span>
          <input
            type="search"
            value={q}
            maxLength={100}
            onChange={(e) => ubah({ q: e.target.value })}
            className={`${kelasKotak} pl-10 font-normal`}
          />
        </span>
      </label>
      <Isian
        key={versi}
        label="Teknologi (pisahkan dengan koma)"
        defaultValue={teknologi.join(', ')}
        onChange={(e) =>
          ubah({ teknologi: e.target.value.split(',').map((t) => t.trim().toLowerCase()).filter(Boolean) })
        }
      />
      <Isian label="Kode mitra" value={kodeMitra} onChange={(e) => ubah({ kode_mitra: e.target.value.trim() })} />
      <label className="flex flex-col gap-1 text-base font-medium">
        Urutkan
        <select value={urut} onChange={(e) => ubah({ urut: e.target.value })} className={`${kelasKotak} font-normal`}>
          <option value="terbaru">Terbaru</option>
          <option value="judul">Judul</option>
        </select>
      </label>
    </form>
  )
}
