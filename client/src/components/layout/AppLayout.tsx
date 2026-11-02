import { Link, NavLink, Outlet } from 'react-router'
import { Button } from '@/components/ui/Button'
import { APP_NAME } from '@/constants/app'
import { ROUTES } from '@/constants/routes'
import { useAuth } from '@/features/auth/AuthContext'
import { cn } from '@/lib/cn'
import { ThemeToggle } from './ThemeToggle'

const NAV_ITEMS = [
  { to: ROUTES.queries, label: 'Queries' },
  { to: ROUTES.schemas, label: 'Schemas' },
]

export function AppLayout() {
  const { session, signOut } = useAuth()

  return (
    <div className="flex min-h-dvh flex-col">
      <header className="border-b bg-surface">
        <div className="mx-auto flex h-14 max-w-6xl items-center gap-6 px-4">
          <Link to={ROUTES.home} className="font-semibold">
            {APP_NAME}
          </Link>
          <nav className="flex gap-1">
            {NAV_ITEMS.map((item) => (
              <NavLink
                key={item.to}
                to={item.to}
                className={({ isActive }) =>
                  cn(
                    'rounded-md px-3 py-1.5 text-sm font-medium text-fg-muted hover:text-fg',
                    isActive && 'bg-primary-soft text-primary hover:text-primary',
                  )
                }
              >
                {item.label}
              </NavLink>
            ))}
          </nav>
          <div className="ml-auto flex items-center gap-3">
            <span className="hidden text-sm text-fg-muted sm:inline">{session?.workspaceName}</span>
            <ThemeToggle />
            <Button variant="secondary" size="sm" onClick={signOut}>
              Sign out
            </Button>
          </div>
        </div>
      </header>
      <main className="mx-auto w-full max-w-6xl flex-1 px-4 py-8">
        <Outlet />
      </main>
    </div>
  )
}
