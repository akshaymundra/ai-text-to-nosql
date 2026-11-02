import { useState, type FormEvent, type KeyboardEvent } from 'react'
import { useNavigate } from 'react-router'
import { Alert } from '@/components/ui/Alert'
import { Button } from '@/components/ui/Button'
import { Card } from '@/components/ui/Card'
import { Textarea } from '@/components/ui/Textarea'
import { queryPath } from '@/constants/routes'
import { useCreateQuery } from '../hooks'

export function QueryComposer() {
  const navigate = useNavigate()
  const create = useCreateQuery()
  const [text, setText] = useState('')

  const submit = (event?: FormEvent) => {
    event?.preventDefault()
    if (!text.trim() || create.isPending) {
      return
    }
    create.mutate(text.trim(), {
      onSuccess: ({ id, timings }) => navigate(queryPath(id), { state: { timings } }),
    })
  }

  const submitOnShortcut = (event: KeyboardEvent<HTMLTextAreaElement>) => {
    if (event.key === 'Enter' && (event.metaKey || event.ctrlKey)) {
      submit()
    }
  }

  return (
    <Card title="Ask a question">
      <form onSubmit={submit} className="flex flex-col gap-3">
        {create.error && <Alert tone="danger">{create.error.message}</Alert>}
        <Textarea
          aria-label="Question"
          rows={3}
          value={text}
          onChange={(event) => setText(event.target.value)}
          onKeyDown={submitOnShortcut}
          placeholder="Get active users from acme who signed up last month"
        />
        <div className="flex items-center justify-between gap-4">
          <span className="text-xs text-fg-muted">
            {create.isPending
              ? 'Finding tables and reading your request, this takes a few seconds...'
              : 'Ctrl or Cmd + Enter to send'}
          </span>
          <Button type="submit" loading={create.isPending} disabled={!text.trim()}>
            Build query
          </Button>
        </div>
      </form>
    </Card>
  )
}
