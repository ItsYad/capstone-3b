import { Hasil } from '../../components/Halaman'
import { Banner, Kosong } from '../../components/Keadaan'
import { Paginasi } from '../../components/Paginasi'
import { Tombol } from '../../components/Tombol'
import { pesanGalat } from '../../components/pesanGalat'
import { BarisModerasi } from './BarisModerasi'
import { DialogModerasi } from './DialogModerasi'
import { useModerasi } from './useModerasi'

export default function ModerasiPage() {
  const m = useModerasi()
  const kosong = m.status === 'diajukan' ? 'Tidak ada proyek yang menunggu moderasi.' : 'Belum ada proyek terbit.'

  return (
    <section>
      <h1 className="text-xl font-semibold">Moderasi proyek</h1>
      <div role="group" aria-label="Status proyek" className="mt-3 flex gap-2">
        {(['diajukan', 'terbit'] as const).map((s) => (
          <Tombol key={s} varian={m.status === s ? 'utama' : 'sekunder'} aria-pressed={m.status === s} onClick={() => m.ubahStatus(s)}>
            {s === 'diajukan' ? 'Menunggu moderasi' : 'Terbit'}
          </Tombol>
        ))}
      </div>
      <div className="mt-3 flex flex-col gap-3 empty:hidden">
        {m.pesan && <Banner varian="sukses">{m.pesan}</Banner>}
        {m.galatAksi && !m.aksi && <Banner>{pesanGalat(m.galatAksi)}</Banner>}
      </div>
      <div className="mt-4" aria-busy={m.daftar.loading}>
        <Hasil state={m.daftar}>
          {(d) =>
            d.data.length === 0 ? (
              <Kosong teks={kosong} />
            ) : (
              <>
                <ul className="flex flex-col gap-3">
                  {d.data.map((p) => (
                    <BarisModerasi
                      key={p.kode_proyek}
                      proyek={p}
                      proses={m.proses}
                      onTerbitkan={() => void m.jalankan(p, 'terbitkan')}
                      onTolak={() => m.buka('tolak', p)}
                      onTutup={() => m.buka('tutup', p)}
                    />
                  ))}
                </ul>
                <Paginasi halaman={d.halaman} perHalaman={d.per_halaman} total={d.total} onUbah={m.ubahHalaman} />
              </>
            )
          }
        </Hasil>
      </div>
      <DialogModerasi
        aksi={m.aksi}
        galat={m.galatAksi}
        proses={m.proses}
        onJalankan={(jenis, alasan) => m.aksi && void m.jalankan(m.aksi.proyek, jenis, alasan)}
        onBatal={m.tutupDialog}
      />
    </section>
  )
}
