import { Link } from 'react-router-dom'
import { BarChart3, CalendarDays, ClipboardCheck, Clock, MapPin, UserCheck } from 'lucide-react'
import { api } from '../../api/client'
import { errorMessage, useApiData } from '../../lib/useApiData'
import {
  Alert,
  Badge,
  Button,
  Card,
  EmptyState,
  ExamStatusBadge,
  PageHeader,
  Spinner,
} from '../../components/ui'
import { formatDate, formatTime } from '../../lib/format'

export default function AssignmentsPage() {
  const { data, loading, error, reload } = useApiData(() => api.myAssignments(), [])

  return (
    <div>
      <PageHeader
        title="My invigilation duties"
        description="Published examinations and halls assigned to you by the CoE office."
        actions={
          <Badge tone="brand">
            <UserCheck className="mr-1 h-3 w-3" /> Invigilator
          </Badge>
        }
      />

      {error != null && (
        <div className="mb-4">
          <Alert tone="error" title="Could not load assignments">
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
      ) : data && data.length === 0 ? (
        <Card>
          <EmptyState
            icon={<ClipboardCheck className="h-5 w-5" />}
            title="No duties assigned yet"
            description="When the CoE office assigns you to a published examination, it will appear here with a link to the hall seating chart."
          />
        </Card>
      ) : data ? (
        <div className="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
          {data.map((assignment) => (
            <Card key={assignment.id} className="flex h-full flex-col">
              <div className="flex-1 px-5 py-4">
                <div className="flex items-start justify-between gap-2">
                  <div>
                    <p className="text-sm font-semibold text-slate-900">
                      {assignment.course_code}
                    </p>
                    <p className="text-xs text-slate-500">{assignment.course_name}</p>
                  </div>
                  <ExamStatusBadge status={assignment.exam_status} />
                </div>

                <dl className="mt-4 space-y-2 text-sm">
                  <div className="flex items-center gap-2 text-slate-600">
                    <CalendarDays className="h-4 w-4 text-slate-400" />
                    {formatDate(assignment.exam_date)}
                  </div>
                  <div className="flex items-center gap-2 text-slate-600">
                    <Clock className="h-4 w-4 text-slate-400" />
                    {formatTime(assignment.start_time)} – {formatTime(assignment.end_time)}
                  </div>
                  <div className="flex items-center gap-2 text-slate-600">
                    <MapPin className="h-4 w-4 text-slate-400" />
                    {assignment.hall_name} · {assignment.block}
                  </div>
                </dl>
              </div>
              <div className="border-t border-slate-100 px-5 py-3">
                <Link to={`/invigilator/exams/${assignment.examination_id}/chart`}>
                  <Button
                    variant="secondary"
                    size="sm"
                    className="w-full"
                    icon={<BarChart3 className="h-4 w-4" />}
                  >
                    View hall chart
                  </Button>
                </Link>
              </div>
            </Card>
          ))}
        </div>
      ) : null}
    </div>
  )
}
