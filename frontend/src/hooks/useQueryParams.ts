import { useCallback, useMemo } from 'react'
import { useSearchParams } from 'react-router-dom'

/** Filter dan halaman disimpan di query string URL agar bisa dimuat ulang dan dibagikan. */
export function useQueryParams() {
  const [params, setParams] = useSearchParams()

  const baca = useCallback((k: string) => params.get(k) ?? '', [params])
  const bacaBanyak = useCallback((k: string) => params.getAll(k), [params])
  const bacaAngka = useCallback(
    (k: string, bawaan: number) => {
      const n = Number(params.get(k))
      return Number.isInteger(n) && n > 0 ? n : bawaan
    },
    [params],
  )

  /** Nilai kosong/undefined menghapus kunci. Array ditulis berulang. Mengubah filter mengembalikan halaman ke 1. */
  const ubah = useCallback(
    (perubahan: Record<string, string | readonly string[] | number | undefined>, opsi?: { tetapHalaman?: boolean }) => {
      setParams(
        (lama) => {
          const baru = new URLSearchParams(lama)
          for (const [k, v] of Object.entries(perubahan)) {
            baru.delete(k)
            const nilai = Array.isArray(v) ? v : v === undefined || v === '' ? [] : [String(v)]
            nilai.forEach((x) => baru.append(k, String(x)))
          }
          if (!opsi?.tetapHalaman) baru.delete('halaman')
          if (perubahan.halaman !== undefined) baru.set('halaman', String(perubahan.halaman))
          return baru
        },
        { replace: true },
      )
    },
    [setParams],
  )

  return useMemo(() => ({ params, baca, bacaBanyak, bacaAngka, ubah }), [params, baca, bacaBanyak, bacaAngka, ubah])
}
