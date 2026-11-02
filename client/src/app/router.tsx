import { createBrowserRouter, Navigate } from 'react-router'
import { AppLayout } from '@/components/layout/AppLayout'
import { AuthLayout } from '@/components/layout/AuthLayout'
import { ROUTES } from '@/constants/routes'
import { LoginPage } from '@/features/auth/LoginPage'
import { RedirectIfAuthed } from '@/features/auth/RedirectIfAuthed'
import { RegisterPage } from '@/features/auth/RegisterPage'
import { RequireAuth } from '@/features/auth/RequireAuth'
import { SchemaDetailPage } from '@/features/schemas/SchemaDetailPage'
import { SchemasPage } from '@/features/schemas/SchemasPage'
import { NotFoundPage } from './NotFoundPage'

export const router = createBrowserRouter([
  {
    element: <RedirectIfAuthed />,
    children: [
      {
        element: <AuthLayout />,
        children: [
          { path: ROUTES.login, element: <LoginPage /> },
          { path: ROUTES.register, element: <RegisterPage /> },
        ],
      },
    ],
  },
  {
    element: <RequireAuth />,
    children: [
      {
        element: <AppLayout />,
        children: [
          { path: ROUTES.home, element: <Navigate to={ROUTES.queries} replace /> },
          { path: ROUTES.schemas, element: <SchemasPage /> },
          { path: ROUTES.schemaDetail, element: <SchemaDetailPage /> },
          { path: '*', element: <NotFoundPage /> },
        ],
      },
    ],
  },
])
