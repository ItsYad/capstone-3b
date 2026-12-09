import { spawnSync } from 'node:child_process'
import { kontrak, pakaiDraf } from './kontrak.mjs'

if (pakaiDraf) console.warn('PERINGATAN: ../openapi.yaml kosong, memakai openapi.draft.yaml (draf).')
const r = spawnSync('npx', ['@stoplight/prism-cli', 'mock', kontrak, '-p', '4010'], { stdio: 'inherit' })
process.exit(r.status ?? 1)
