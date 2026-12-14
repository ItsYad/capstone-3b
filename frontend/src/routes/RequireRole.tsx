import { Outlet } from 'react-router-dom'
import type { Peran } from '../api/tipe'
import { Terlarang } from '../components/Halaman'
import { useAuth } from '../stores/auth'

export function RequireRole({ peran }: { peran: readonly Peran[] }) {
  const p = useAuth((s) => s.pengguna?.peran)
  return p && peran.includes(p) ? <Outlet /> : <Terlarang />
}
