import { http, HttpResponse } from 'msw'

// Handler bawaan; tiap tes menimpa dengan server.use(...). Alamat mutlak sesuai VITE_API_URL di vite.config.ts.
export const API = 'http://localhost/api/v1'

export const handlers = [
  http.get(`${API}/proyek`, () => HttpResponse.json({ halaman: 1, per_halaman: 20, total: 0, data: [] })),
]
