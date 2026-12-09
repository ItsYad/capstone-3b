import { useEffect, useRef, useState, type FormEvent } from 'react'
import { Navigate, useLocation, useNavigate } from 'react-router-dom'
import { login } from '../../api/auth'
import type { ApiError } from '../../api/client'
import { Isian } from '../../components/Field'
import { Banner } from '../../components/Keadaan'
import { pesanGalat } from '../../components/pesanGalat'
import { Tombol } from '../../components/Tombol'
import { useMutation } from '../../hooks/useMutation'
import { useAuth } from '../../stores/auth'

export default function LoginPage() {
  const token = useAuth((s) => s.token)
  const pesanSesi = useAuth((s) => s.pesan)
  const kembaliKe = useAuth((s) => s.kembaliKe)
  const masuk = useAuth((s) => s.masuk)
  const hapusPesan = useAuth((s) => s.hapusPesan)
  const navigate = useNavigate()
  const lokasi = useLocation()

  // Isian form: state biasa. Kata sandi tidak pernah disimpan ke storage.
  const [identitas, setIdentitas] = useState('')
  const [kataSandi, setKataSandi] = useState('')
  const [galatIdentitas, setGalatIdentitas] = useState<string>()
  const [galatSandi, setGalatSandi] = useState<string>()
  const [pesanForm, setPesanForm] = useState<string>()
  const [sisa, setSisa] = useState(0) // hitung mundur 429 (detik)
  const inputIdentitas = useRef<HTMLInputElement>(null)
  const inputSandi = useRef<HTMLInputElement>(null)

  // Panggil API login. useMutation menolak klik kedua selama request pertama masih berjalan.
  const { jalankan, loading } = useMutation(login, {
    onError: (g: ApiError) => {
      if (g.status === 401) {
        setPesanForm('Identitas atau kata sandi salah')
        setKataSandi('')
        inputSandi.current?.focus()
      } else if (g.status === 429) {
        setSisa(g.retryAfter ?? 60)
        setPesanForm('Terlalu banyak percobaan')
      } else if (g.status === 422 && g.detail.some((d) => d.field === 'identitas' || d.field === 'kata_sandi')) {
        // galat validasi server ditampilkan di field yang bersangkutan
        for (const d of g.detail) {
          if (d.field === 'identitas') setGalatIdentitas(d.pesan ?? g.pesan)
          if (d.field === 'kata_sandi') setGalatSandi(d.pesan ?? g.pesan)
        }
      } else {
        setPesanForm(pesanGalat(g))
      }
    },
  })

  // Hitung mundur 429: kurangi 1 setiap detik sampai 0.
  useEffect(() => {
    if (sisa <= 0) return
    const t = setTimeout(() => setSisa((s) => s - 1), 1000)
    return () => clearTimeout(t)
  }, [sisa])

  // Setelah login, kembali ke halaman sebelum sesi berakhir, atau halaman yang tadi dituju, atau beranda.
  const tujuan = kembaliKe ?? (lokasi.state as { dari?: string } | null)?.dari ?? '/'
  if (token) return <Navigate to={tujuan} replace />

  async function kirim(e: FormEvent) {
    e.preventDefault()
    setPesanForm(undefined)
    hapusPesan()

    // Validasi di browser: dua field wajib diisi.
    const gId = identitas.trim() === '' ? 'Identitas wajib diisi' : undefined
    const gSandi = kataSandi === '' ? 'Kata sandi wajib diisi' : undefined
    setGalatIdentitas(gId)
    setGalatSandi(gSandi)
    if (gId) return inputIdentitas.current?.focus()
    if (gSandi) return inputSandi.current?.focus()

    const hasil = await jalankan({ identitas: identitas.trim(), kata_sandi: kataSandi })
    if (hasil) {
      masuk(hasil) // simpan sesi
      navigate(tujuan, { replace: true })
    }
  }

  return (
    <main className="mx-auto flex min-h-screen max-w-sm flex-col justify-center gap-4 p-4">
      <img src="/logo.png" alt="MyIF Capstone" className="mx-auto h-[72px] md:h-20" />
      <h1 className="text-center text-2xl font-semibold">Masuk</h1>
      {pesanSesi && <Banner info>{pesanSesi}</Banner>}
      {pesanForm && <Banner>{pesanForm}</Banner>}
      <form onSubmit={kirim} noValidate className="flex flex-col gap-4">
        <Isian
          ref={inputIdentitas}
          label="Identitas"
          autoComplete="username"
          galat={galatIdentitas}
          value={identitas}
          onChange={(e) => setIdentitas(e.target.value)}
        />
        <Isian
          ref={inputSandi}
          label="Kata sandi"
          type="password"
          autoComplete="current-password"
          galat={galatSandi}
          value={kataSandi}
          onChange={(e) => setKataSandi(e.target.value)}
        />
        <Tombol type="submit" proses={loading} labelProses="Masuk..." disabled={sisa > 0}>
          {sisa > 0 ? `Coba lagi dalam ${sisa} detik` : 'Masuk'}
        </Tombol>
      </form>
    </main>
  )
}
