import { useCallback, useEffect, useRef, useState } from 'react'
import type { ApiError } from '../api/client'
import { keApiError } from './useFetch'

export interface MutationState<A extends unknown[], T> {
  /** Resolve dengan hasil; undefined bila gagal (lihat `error`) atau bila ditolak karena masih berjalan. */
  jalankan: (...args: A) => Promise<T | undefined>
  loading: boolean
  error: ApiError | undefined
  reset: () => void
}

/**
 * Kirim perubahan (POST/PUT). Panggilan kedua selama yang pertama berjalan ditolak: penjaga
 * memakai ref (sinkron), bukan state, karena klik cepat terjadi sebelum render ulang.
 * Tidak dibatalkan saat unmount: server mungkin sudah menyimpan, dan POST tidak diulang otomatis.
 */
export function useMutation<A extends unknown[], T>(
  fn: (...args: A) => Promise<T>,
  opsi?: { onError?: (e: ApiError) => void },
): MutationState<A, T> {
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState<ApiError>()
  const berjalan = useRef(false)
  const fnRef = useRef(fn)
  const opsiRef = useRef(opsi)
  useEffect(() => {
    fnRef.current = fn
    opsiRef.current = opsi
  })

  const jalankan = useCallback(async (...args: A) => {
    if (berjalan.current) return undefined
    berjalan.current = true
    setLoading(true)
    setError(undefined)
    try {
      return await fnRef.current(...args)
    } catch (e) {
      const galat = keApiError(e)
      setError(galat)
      opsiRef.current?.onError?.(galat)
      return undefined
    } finally {
      berjalan.current = false
      setLoading(false)
    }
  }, [])

  const reset = useCallback(() => setError(undefined), [])
  return { jalankan, loading, error, reset }
}
