import { useQueryClient } from '@tanstack/react-query'
import { useCallback, useEffect, useMemo, useState, type ReactNode } from 'react'
import { setUnauthorizedHandler } from '@/lib/api-client'
import { clearSession, loadSession, saveSession, type Session } from '@/lib/session'
import type { TokenResponse } from '@/types/api'
import { AuthContext } from './AuthContext'

export function AuthProvider({ children }: { children: ReactNode }) {
  const queryClient = useQueryClient()
  const [session, setSession] = useState<Session | null>(loadSession)

  const signIn = useCallback((token: TokenResponse, workspaceName: string) => {
    // The server stores workspace names lowercase.
    const next = {
      token: token.token,
      expiresAt: token.expires_at,
      workspaceName: workspaceName.toLowerCase(),
    }
    saveSession(next)
    setSession(next)
  }, [])

  const signOut = useCallback(() => {
    clearSession()
    setSession(null)
    queryClient.clear()
  }, [queryClient])

  useEffect(() => setUnauthorizedHandler(signOut), [signOut])

  const value = useMemo(() => ({ session, signIn, signOut }), [session, signIn, signOut])
  return <AuthContext value={value}>{children}</AuthContext>
}
