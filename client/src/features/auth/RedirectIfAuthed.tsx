import { Navigate, Outlet } from 'react-router'
import { ROUTES } from '@/constants/routes'
import { useAuth } from './AuthContext'

export function RedirectIfAuthed() {
  const { session } = useAuth()

  if (session) {
    return <Navigate to={ROUTES.queries} replace />
  }
  return <Outlet />
}
