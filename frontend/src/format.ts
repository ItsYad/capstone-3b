// Tanggal RFC 3339 dari server ditampilkan dalam WIB (Kamus Data Bersama).
const wib = new Intl.DateTimeFormat('id-ID', { timeZone: 'Asia/Jakarta', dateStyle: 'medium', timeStyle: 'short' })

export function formatWib(iso: string | null | undefined): string {
  if (!iso) return '-'
  const t = Date.parse(iso)
  return Number.isNaN(t) ? iso : `${wib.format(t)} WIB`
}
