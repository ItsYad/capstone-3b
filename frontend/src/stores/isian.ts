import { useEffect, useRef } from 'react'
import type { FieldValues, UseFormReturn } from 'react-hook-form'

// Isian formulir disimpan terus selama diketik, sehingga tidak hilang saat 401 memindahkan
// pengguna ke /login. Dihapus saat kirim berhasil. Kunci per formulir, bukan per pengguna.
const awalan = 'isian:'

export function ambilIsian<T>(kunci: string): T | undefined {
  try {
    const s = sessionStorage.getItem(awalan + kunci)
    return s ? (JSON.parse(s) as T) : undefined
  } catch {
    return undefined
  }
}

export function simpanIsian(kunci: string, nilai: unknown): void {
  try {
    sessionStorage.setItem(awalan + kunci, JSON.stringify(nilai))
  } catch {
    /* sessionStorage tidak tersedia */
  }
}

export function hapusIsian(kunci: string): void {
  try {
    sessionStorage.removeItem(awalan + kunci)
  } catch {
    /* sessionStorage tidak tersedia */
  }
}

/** Simpan nilai formulir tiap berubah. Jangan dipakai untuk field kata sandi. */
export function useSimpanIsian<T extends FieldValues>(kunci: string, form: UseFormReturn<T>): void {
  const { watch } = form
  const k = useRef(kunci)
  useEffect(() => {
    const sub = watch((nilai) => simpanIsian(k.current, nilai))
    return () => sub.unsubscribe()
  }, [watch])
}
