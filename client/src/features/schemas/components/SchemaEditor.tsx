import { useRef, useState, type ChangeEvent } from 'react'
import { Alert } from '@/components/ui/Alert'
import { Button } from '@/components/ui/Button'
import { Card } from '@/components/ui/Card'
import { Textarea } from '@/components/ui/Textarea'
import { prettyJson } from '@/lib/format'
import type { TableDefinition, TableSchema } from '@/types/api'
import { useSaveSchema } from '../hooks'
import { parseDefinition } from '../parseDefinition'

type SchemaEditorProps = {
  initial?: TableDefinition
  onSaved: (schema: TableSchema) => void
  onCancel: () => void
}

export function SchemaEditor({ initial, onSaved, onCancel }: SchemaEditorProps) {
  const save = useSaveSchema()
  const fileInput = useRef<HTMLInputElement>(null)
  const [text, setText] = useState(initial ? prettyJson(initial) : '')
  const [parseError, setParseError] = useState<string>()

  const loadFile = async (event: ChangeEvent<HTMLInputElement>) => {
    const file = event.target.files?.[0]
    if (file) {
      setText(await file.text())
      setParseError(undefined)
    }
    event.target.value = ''
  }

  const submit = () => {
    const parsed = parseDefinition(text, initial?.table)
    setParseError(parsed.error)
    if (parsed.definition) {
      save.mutate(parsed.definition, { onSuccess: onSaved })
    }
  }

  const error = parseError ?? save.error?.message

  return (
    <Card
      title={initial ? `Replace ${initial.table}` : 'Add a schema'}
      actions={
        <>
          <input
            ref={fileInput}
            type="file"
            accept="application/json,.json"
            className="hidden"
            onChange={loadFile}
          />
          <Button variant="secondary" size="sm" onClick={() => fileInput.current?.click()}>
            Upload JSON file
          </Button>
        </>
      }
    >
      <div className="flex flex-col gap-4">
        <p className="text-sm text-fg-muted">
          Paste a table definition or upload one, in the same shape as the files in
          server/schemas-local. Saving embeds its access patterns, which takes a few seconds.
        </p>
        {error && <Alert tone="danger">{error}</Alert>}
        <Textarea
          aria-label="Schema JSON"
          rows={18}
          spellCheck={false}
          className="font-mono text-xs"
          value={text}
          invalid={Boolean(error)}
          onChange={(event) => setText(event.target.value)}
          placeholder='{ "table": "users", "partitionKey": "user_id", ... }'
        />
        <div className="flex justify-end gap-2">
          <Button variant="secondary" onClick={onCancel} disabled={save.isPending}>
            Cancel
          </Button>
          <Button onClick={submit} loading={save.isPending} disabled={!text.trim()}>
            {save.isPending ? 'Saving and embedding' : 'Save schema'}
          </Button>
        </div>
      </div>
    </Card>
  )
}
