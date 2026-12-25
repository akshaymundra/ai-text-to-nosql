import { useState, type FormEvent } from 'react'
import { Link, useNavigate } from 'react-router'
import { Alert } from '@/components/ui/Alert'
import { Button } from '@/components/ui/Button'
import { Card } from '@/components/ui/Card'
import { Field } from '@/components/ui/Field'
import { Input } from '@/components/ui/Input'
import { Select } from '@/components/ui/Select'
import {
  CONNECTION_TYPE_OPTIONS,
  DEFAULT_AWS_REGION,
  DEFAULT_CONNECTION_TYPE,
  DEFAULT_LOCAL_ENDPOINT,
} from '@/constants/defaults'
import { ROUTES } from '@/constants/routes'
import type { ConnectionType } from '@/types/api'
import { useRegister } from './hooks'
import { validateRegister, type RegisterErrors, type RegisterForm } from './validation'

const INITIAL_FORM: RegisterForm = {
  name: '',
  password: '',
  confirmPassword: '',
  connectionType: DEFAULT_CONNECTION_TYPE,
  awsRegion: DEFAULT_AWS_REGION,
  endpointUrl: DEFAULT_LOCAL_ENDPOINT,
}

export function RegisterPage() {
  const navigate = useNavigate()
  const register = useRegister()
  const [form, setForm] = useState(INITIAL_FORM)
  const [errors, setErrors] = useState<RegisterErrors>({})
  const isLocal = form.connectionType === 'local'

  const update = (field: keyof RegisterForm, value: string) =>
    setForm((current) => ({ ...current, [field]: value }))

  const submit = (event: FormEvent) => {
    event.preventDefault()
    const found = validateRegister(form)
    setErrors(found)
    if (Object.keys(found).length > 0) {
      return
    }
    register.mutate(
      {
        name: form.name.trim(),
        password: form.password,
        connection_type: form.connectionType,
        aws_region: form.awsRegion.trim(),
        endpoint_url: isLocal ? form.endpointUrl.trim() : undefined,
      },
      { onSuccess: () => navigate(ROUTES.schemas, { replace: true }) },
    )
  }

  return (
    <Card title="Create a workspace">
      <form onSubmit={submit} noValidate className="flex flex-col gap-4">
        {register.error && <Alert tone="danger">{register.error.message}</Alert>}
        <Field label="Workspace name" htmlFor="name" hint="Used to sign in" error={errors.name}>
          <Input
            id="name"
            autoComplete="username"
            value={form.name}
            invalid={Boolean(errors.name)}
            onChange={(event) => update('name', event.target.value)}
          />
        </Field>
        <Field label="Password" htmlFor="password" error={errors.password}>
          <Input
            id="password"
            type="password"
            autoComplete="new-password"
            value={form.password}
            invalid={Boolean(errors.password)}
            onChange={(event) => update('password', event.target.value)}
          />
        </Field>
        <Field label="Confirm password" htmlFor="confirmPassword" error={errors.confirmPassword}>
          <Input
            id="confirmPassword"
            type="password"
            autoComplete="new-password"
            value={form.confirmPassword}
            invalid={Boolean(errors.confirmPassword)}
            onChange={(event) => update('confirmPassword', event.target.value)}
          />
        </Field>
        <Field label="Connection" htmlFor="connectionType">
          <Select
            id="connectionType"
            options={CONNECTION_TYPE_OPTIONS}
            value={form.connectionType}
            onChange={(event) => update('connectionType', event.target.value as ConnectionType)}
          />
        </Field>
        <Field label="AWS region" htmlFor="awsRegion" error={errors.awsRegion}>
          <Input
            id="awsRegion"
            value={form.awsRegion}
            invalid={Boolean(errors.awsRegion)}
            onChange={(event) => update('awsRegion', event.target.value)}
          />
        </Field>
        {isLocal && (
          <Field label="DynamoDB endpoint" htmlFor="endpointUrl" error={errors.endpointUrl}>
            <Input
              id="endpointUrl"
              value={form.endpointUrl}
              invalid={Boolean(errors.endpointUrl)}
              onChange={(event) => update('endpointUrl', event.target.value)}
            />
          </Field>
        )}
        <Button type="submit" loading={register.isPending}>
          Create workspace
        </Button>
        <p className="text-center text-sm text-fg-muted">
          Already have one?{' '}
          <Link to={ROUTES.login} className="font-medium text-primary hover:underline">
            Sign in
          </Link>
        </p>
      </form>
    </Card>
  )
}
