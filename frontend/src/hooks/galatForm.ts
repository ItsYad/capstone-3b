import type { FieldValues, Path, UseFormSetError, UseFormSetFocus } from 'react-hook-form'
import { pesanField, type ApiError } from '../api/client'

/**
 * Petakan detail galat 422 ke field RHF lewat setError dan fokuskan field salah pertama.
 * Mengembalikan true bila ada detail yang cocok dengan field formulir.
 */
export function petakanGalatKeField<T extends FieldValues>(
  galat: ApiError,
  field: readonly Path<T>[],
  setError: UseFormSetError<T>,
  setFocus: UseFormSetFocus<T>,
): boolean {
  let pertama: Path<T> | undefined
  for (const f of field) {
    const pesan = pesanField(galat, f)
    if (!pesan) continue
    setError(f, { type: 'server', message: pesan })
    pertama ??= f
  }
  if (pertama) setFocus(pertama)
  return pertama !== undefined
}
