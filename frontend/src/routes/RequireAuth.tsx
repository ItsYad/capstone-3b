import { useState } from 'react'
import { Navigate, Outlet, useLocation } from 'react-router-dom'
import { useAuth } from '../stores/auth'

export function RequireAuth() {
  const token = useAuth((s) => s.token)
  const sesiHabis = useAuth((s) => s.pesan !== null)
  const lokasi = useLocation()
  // Keluar (token hilang saat halaman terbuka, tanpa pesan sesi habis) tidak boleh diingat sebagai tujuan login.
  const [pernahMasuk, setPernahMasuk] = useState(token !== null)
  if (token && !pernahMasuk) setPernahMasuk(true)

  if (!token) {
    const dari = pernahMasuk && !sesiHabis ? undefined : lokasi.pathname + lokasi.search
    return <Navigate to="/login" replace state={dari ? { dari } : null} />
  }
  return <Outlet />
}
