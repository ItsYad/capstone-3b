// Memilih berkas kontrak: openapi.yaml di akar repo bila sudah berisi, selain itu draf lokal.
import { existsSync, statSync } from 'node:fs'
import { fileURLToPath } from 'node:url'

const akar = fileURLToPath(new URL('../../openapi.yaml', import.meta.url))
const draf = fileURLToPath(new URL('../openapi.draft.yaml', import.meta.url))

export const kontrak =
  existsSync(akar) && statSync(akar).size > 0 ? akar : draf
export const pakaiDraf = kontrak === draf
