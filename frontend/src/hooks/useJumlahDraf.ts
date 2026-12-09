import { daftarPenugasan } from '../api/penugasan'
import { useFetch } from './useFetch'

/** Jumlah penugasan draf: rekap tidak menyediakannya, jadi diambil dari total GET /penugasan?status=draf. */
export const useJumlahDraf = () =>
  useFetch((s) => daftarPenugasan({ status: 'draf', per_halaman: 1 }, s).then((d) => d.total), [])
