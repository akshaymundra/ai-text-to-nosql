import { useState, type FormEvent } from 'react'
import { Link, useLocation, useNavigate } from 'react-router'
import { Alert } from '@/components/ui/Alert'
import { Button } from '@/components/ui/Button'
import { Card } from '@/components/ui/Card'
import { Field } from '@/components/ui/Field'
import { Input } from '@/components/ui/Input'
import { ROUTES } from '@/constants/routes'
import { useLogin } from './hooks'

export function LoginPage() {
  const navigate = useNavigate()
  const location = useLocation()
  const login = useLogin()
  const [name, setName] = useState('')
  const [password, setPassword] = useState('')

  const submit = (event: FormEvent) => {
    event.preventDefault()
    const from = (location.state as { from?: string } | null)?.from
    login.mutate(
      { name: name.trim(), password },
      { onSuccess: () => navigate(from ?? ROUTES.queries, { replace: true }) },
    )
  }

  return (
    <Card title="Sign in to your workspace">
      <form onSubmit={submit} className="flex flex-col gap-4">
        {login.error && <Alert tone="danger">{login.error.message}</Alert>}
        <Field label="Workspace" htmlFor="name">
          <Input
            id="name"
            autoComplete="username"
            value={name}
            onChange={(event) => setName(event.target.value)}
            required
          />
        </Field>
        <Field label="Password" htmlFor="password">
          <Input
            id="password"
            type="password"
            autoComplete="current-password"
            value={password}
            onChange={(event) => setPassword(event.target.value)}
            required
          />
        </Field>
        <Button type="submit" loading={login.isPending}>
          Sign in
        </Button>
        <p className="text-center text-sm text-fg-muted">
          No workspace yet?{' '}
          <Link to={ROUTES.register} className="font-medium text-primary hover:underline">
            Create one
          </Link>
        </p>
      </form>
    </Card>
  )
}
