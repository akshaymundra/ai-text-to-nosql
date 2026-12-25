import { createContext, useContext } from 'react'
import type { Session } from '@/lib/session'
import type { TokenResponse } from '@/types/api'

type AuthContextValue = {
  session: Session | null
  signIn: (token: TokenResponse, workspaceName: string) => void
  signOut: () => void
}

export const AuthContext = createContext<AuthContextValue | null>(null)

export function useAuth() {
  const value = useContext(AuthContext)
  if (!value) {
    throw new Error('useAuth must be used inside AuthProvider')
  }
  return value
}
