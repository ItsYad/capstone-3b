import { createHashRouter } from 'react-router-dom'
import { TidakDitemukan } from '../components/Halaman'
import LoginPage from '../features/auth/LoginPage'
import BerandaPage from '../features/beranda/BerandaPage'
import ImporPage from '../features/impor/ImporPage'
import DetailProyekPage from '../features/katalog/DetailProyekPage'
import KatalogPage from '../features/katalog/KatalogPage'
import ModerasiPage from '../features/moderasi/ModerasiPage'
import MassalPage from '../features/penugasan/MassalPage'
import PenugasanPage from '../features/penugasan/PenugasanPage'
import PenugasanSayaPage from '../features/penugasan/PenugasanSayaPage'
import FormProyekPage from '../features/proyek/FormProyekPage'
import ProyekSayaPage from '../features/proyek/ProyekSayaPage'
import RekapPage from '../features/rekap/RekapPage'
import RiwayatPage from '../features/riwayat/RiwayatPage'
import { GalatRute } from './GalatRute'
import { Layout } from './Layout'
import { RequireAuth } from './RequireAuth'
import { RequireRole } from './RequireRole'

// Hash router: nginx pada paket Docker tidak punya fallback ke index.html.
export const rute = [
  {
    path: '/',
    errorElement: <GalatRute />,
    children: [
      { path: 'login', element: <LoginPage /> },
      {
        element: <RequireAuth />,
        children: [
          {
            element: <Layout />,
            children: [
              { index: true, element: <BerandaPage /> },
              {
                element: <RequireRole peran={['mahasiswa', 'dosen', 'koordinator']} />,
                children: [{ path: 'katalog', element: <KatalogPage /> }],
              },
              { path: 'katalog/:kode_proyek', element: <DetailProyekPage /> },
              {
                element: <RequireRole peran={['mitra']} />,
                children: [
                  { path: 'proyek-saya', element: <ProyekSayaPage /> },
                  { path: 'proyek-saya/baru', element: <FormProyekPage /> },
                  { path: 'proyek-saya/:kode_proyek/ubah', element: <FormProyekPage /> },
                ],
              },
              {
                element: <RequireRole peran={['koordinator']} />,
                children: [
                  { path: 'moderasi', element: <ModerasiPage /> },
                  { path: 'penugasan', element: <PenugasanPage /> },
                  { path: 'penugasan/massal', element: <MassalPage /> },
                  { path: 'rekap', element: <RekapPage /> },
                  { path: 'riwayat', element: <RiwayatPage /> },
                  { path: 'impor', element: <ImporPage /> },
                ],
              },
              {
                element: <RequireRole peran={['mahasiswa', 'dosen', 'mitra']} />,
                children: [{ path: 'penugasan-saya', element: <PenugasanSayaPage /> }],
              },
              { path: '*', element: <TidakDitemukan /> },
            ],
          },
        ],
      },
      { path: '*', element: <TidakDitemukan /> },
    ],
  },
]

export const buatRouter = () => createHashRouter(rute)
