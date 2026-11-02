import {
  LOCAL_HOSTS,
  PASSWORD_MAX_BYTES,
  PASSWORD_MIN_CHARS,
  WORKSPACE_NAME_PATTERN,
} from '@/constants/validation'
import type { ConnectionType } from '@/types/api'

export type RegisterForm = {
  name: string
  password: string
  confirmPassword: string
  connectionType: ConnectionType
  awsRegion: string
  endpointUrl: string
}

export type RegisterErrors = Partial<Record<keyof RegisterForm, string>>

function isLocalUrl(value: string) {
  try {
    return (LOCAL_HOSTS as readonly string[]).includes(new URL(value).hostname)
  } catch {
    return false
  }
}

// Mirrors the server's RegisterRequest rules so most mistakes show before a round trip.
export function validateRegister(form: RegisterForm): RegisterErrors {
  const errors: RegisterErrors = {}
  if (!WORKSPACE_NAME_PATTERN.test(form.name)) {
    errors.name = 'Use 3-63 letters, digits or hyphens, starting with a letter or digit'
  }
  if (form.password.length < PASSWORD_MIN_CHARS) {
    errors.password = `Use at least ${PASSWORD_MIN_CHARS} characters`
  } else if (new TextEncoder().encode(form.password).length > PASSWORD_MAX_BYTES) {
    errors.password = `Use at most ${PASSWORD_MAX_BYTES} bytes`
  }
  if (form.confirmPassword !== form.password) {
    errors.confirmPassword = 'Passwords do not match'
  }
  if (!form.awsRegion.trim()) {
    errors.awsRegion = 'Region is required'
  }
  if (form.connectionType === 'local' && !isLocalUrl(form.endpointUrl)) {
    errors.endpointUrl = 'Use a localhost, 127.0.0.1 or [::1] URL'
  }
  return errors
}
