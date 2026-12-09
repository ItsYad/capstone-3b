import { useCallback, useEffect, useRef, useState } from 'react'
import { ApiError, isAbortError } from '../api/client'

export interface FetchState<T> {
  data: T | undefined
  error: ApiError | undefined
  loading: boolean
  /** Ambil ulang dengan dependensi yang sama (tombol Coba lagi, muat ulang setelah 409). */
  reload: () => void
}

export function keApiError(e: unknown): ApiError {
  if (e instanceof ApiError) return e
  return new ApiError({ status: 0, kode: 'GALAT_TAK_DIKENAL', pesan: 'Terjadi kesalahan tak terduga.' })
}

/**
 * Ambil data. Tiap pemanggilan membuat AbortController; permintaan lama dibatalkan saat deps
 * berubah, reload() dipanggil, atau komponen dilepas. Hasil permintaan yang sudah dibatalkan
 * tidak pernah menyentuh state, jadi respons usang tidak bisa tampil.
 *
 * deps harus bisa di-JSON-kan (string, angka, array): nilainya menjadi kunci permintaan, dan
 * `loading` diturunkan dari kunci itu (hasil tersimpan milik kunci lain berarti masih memuat).
 * Data dari kunci sebelumnya tetap ada selama memuat, supaya daftar tidak berkedip.
 */
export function useFetch<T>(fn: (signal: AbortSignal) => Promise<T>, deps: readonly unknown[]): FetchState<T> {
  const [nomor, setNomor] = useState(0)
  const kunci = JSON.stringify([deps, nomor])
  const [hasil, setHasil] = useState<{ kunci: string; data?: T; error?: ApiError }>({ kunci: '' })
  const fnRef = useRef(fn)
  useEffect(() => {
    fnRef.current = fn
  })

  useEffect(() => {
    const ac = new AbortController()
    fnRef
      .current(ac.signal)
      .then((data) => {
        if (!ac.signal.aborted) setHasil({ kunci, data })
      })
      .catch((e: unknown) => {
        if (ac.signal.aborted || isAbortError(e)) return
        setHasil((h) => ({ kunci, data: h.data, error: keApiError(e) }))
      })
    return () => ac.abort()
  }, [kunci])

  const reload = useCallback(() => setNomor((n) => n + 1), [])
  const selesai = hasil.kunci === kunci
  return { data: hasil.data, error: selesai ? hasil.error : undefined, loading: !selesai, reload }
}
