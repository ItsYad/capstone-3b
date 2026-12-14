export type JenisIkon = 'galat' | 'info' | 'sukses' | 'peringatan'

// Jalur ikon garis 24x24 (gaya Simple Design System), tanpa library.
const jalur: Record<JenisIkon, string> = {
  galat: 'M12 21a9 9 0 1 0 0-18 9 9 0 0 0 0 18ZM15 9l-6 6M9 9l6 6',
  sukses: 'M12 21a9 9 0 1 0 0-18 9 9 0 0 0 0 18ZM8 12l3 3 5-6',
  info: 'M12 21a9 9 0 1 0 0-18 9 9 0 0 0 0 18ZM12 11v5M12 8h.01',
  peringatan: 'M12 4 2.5 20h19L12 4ZM12 10v4M12 17h.01',
}

export function Ikon({ jenis }: { jenis: JenisIkon }) {
  return (
    <svg aria-hidden="true" viewBox="0 0 24 24" className="size-5 shrink-0" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
      <path d={jalur[jenis]} />
    </svg>
  )
}

const svgGaris = 'size-5 shrink-0'

export function IkonCari() {
  return (
    <svg aria-hidden="true" viewBox="0 0 24 24" className={svgGaris} fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
      <path d="M11 19a8 8 0 1 0 0-16 8 8 0 0 0 0 16ZM21 21l-4.3-4.3" />
    </svg>
  )
}

export function IkonPengguna() {
  return (
    <svg aria-hidden="true" viewBox="0 0 24 24" className={svgGaris} fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
      <path d="M17 20v-2a4 4 0 0 0-4-4H7a4 4 0 0 0-4 4v2M10 11a4 4 0 1 0 0-8 4 4 0 0 0 0 8ZM21 20v-2a4 4 0 0 0-3-3.9M15 3.1a4 4 0 0 1 0 7.8" />
    </svg>
  )
}
