import { request } from './client'
import type { LoginHasil } from './tipe'

export function login(body: { identitas: string; kata_sandi: string }, signal?: AbortSignal) {
  return request<LoginHasil>('/auth/login', { method: 'POST', body, signal, auth: false })
}
