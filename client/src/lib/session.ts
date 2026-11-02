import { STORAGE_KEYS } from '@/constants/storage'
import { readStorage, writeStorage } from './storage'

export type Session = {
  token: string
  expiresAt: string
  workspaceName: string
}

// Returns the stored session, dropping it once the token has expired.
export function loadSession(): Session | null {
  const raw = readStorage(STORAGE_KEYS.session)
  if (!raw) {
    return null
  }
  try {
    const session = JSON.parse(raw) as Session
    if (Date.parse(session.expiresAt) > Date.now()) {
      return session
    }
  } catch {
    // a corrupt value is dropped below
  }
  clearSession()
  return null
}

export function saveSession(session: Session) {
  writeStorage(STORAGE_KEYS.session, JSON.stringify(session))
}

export function clearSession() {
  writeStorage(STORAGE_KEYS.session, null)
}
