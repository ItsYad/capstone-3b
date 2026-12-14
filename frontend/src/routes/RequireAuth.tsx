import { Navigate, Outlet, useLocation } from 'react-router-dom'
import { useAuth } from '../stores/auth'

export function RequireAuth() {
  const token = useAuth((s) => s.token)
  const lokasi = useLocation()
  if (!token) {
    return <Navigate to="/login" replace state={{ dari: lokasi.pathname + lokasi.search }} />
  }
  return <Outlet />
}
