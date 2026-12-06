import { Armchair, CalendarDays, Clock, MapPin, ShieldCheck } from 'lucide-react'
import { api, ApiError } from '../../api/client'
import { useAuth } from '../../auth/AuthContext'
import { errorMessage, useApiData } from '../../lib/useApiData'
import {
  Alert,
  Badge,
  Card,
  EmptyState,
  PageHeader,
  Spinner,
} from '../../components/ui'
import { formatDate, formatTime } from '../../lib/format'

export default function MySeatPage() {
  const { user } = useAuth()
  const { data, loading, error, reload } = useApiData(() => api.mySeat(), [])

  const notFound = error instanceof ApiError && error.status === 404

  return (
    <div>
      <PageHeader
        title="My seat"
        description={`Published seating assignments for ${user?.name ?? 'your account'}.`}
      />

      {loading && !data ? (
        <div className="flex justify-center py-20">
          <Spinner className="h-8 w-8" />
        </div>
      ) : notFound ? (
        <Card>
          <EmptyState
            icon={<Armchair className="h-5 w-5" />}
            title="No published seat yet"
            description="Your seat will appear here as soon as an examination seating plan including you is published by the CoE office."
          />
        </Card>
      ) : error != null ? (
        <Alert tone="error" title="Could not load your seat">
          {errorMessage(error)}{' '}
          <button className="underline" onClick={reload}>
            Retry
          </button>
        </Alert>
      ) : data ? (
        <div className="grid gap-6 lg:grid-cols-2">
          {data.map((seat) => (
            <Card key={`${seat.examination_id}-${seat.seat_label}`} className="overflow-hidden">
              <div className="bg-slate-900 px-6 py-5 text-white">
                <div className="flex items-start justify-between gap-3">
                  <div>
                    <p className="text-xs font-medium uppercase tracking-wide text-slate-400">
                      {seat.course_code} · {seat.course_name}
                    </p>
                    <p className="mt-2 flex items-center gap-2 text-sm text-slate-300">
                      <CalendarDays className="h-4 w-4" />
                      {formatDate(seat.exam_date)}
                    </p>
                    <p className="mt-1 flex items-center gap-2 text-sm text-slate-300">
                      <Clock className="h-4 w-4" />
                      {formatTime(seat.start_time)} – {formatTime(seat.end_time)}
                    </p>
                  </div>
                  <Badge tone="emerald">
                    <ShieldCheck className="mr-1 h-3 w-3" /> Published
                  </Badge>
                </div>
              </div>

              <div className="flex items-center gap-5 px-6 py-6">
                <div className="flex h-20 w-20 shrink-0 flex-col items-center justify-center rounded-2xl bg-brand-50 text-brand-700 ring-1 ring-inset ring-brand-100">
                  <Armchair className="h-5 w-5" />
                  <span className="mt-0.5 text-xs font-semibold">SEAT</span>
                </div>
                <div className="min-w-0 flex-1">
                  <p className="font-mono text-2xl font-semibold tracking-tight text-slate-900">
                    {seat.seat_label}
                  </p>
                  <p className="mt-1 flex items-center gap-1.5 text-sm text-slate-600">
                    <MapPin className="h-4 w-4 text-slate-400" />
                    {seat.hall_name} · {seat.block}
                  </p>
                  <p className="mt-1 text-xs text-slate-500">
                    Row {seat.row} · Desk {seat.desk}
                  </p>
                </div>
              </div>

              <div className="border-t border-slate-100 bg-slate-50 px-6 py-3 text-xs text-slate-500">
                Carry your college ID. Reach the hall at least 15 minutes before the start time.
              </div>
            </Card>
          ))}
        </div>
      ) : null}
    </div>
  )
}
