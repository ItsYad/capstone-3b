import { Link, NavLink, Outlet, useNavigate } from 'react-router-dom'
import { Tombol } from '../components/Tombol'
import { useAuth } from '../stores/auth'
import { menuPeran } from './menu'

export function Layout() {
  const pengguna = useAuth((s) => s.pengguna)
  const keluar = useAuth((s) => s.keluar)
  const navigate = useNavigate()
  if (!pengguna) return null

  return (
    <div className="flex min-h-screen flex-col bg-latar text-utama">
      <a href="#isi" onClick={(e) => { e.preventDefault(); document.getElementById('isi')?.focus() }} className="sr-only focus:not-sr-only focus:p-2">
        Lewati ke isi
      </a>
      <header className="border-b border-garis-halus bg-white">
        <div className="mx-auto flex max-w-6xl flex-wrap items-center gap-x-6 gap-y-2 px-4 py-2">
          <Link to="/" className="flex items-center gap-2">
            <img src="/logo-ikon.png" alt="" className="h-9" />
            <span className="font-semibold">MyIF Capstone 3-B</span>
          </Link>
          <nav aria-label="Menu utama" className="order-last flex w-full flex-wrap gap-x-4 gap-y-1 text-base sm:order-none sm:w-auto sm:flex-1">
            {menuPeran[pengguna.peran].map((m) => (
              <NavLink
                key={m.ke}
                to={m.ke}
                className={({ isActive }) => `border-b-2 px-1 py-1 ${isActive ? 'border-sorot font-semibold' : 'border-transparent text-teks-redup hover:text-utama'}`}
              >
                {m.label}
              </NavLink>
            ))}
          </nav>
          <div className="ml-auto flex items-center gap-3 text-base">
            <span>
              {pengguna.nama} <span className="text-teks-redup">({pengguna.peran})</span>
            </span>
            <Tombol
              varian="sekunder"
              onClick={() => {
                // Pindah ke /login dulu, baru hapus sesi: agar RequireAuth tidak mengingat halaman ini.
                void Promise.resolve(navigate('/login', { replace: true })).then(keluar)
              }}
            >
              Keluar
            </Tombol>
          </div>
        </div>
      </header>
      <main id="isi" tabIndex={-1} className="mx-auto w-full max-w-6xl flex-1 px-4 py-6 outline-none">
        <Outlet />
      </main>
    </div>
  )
}
