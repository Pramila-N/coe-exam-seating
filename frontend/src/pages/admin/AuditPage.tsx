import { useMemo, useState } from 'react'
import { Activity, ScrollText, Search } from 'lucide-react'
import { api } from '../../api/client'
import type { AuditView } from '../../api/types'
import { errorMessage, useApiData } from '../../lib/useApiData'
import {
  Alert,
  Badge,
  Card,
  EmptyState,
  Input,
  Modal,
  PageHeader,
  Spinner,
} from '../../components/ui'
import { formatDateTime, humanizeAction } from '../../lib/format'

function actionTone(action: string): 'brand' | 'emerald' | 'amber' | 'rose' | 'slate' {
  if (action.includes('published')) return 'emerald'
  if (action.includes('cancel') || action.includes('deleted')) return 'rose'
  if (action.includes('allocat')) return 'amber'
  if (action.includes('created') || action.includes('assigned')) return 'brand'
  return 'slate'
}

function prettyDetails(raw: string): string {
  try {
    return JSON.stringify(JSON.parse(raw), null, 2)
  } catch {
    return raw
  }
}

export default function AuditPage() {
  const { data, loading, error, reload } = useApiData(() => api.auditLogs(200), [])
  const [search, setSearch] = useState('')
  const [inspect, setInspect] = useState<AuditView | null>(null)

  const filtered = useMemo(() => {
    if (!data) return []
    const term = search.trim().toLowerCase()
    if (!term) return data
    return data.filter(
      (entry) =>
        entry.action.toLowerCase().includes(term) ||
        entry.entity_type.toLowerCase().includes(term) ||
        entry.details.toLowerCase().includes(term),
    )
  }, [data, search])

  return (
    <div>
      <PageHeader
        title="Audit trail"
        description="Append-only records of every action performed under your administrator account."
      />

      <Card>
        <div className="flex flex-wrap items-center justify-between gap-3 border-b border-slate-100 px-5 py-3">
          <div className="relative w-full max-w-xs">
            <Search className="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-slate-400" />
            <Input
              value={search}
              onChange={(event) => setSearch(event.target.value)}
              placeholder="Filter by action or entity"
              className="pl-9"
            />
          </div>
          <p className="text-xs text-slate-500">
            {data ? `${filtered.length} of ${data.length} events` : 'Loading…'}
          </p>
        </div>

        {error != null && (
          <div className="p-5">
            <Alert tone="error" title="Could not load audit logs">
              {errorMessage(error)}{' '}
              <button className="underline" onClick={reload}>
                Retry
              </button>
            </Alert>
          </div>
        )}

        {loading && !data ? (
          <div className="flex justify-center py-16">
            <Spinner className="h-7 w-7" />
          </div>
        ) : filtered.length === 0 ? (
          <EmptyState
            icon={<ScrollText className="h-5 w-5" />}
            title={data && data.length > 0 ? 'No events match your filter' : 'No audit events yet'}
            description={
              data && data.length > 0
                ? 'Try a different keyword.'
                : 'Actions such as creating halls or publishing examinations will appear here.'
            }
          />
        ) : (
          <div className="overflow-x-auto">
            <table className="min-w-full divide-y divide-slate-100 text-sm">
              <thead>
                <tr className="text-left text-xs uppercase tracking-wide text-slate-500">
                  <th className="px-5 py-3 font-medium">When</th>
                  <th className="px-5 py-3 font-medium">Action</th>
                  <th className="px-5 py-3 font-medium">Entity</th>
                  <th className="px-5 py-3 font-medium">Details</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-slate-100">
                {filtered.map((entry) => (
                  <tr
                    key={entry.id}
                    className="cursor-pointer hover:bg-slate-50/60"
                    onClick={() => setInspect(entry)}
                  >
                    <td className="whitespace-nowrap px-5 py-3 text-xs text-slate-500">
                      {formatDateTime(entry.created_at)}
                    </td>
                    <td className="px-5 py-3">
                      <Badge tone={actionTone(entry.action)}>{humanizeAction(entry.action)}</Badge>
                    </td>
                    <td className="px-5 py-3 text-slate-700">
                      <span className="capitalize">{entry.entity_type}</span>
                      <span className="ml-1 text-xs text-slate-400">#{entry.entity_id}</span>
                    </td>
                    <td className="max-w-md px-5 py-3">
                      <p className="truncate font-mono text-xs text-slate-500">{entry.details}</p>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </Card>

      <Modal
        open={Boolean(inspect)}
        onClose={() => setInspect(null)}
        title={inspect ? humanizeAction(inspect.action) : 'Audit event'}
        description={
          inspect
            ? `${inspect.entity_type} #${inspect.entity_id} · ${formatDateTime(inspect.created_at)}`
            : undefined
        }
        size="md"
        footer={
          <button
            className="rounded-lg bg-slate-100 px-4 py-2 text-sm font-medium text-slate-700 hover:bg-slate-200"
            onClick={() => setInspect(null)}
          >
            Close
          </button>
        }
      >
        {inspect && (
          <div className="space-y-4">
            <div className="flex items-center gap-3">
              <div className="flex h-9 w-9 items-center justify-center rounded-full bg-slate-100 text-slate-500">
                <Activity className="h-4 w-4" />
              </div>
              <div>
                <p className="text-sm font-medium text-slate-900">
                  {inspect.actor_name}
                </p>
                <p className="text-xs text-slate-500">{inspect.actor_email}</p>
              </div>
            </div>
            <div>
              <p className="mb-1 text-xs font-semibold uppercase tracking-wide text-slate-500">
                Payload
              </p>
              <pre className="max-h-80 overflow-auto rounded-lg bg-slate-900 p-4 text-xs leading-relaxed text-slate-100">
                {prettyDetails(inspect.details)}
              </pre>
            </div>
          </div>
        )}
      </Modal>
    </div>
  )
}
