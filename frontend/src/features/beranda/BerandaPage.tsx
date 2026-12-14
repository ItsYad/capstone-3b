import { Link } from 'react-router-dom'
import { daftarProyek } from '../../api/proyek'
import { Hasil } from '../../components/Halaman'
import { useFetch } from '../../hooks/useFetch'
import { menuPeran } from '../../routes/menu'
import { useAuth } from '../../stores/auth'
import { AngkaKoordinator } from './AngkaKoordinator'

const label = {
  mahasiswa: 'Cari proyek mitra dan lihat penugasan kelompok Anda.',
  dosen: 'Cari proyek mitra dan lihat penugasan kelompok bimbingan Anda.',
  mitra: 'Tulis, ajukan, dan pantau proyek Anda.',
  koordinator: 'Moderasi proyek, tugaskan kelompok, dan umumkan penugasan.',
} as const

export default function BerandaPage() {
  const pengguna = useAuth((s) => s.pengguna)
  const state = useFetch((s) => daftarProyek({ halaman: 1, per_halaman: 1 }, s), [])
  if (!pengguna) return null

  return (
    <section>
      <h1 className="text-2xl font-semibold">Halo, {pengguna.nama}</h1>
      <p className="mt-1 text-teks-redup">{label[pengguna.peran]}</p>
      <div className="mt-4">
        <Hasil state={state}>
          {(d) => (
            <p className="rounded-lg border border-garis-halus bg-white p-4">
              {pengguna.peran === 'mitra' ? 'Proyek Anda' : 'Proyek di katalog'}: <strong>{d.total}</strong>
            </p>
          )}
        </Hasil>
      </div>
      {pengguna.peran === 'koordinator' && <AngkaKoordinator />}
      <ul className="mt-4 grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
        {menuPeran[pengguna.peran].map((m) => (
          <li key={m.ke}>
            <Link
              to={m.ke}
              className="block rounded-lg border border-garis-halus bg-white p-4 font-medium text-utama hover:bg-sekunder"
            >
              {m.label}
            </Link>
          </li>
        ))}
      </ul>
    </section>
  )
}
