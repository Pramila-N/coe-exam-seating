import { useEffect, useState } from 'react'
import { Link, useNavigate, useSearchParams } from 'react-router-dom'
import {
  CalendarDays,
  ClipboardList,
  Clock,
  Eye,
  Plus,
  Search,
  Users,
} from 'lucide-react'
import { api } from '../../api/client'
import type { ExamInput } from '../../api/types'
import { errorMessage, useApiData } from '../../lib/useApiData'
import {
  Alert,
  Button,
  Card,
  EmptyState,
  ExamStatusBadge,
  Field,
  Input,
  Modal,
  PageHeader,
  Select,
  Spinner,
} from '../../components/ui'
import { formatDate, formatTime } from '../../lib/format'

const emptyForm: ExamInput = {
  course_code: '',
  course_name: '',
  exam_date: '',
  start_time: '09:00',
  end_time: '12:00',
}

function todayISO(): string {
  const now = new Date()
  const offset = now.getTimezoneOffset()
  return new Date(now.getTime() - offset * 60000).toISOString().slice(0, 10)
}

export default function ExamsPage() {
  const navigate = useNavigate()
  const [searchParams, setSearchParams] = useSearchParams()

  const [search, setSearch] = useState('')
  const [status, setStatus] = useState('')
  const [date, setDate] = useState('')

  const { data, loading, error, reload } = useApiData(
    () => api.exams({ search: search || undefined, status: status || undefined, date: date || undefined }),
    [search, status, date],
  )

  const [createOpen, setCreateOpen] = useState(false)
  const [form, setForm] = useState<ExamInput>(emptyForm)
  const [formError, setFormError] = useState<string | null>(null)
  const [saving, setSaving] = useState(false)

  useEffect(() => {
    if (searchParams.get('create') === '1') {
      setForm({ ...emptyForm, exam_date: todayISO() })
      setCreateOpen(true)
      const next = new URLSearchParams(searchParams)
      next.delete('create')
      setSearchParams(next, { replace: true })
    }
  }, [searchParams, setSearchParams])

  const openCreate = () => {
    setForm({ ...emptyForm, exam_date: todayISO() })
    setFormError(null)
    setCreateOpen(true)
  }

  const submit = async (event: React.FormEvent) => {
    event.preventDefault()
    setFormError(null)
    if (!form.course_code.trim() || !form.course_name.trim()) {
      setFormError('Course code and course name are required.')
      return
    }
    if (!form.exam_date) {
      setFormError('Examination date is required.')
      return
    }
    if (form.start_time >= form.end_time) {
      setFormError('End time must be after the start time.')
      return
    }
    setSaving(true)
    try {
      const exam = await api.createExam({
        course_code: form.course_code.trim().toUpperCase(),
        course_name: form.course_name.trim(),
        exam_date: form.exam_date,
        start_time: form.start_time,
        end_time: form.end_time,
      })
      setCreateOpen(false)
      navigate(`/admin/exams/${exam.id}`)
    } catch (err) {
      setFormError(errorMessage(err))
    } finally {
      setSaving(false)
    }
  }

  const hasFilters = Boolean(search || status || date)

  return (
    <div>
      <PageHeader
        title="Examinations"
        description="Schedule examinations, manage candidates, and move them through the seating workflow."
        actions={
          <Button icon={<Plus className="h-4 w-4" />} onClick={openCreate}>
            New examination
          </Button>
        }
      />

      <Card>
        <div className="grid gap-3 border-b border-slate-100 px-5 py-4 sm:grid-cols-2 lg:grid-cols-4">
          <div className="relative">
            <Search className="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-slate-400" />
            <Input
              value={search}
              onChange={(event) => setSearch(event.target.value)}
              placeholder="Search course code or name"
              className="pl-9"
            />
          </div>
          <Select value={status} onChange={(event) => setStatus(event.target.value)}>
            <option value="">All statuses</option>
            <option value="draft">Draft</option>
            <option value="allocated">Allocated</option>
            <option value="published">Published</option>
            <option value="cancelled">Cancelled</option>
          </Select>
          <Input
            type="date"
            value={date}
            onChange={(event) => setDate(event.target.value)}
            aria-label="Filter by date"
          />
          <div className="flex items-center justify-end gap-2">
            {hasFilters && (
              <Button
                variant="ghost"
                size="sm"
                onClick={() => {
                  setSearch('')
                  setStatus('')
                  setDate('')
                }}
              >
                Clear filters
              </Button>
            )}
          </div>
        </div>

        {error != null && (
          <div className="p-5">
            <Alert tone="error" title="Could not load examinations">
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
        ) : data && data.length === 0 ? (
          <EmptyState
            icon={<ClipboardList className="h-5 w-5" />}
            title={hasFilters ? 'No examinations match these filters' : 'No examinations yet'}
            description={
              hasFilters
                ? 'Try clearing the search, status or date filter.'
                : 'Schedule an examination to start adding candidates and allocating seats.'
            }
            action={
              !hasFilters ? (
                <Button size="sm" onClick={openCreate}>
                  Schedule an examination
                </Button>
              ) : undefined
            }
          />
        ) : (
          <div className="overflow-x-auto">
            <table className="min-w-full divide-y divide-slate-100 text-sm">
              <thead>
                <tr className="text-left text-xs uppercase tracking-wide text-slate-500">
                  <th className="px-5 py-3 font-medium">Examination</th>
                  <th className="px-5 py-3 font-medium">Schedule</th>
                  <th className="px-5 py-3 font-medium">Status</th>
                  <th className="px-5 py-3 font-medium">Candidates</th>
                  <th className="px-5 py-3 font-medium">Seats</th>
                  <th className="px-5 py-3 text-right font-medium">Actions</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-slate-100">
                {data?.map((exam) => (
                  <tr key={exam.id} className="hover:bg-slate-50/60">
                    <td className="px-5 py-4">
                      <Link
                        to={`/admin/exams/${exam.id}`}
                        className="font-medium text-slate-900 hover:text-brand-600"
                      >
                        {exam.course_code}
                      </Link>
                      <p className="text-xs text-slate-500">{exam.course_name}</p>
                    </td>
                    <td className="px-5 py-4">
                      <p className="flex items-center gap-1.5 text-slate-700">
                        <CalendarDays className="h-4 w-4 text-slate-400" />
                        {formatDate(exam.exam_date)}
                      </p>
                      <p className="mt-0.5 flex items-center gap-1.5 text-xs text-slate-500">
                        <Clock className="h-3.5 w-3.5" />
                        {formatTime(exam.start_time)} – {formatTime(exam.end_time)}
                      </p>
                    </td>
                    <td className="px-5 py-4">
                      <ExamStatusBadge status={exam.exam_status} />
                    </td>
                    <td className="px-5 py-4">
                      <span className="inline-flex items-center gap-1.5 text-slate-700">
                        <Users className="h-4 w-4 text-slate-400" />
                        {exam.candidate_count}
                      </span>
                    </td>
                    <td className="px-5 py-4 text-slate-700">{exam.allocation_count}</td>
                    <td className="px-5 py-4 text-right">
                      <Link to={`/admin/exams/${exam.id}`}>
                        <Button variant="secondary" size="sm" icon={<Eye className="h-4 w-4" />}>
                          Open
                        </Button>
                      </Link>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </Card>

      <Modal
        open={createOpen}
        onClose={() => setCreateOpen(false)}
        title="Schedule examination"
        description="New examinations start in draft. Candidate clashes are checked on the same date."
        footer={
          <>
            <Button variant="secondary" onClick={() => setCreateOpen(false)}>
              Cancel
            </Button>
            <Button form="exam-form" type="submit" loading={saving}>
              Create examination
            </Button>
          </>
        }
      >
        <form id="exam-form" onSubmit={submit} className="space-y-4">
          {formError && <Alert tone="error">{formError}</Alert>}
          <div className="grid grid-cols-2 gap-4">
            <Field label="Course code">
              <Input
                value={form.course_code}
                onChange={(event) => setForm({ ...form, course_code: event.target.value })}
                placeholder="CS301"
                required
              />
            </Field>
            <Field label="Course name">
              <Input
                value={form.course_name}
                onChange={(event) => setForm({ ...form, course_name: event.target.value })}
                placeholder="Data Structures"
                required
              />
            </Field>
          </div>
          <Field label="Examination date">
            <Input
              type="date"
              value={form.exam_date}
              min={todayISO()}
              onChange={(event) => setForm({ ...form, exam_date: event.target.value })}
              required
            />
          </Field>
          <div className="grid grid-cols-2 gap-4">
            <Field label="Start time">
              <Input
                type="time"
                value={form.start_time}
                onChange={(event) => setForm({ ...form, start_time: event.target.value })}
                required
              />
            </Field>
            <Field label="End time">
              <Input
                type="time"
                value={form.end_time}
                onChange={(event) => setForm({ ...form, end_time: event.target.value })}
                required
              />
            </Field>
          </div>
        </form>
      </Modal>
    </div>
  )
}
