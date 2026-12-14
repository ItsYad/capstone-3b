import { spawnSync } from 'node:child_process'
import { kontrak, pakaiDraf } from './kontrak.mjs'

if (pakaiDraf) console.warn('PERINGATAN: ../openapi.yaml kosong, memakai openapi.draft.yaml (draf).')
console.log(`Kontrak: ${kontrak}`)
const r = spawnSync('npx', ['openapi-typescript', kontrak, '-o', 'src/api/schema.d.ts'], { stdio: 'inherit' })
process.exit(r.status ?? 1)
