import { Outlet } from 'react-router'
import { APP_NAME } from '@/constants/app'
import { ThemeToggle } from './ThemeToggle'

export function AuthLayout() {
  return (
    <div className="flex min-h-dvh flex-col">
      <header className="flex justify-end p-4">
        <ThemeToggle />
      </header>
      <main className="mx-auto flex w-full max-w-md flex-1 flex-col justify-center gap-6 px-4 pb-16">
        <h1 className="text-center text-2xl font-semibold">{APP_NAME}</h1>
        <Outlet />
      </main>
    </div>
  )
}
