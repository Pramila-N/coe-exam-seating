import { Link } from 'react-router-dom'
import {
  Activity,
  Armchair,
  ArrowRight,
  Building2,
  ClipboardList,
  LayoutDashboard,
  Plus,
  Users,
} from 'lucide-react'
import { api } from '../../api/client'
import { useApiData, errorMessage } from '../../lib/useApiData'
import {
  Alert,
  Badge,
  Button,
  Card,
  CardHeader,
  EmptyState,
  ExamStatusBadge,
  PageHeader,
  ProgressBar,
  Spinner,
  StatCard,
} from '../../components/ui'
import { humanizeAction, relativeTime } from '../../lib/format'
import { useAuth } from '../../auth/AuthContext'

export default function DashboardPage() {
  const { user } = useAuth()
  const { data, loading, error, reload } = useApiData(() => api.dashboard(), [])

  return (
    <div>
      <PageHeader
        title={`Good day, ${user?.name?.split(' ').slice(-1)[0] ?? 'Administrator'}`}
        description="A live snapshot of halls, examinations and seat allocations you own."
        actions={
          <>
            <Link to="/admin/exams">
              <Button variant="secondary" icon={<ClipboardList className="h-4 w-4" />}>
                Examinations
              </Button>
            </Link>
            <Link to="/admin/exams?create=1">
              <Button icon={<Plus className="h-4 w-4" />}>New examination</Button>
            </Link>
          </>
        }
      />

      {error != null && (
        <div className="mb-4">
          <Alert tone="error" title="Could not load the dashboard">
            {errorMessage(error)}{' '}
            <button className="underline" onClick={reload}>
              Retry
            </button>
          </Alert>
        </div>
      )}

      {loading && !data ? (
        <div className="flex justify-center py-20">
          <Spinner className="h-8 w-8" />
        </div>
      ) : data ? (
        <div className="space-y-6">
          <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
            <StatCard
              label="Examinations"
              value={data.stats.total_exams}
              hint={`${data.stats.draft_exams} draft · ${data.stats.allocated_exams} allocated · ${data.stats.published_exams} published`}
              icon={<ClipboardList className="h-5 w-5" />}
              tone="brand"
            />
            <StatCard
              label="Exam halls"
              value={data.stats.total_halls}
              hint={`${data.stats.total_capacity.toLocaleString()} total seats`}
              icon={<Building2 className="h-5 w-5" />}
              tone="slate"
            />
            <StatCard
              label="Candidates"
              value={data.stats.total_candidates.toLocaleString()}
              hint="Across all active examinations"
              icon={<Users className="h-5 w-5" />}
              tone="amber"
            />
            <StatCard
              label="Seats allocated"
              value={data.stats.total_allocations.toLocaleString()}
              hint={`${data.stats.published_exams} published examination(s)`}
              icon={<Armchair className="h-5 w-5" />}
              tone="emerald"
            />
          </div>

          <div className="grid gap-6 lg:grid-cols-3">
            <Card className="lg:col-span-2">
              <CardHeader
                title="Hall utilisation"
                description="Occupancy from the most recent allocated or published examination per hall."
                action={
                  <Link to="/admin/halls">
                    <Button variant="ghost" size="sm" icon={<ArrowRight className="h-4 w-4" />}>
                      Manage halls
                    </Button>
                  </Link>
                }
              />
              {data.halls.length === 0 ? (
                <EmptyState
                  icon={<Building2 className="h-5 w-5" />}
                  title="No halls yet"
                  description="Add your first examination hall to start planning seating."
                  action={
                    <Link to="/admin/halls">
                      <Button size="sm">Add a hall</Button>
                    </Link>
                  }
                />
              ) : (
                <ul className="divide-y divide-slate-100">
                  {data.halls.map((hall) => (
                    <li key={hall.hall_id} className="px-5 py-4">
                      <div className="flex items-center justify-between gap-4">
                        <div className="min-w-0">
                          <div className="flex flex-wrap items-center gap-2">
                            <p className="truncate text-sm font-medium text-slate-900">
                              {hall.hall_name}
                            </p>
                            <Badge tone="slate">{hall.block}</Badge>
                            {hall.exam_course_code && (
                              <Badge tone="brand">{hall.exam_course_code}</Badge>
                            )}
                          </div>
                          <p className="mt-0.5 text-xs text-slate-500">
                            {hall.occupied} of {hall.capacity} seats occupied · {hall.vacant} vacant
                          </p>
                        </div>
                        <span className="text-sm font-semibold text-slate-700">
                          {hall.utilization_percent}%
                        </span>
                      </div>
                      <div className="mt-2">
                        <ProgressBar value={hall.utilization_percent} />
                      </div>
                    </li>
                  ))}
                </ul>
              )}
            </Card>

            <div className="space-y-6">
              <Card>
                <CardHeader title="Examination pipeline" />
                <div className="space-y-3 px-5 py-4 text-sm">
                  {(
                    [
                      ['draft', data.stats.draft_exams, 'draft' as const],
                      ['allocated', data.stats.allocated_exams, 'allocated' as const],
                      ['published', data.stats.published_exams, 'published' as const],
                      ['cancelled', data.stats.cancelled_exams, 'cancelled' as const],
                    ] as const
                  ).map(([label, count, status]) => (
                    <div key={label} className="flex items-center justify-between">
                      <ExamStatusBadge status={status} />
                      <span className="font-semibold text-slate-800">{count}</span>
                    </div>
                  ))}
                </div>
                <div className="border-t border-slate-100 px-5 py-3">
                  <Link
                    to="/admin/exams"
                    className="inline-flex items-center gap-1 text-sm font-medium text-brand-600 hover:text-brand-700"
                  >
                    Open examinations <ArrowRight className="h-4 w-4" />
                  </Link>
                </div>
              </Card>

              <Card>
                <CardHeader title="Quick actions" />
                <div className="space-y-2 px-4 py-3">
                  <Link
                    to="/admin/halls"
                    className="flex items-center gap-3 rounded-lg px-2 py-2 text-sm text-slate-700 hover:bg-slate-50"
                  >
                    <Building2 className="h-4 w-4 text-slate-400" /> Add or edit a hall
                  </Link>
                  <Link
                    to="/admin/exams?create=1"
                    className="flex items-center gap-3 rounded-lg px-2 py-2 text-sm text-slate-700 hover:bg-slate-50"
                  >
                    <Plus className="h-4 w-4 text-slate-400" /> Schedule an examination
                  </Link>
                  <Link
                    to="/admin/audit"
                    className="flex items-center gap-3 rounded-lg px-2 py-2 text-sm text-slate-700 hover:bg-slate-50"
                  >
                    <Activity className="h-4 w-4 text-slate-400" /> Review the audit trail
                  </Link>
                </div>
              </Card>
            </div>
          </div>

          <Card>
            <CardHeader
              title="Recent activity"
              description="Immutable events recorded for actions you performed."
              action={
                <Link to="/admin/audit">
                  <Button variant="ghost" size="sm">
                    View all
                  </Button>
                </Link>
              }
            />
            {data.recent_audit.length === 0 ? (
              <EmptyState
                icon={<LayoutDashboard className="h-5 w-5" />}
                title="No activity recorded yet"
                description="Actions such as creating halls or publishing examinations appear here."
              />
            ) : (
              <ul className="divide-y divide-slate-100">
                {data.recent_audit.map((entry) => (
                  <li key={entry.id} className="flex items-start gap-3 px-5 py-3">
                    <div className="mt-1 flex h-8 w-8 shrink-0 items-center justify-center rounded-full bg-slate-100 text-slate-500">
                      <Activity className="h-4 w-4" />
                    </div>
                    <div className="min-w-0 flex-1">
                      <p className="text-sm font-medium text-slate-800">
                        {humanizeAction(entry.action)}
                      </p>
                      <p className="text-xs text-slate-500">
                        {entry.entity_type} #{entry.entity_id} · {relativeTime(entry.created_at)}
                      </p>
                    </div>
                  </li>
                ))}
              </ul>
            )}
          </Card>
        </div>
      ) : null}
    </div>
  )
}
