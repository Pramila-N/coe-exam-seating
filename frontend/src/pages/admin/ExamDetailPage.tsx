import { useEffect, useMemo, useState } from 'react'
import { Link, useNavigate, useParams } from 'react-router-dom'
import {
  ArrowLeft,
  Armchair,
  BarChart3,
  CalendarDays,
  CheckCircle2,
  Clock,
  Edit3,
  Eraser,
  Lock,
  Plus,
  Rocket,
  Search,
  Send,
  Trash2,
  UserPlus,
  Users,
  XCircle,
} from 'lucide-react'
import { api } from '../../api/client'
import type { CandidateInput, ExamInput, ExamView, Hall } from '../../api/types'
import { errorDetails, errorMessage, useApiData } from '../../lib/useApiData'
import {
  Alert,
  Badge,
  Button,
  Card,
  CardHeader,
  EmptyState,
  ExamStatusBadge,
  Field,
  Input,
  Modal,
  PageHeader,
  ProgressBar,
  Select,
  Spinner,
  StatCard,
  cx,
} from '../../components/ui'
import { formatDate, formatDateTime, formatTime } from '../../lib/format'

type Tab = 'overview' | 'candidates' | 'invigilators'

interface ConfirmState {
  title: string
  description: string
  confirmLabel: string
  tone: 'primary' | 'danger' | 'success'
  run: () => Promise<void>
}

interface Notice {
  tone: 'success' | 'error' | 'warning'
  title: string
  message?: string
  details?: string[]
}

export default function ExamDetailPage() {
  const { id } = useParams()
  const examID = Number(id)
  if (!Number.isInteger(examID) || examID <= 0) {
    return (
      <Alert tone="error" title="Invalid examination">
        The examination identifier in the URL is not valid.
      </Alert>
    )
  }
  return <ExamDetailInner examID={examID} />
}

function ExamDetailInner({ examID }: { examID: number }) {
  const navigate = useNavigate()
  const [tab, setTab] = useState<Tab>('overview')

  const examQ = useApiData(() => api.exam(examID), [examID])
  const chartQ = useApiData(() => api.chart(examID), [examID])
  const candidatesQ = useApiData(() => api.candidates(examID), [examID])
  const assignmentsQ = useApiData(() => api.invigilatorAssignments(examID), [examID])
  const hallsQ = useApiData(() => api.halls(), [])
  const invigilatorsQ = useApiData(() => api.invigilators(), [])
  const studentsQ = useApiData(() => api.students(), [])

  const exam = examQ.data
  const chart = chartQ.data
  const candidates = candidatesQ.data ?? []
  const assignments = assignmentsQ.data ?? []
  const halls = hallsQ.data ?? []
  const invigilators = invigilatorsQ.data ?? []
  const students = studentsQ.data ?? []

  const [notice, setNotice] = useState<Notice | null>(null)
  const [confirm, setConfirm] = useState<ConfirmState | null>(null)
  const [confirmBusy, setConfirmBusy] = useState(false)
  const [confirmError, setConfirmError] = useState<string | null>(null)

  const refreshAll = () => {
    examQ.reload()
    chartQ.reload()
    candidatesQ.reload()
    assignmentsQ.reload()
  }

  const runAction = async (state: ConfirmState) => {
    setConfirmError(null)
    setConfirmBusy(true)
    setNotice(null)
    try {
      await state.run()
      setConfirm(null)
      refreshAll()
    } catch (err) {
      setConfirmError(errorMessage(err))
      setNotice({
        tone: 'error',
        title: 'Action could not be completed',
        message: errorMessage(err),
        details: errorDetails(err),
      })
    } finally {
      setConfirmBusy(false)
    }
  }

  if (examQ.loading && !exam) {
    return (
      <div className="flex justify-center py-20">
        <Spinner className="h-8 w-8" />
      </div>
    )
  }

  if (examQ.error != null || !exam) {
    return (
      <div>
        <Link
          to="/admin/exams"
          className="mb-4 inline-flex items-center gap-1 text-sm font-medium text-slate-600 hover:text-slate-900"
        >
          <ArrowLeft className="h-4 w-4" /> Back to examinations
        </Link>
        <Alert tone="error" title="Examination could not be loaded">
          {errorMessage(examQ.error, 'The examination may not exist or may belong to another administrator.')}
        </Alert>
      </div>
    )
  }

  const isDraft = exam.exam_status === 'draft'
  const isAllocated = exam.exam_status === 'allocated'
  const isCancelled = exam.exam_status === 'cancelled'
  const canEdit = isDraft
  const canAllocate = isDraft && exam.candidate_count > 0
  const canPublish = isAllocated
  const canClear = isAllocated
  const canCancel = isDraft || isAllocated
  const canDelete = isDraft || isCancelled
  const totalCapacity = chart?.halls.reduce((sum, hall) => sum + hall.capacity, 0) ?? 0
  const occupancy = chart ? chart.total_occupied : exam.allocation_count

  return (
    <div>
      <Link
        to="/admin/exams"
        className="mb-4 inline-flex items-center gap-1 text-sm font-medium text-slate-600 hover:text-slate-900"
      >
        <ArrowLeft className="h-4 w-4" /> Back to examinations
      </Link>

      <PageHeader
        title={`${exam.course_code} · ${exam.course_name}`}
        description={`${formatDate(exam.exam_date)} · ${formatTime(exam.start_time)} – ${formatTime(exam.end_time)}`}
        actions={
          <>
            <ExamStatusBadge status={exam.exam_status} />
            {exam.allocation_count > 0 && (
              <Link to={`/admin/exams/${exam.id}/chart`}>
                <Button variant="secondary" icon={<BarChart3 className="h-4 w-4" />}>
                  View chart
                </Button>
              </Link>
            )}
            {canEdit && <EditExamButton exam={exam} onSaved={refreshAll} />}
            {canAllocate && (
              <Button
                icon={<Rocket className="h-4 w-4" />}
                onClick={() =>
                  setConfirm({
                    title: 'Generate seat allocations',
                    description:
                      'Candidates will be assigned deterministically across all of your halls in row-major order. The examination moves to the allocated state.',
                    confirmLabel: 'Generate allocations',
                    tone: 'primary',
                    run: async () => {
                      const summary = await api.allocate(exam.id)
                      setNotice({
                        tone: 'success',
                        title: 'Seats allocated successfully',
                        message: `${summary.allocated_count} candidates placed in ${summary.halls_used} hall(s) · ${summary.utilization_percent}% utilisation.`,
                      })
                    },
                  })
                }
              >
                Allocate seats
              </Button>
            )}
            {canClear && (
              <Button
                variant="secondary"
                icon={<Eraser className="h-4 w-4" />}
                onClick={() =>
                  setConfirm({
                    title: 'Clear all allocations',
                    description:
                      'Every active seat allocation for this examination will be soft-deleted and the examination returns to draft. You can then edit candidates or regenerate.',
                    confirmLabel: 'Clear allocations',
                    tone: 'danger',
                    run: async () => {
                      await api.clearAllocations(exam.id)
                      setNotice({
                        tone: 'success',
                        title: 'Allocations cleared',
                        message: 'The examination is back in draft.',
                      })
                    },
                  })
                }
              >
                Clear
              </Button>
            )}
            {canPublish && (
              <Button
                variant="success"
                icon={<Send className="h-4 w-4" />}
                onClick={() =>
                  setConfirm({
                    title: 'Publish seating plan',
                    description:
                      'Publishing re-validates every candidate, seat and hall. Once published, the examination becomes read-only and visible to students and invigilators.',
                    confirmLabel: 'Publish examination',
                    tone: 'success',
                    run: async () => {
                      const result = await api.publish(exam.id)
                      setNotice({
                        tone: 'success',
                        title: 'Seating published',
                        message: `${result.allocation_count} seats are now live for students and invigilators.`,
                      })
                    },
                  })
                }
              >
                Publish
              </Button>
            )}
            {canCancel && (
              <Button
                variant="secondary"
                className="text-rose-600 ring-rose-200 hover:bg-rose-50"
                icon={<XCircle className="h-4 w-4" />}
                onClick={() =>
                  setConfirm({
                    title: 'Cancel examination',
                    description:
                      'Cancelling removes any active allocations and closes the workflow permanently. Published examinations cannot be cancelled.',
                    confirmLabel: 'Cancel examination',
                    tone: 'danger',
                    run: async () => {
                      await api.cancelExam(exam.id)
                      setNotice({
                        tone: 'warning',
                        title: 'Examination cancelled',
                        message: 'This examination is now closed.',
                      })
                    },
                  })
                }
              >
                Cancel exam
              </Button>
            )}
            {canDelete && (
              <Button
                variant="ghost"
                className="text-rose-600 hover:bg-rose-50"
                icon={<Trash2 className="h-4 w-4" />}
                onClick={() =>
                  setConfirm({
                    title: 'Delete examination',
                    description:
                      'The examination and its candidates are soft-deleted. Historical rows remain in the database for audit purposes.',
                    confirmLabel: 'Delete examination',
                    tone: 'danger',
                    run: async () => {
                      await api.deleteExam(exam.id)
                      navigate('/admin/exams')
                    },
                  })
                }
              >
                Delete
              </Button>
            )}
          </>
        }
      />

      {notice && (
        <div className="mb-5">
          <Alert tone={notice.tone} title={notice.title}>
            {notice.message && <p>{notice.message}</p>}
            {notice.details && notice.details.length > 0 && (
              <ul className="mt-2 list-disc space-y-0.5 pl-4">
                {notice.details.map((detail) => (
                  <li key={detail}>{detail}</li>
                ))}
              </ul>
            )}
          </Alert>
        </div>
      )}

      <StatusStepper status={exam.exam_status} />

      <div className="mt-6 border-b border-slate-200">
        <nav className="-mb-px flex gap-6">
          {(
            [
              ['overview', 'Overview'],
              ['candidates', `Candidates (${candidates.length})`],
              ['invigilators', `Invigilators (${assignments.length})`],
            ] as const
          ).map(([key, label]) => (
            <button
              key={key}
              onClick={() => setTab(key)}
              className={cx(
                'border-b-2 px-1 pb-3 text-sm font-medium transition-colors',
                tab === key
                  ? 'border-brand-600 text-brand-700'
                  : 'border-transparent text-slate-500 hover:border-slate-300 hover:text-slate-700',
              )}
            >
              {label}
            </button>
          ))}
        </nav>
      </div>

      <div className="mt-6">
        {tab === 'overview' && (
          <div className="space-y-6">
            <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
              <StatCard
                label="Candidates"
                value={exam.candidate_count}
                icon={<Users className="h-5 w-5" />}
                tone="brand"
              />
              <StatCard
                label="Seats allocated"
                value={exam.allocation_count}
                icon={<Armchair className="h-5 w-5" />}
                tone="emerald"
              />
              <StatCard
                label="Halls used"
                value={chart?.halls.length ?? 0}
                hint={`${totalCapacity} total seats available`}
                icon={<BarChart3 className="h-5 w-5" />}
                tone="slate"
              />
              <StatCard
                label="Occupancy"
                value={totalCapacity > 0 ? `${Math.round((occupancy / totalCapacity) * 100)}%` : '—'}
                hint={`${occupancy} of ${totalCapacity} seats`}
                icon={<CheckCircle2 className="h-5 w-5" />}
                tone="amber"
              />
            </div>

            <Card>
              <CardHeader
                title="Seating progress"
                description="Allocations are generated only for candidates in this examination."
              />
              <div className="space-y-4 px-5 py-5">
                <div>
                  <div className="mb-1 flex items-center justify-between text-sm">
                    <span className="text-slate-600">Candidates with seats</span>
                    <span className="font-medium text-slate-900">
                      {exam.allocation_count} / {exam.candidate_count}
                    </span>
                  </div>
                  <ProgressBar
                    value={
                      exam.candidate_count > 0
                        ? (exam.allocation_count / exam.candidate_count) * 100
                        : 0
                    }
                  />
                </div>

                {chart && chart.halls.length > 0 ? (
                  <ul className="divide-y divide-slate-100">
                    {chart.halls.map((hall) => (
                      <li key={hall.hall_id} className="py-3">
                        <div className="mb-1 flex items-center justify-between text-sm">
                          <span className="font-medium text-slate-800">
                            {hall.hall_name}
                            <span className="ml-2 text-xs font-normal text-slate-500">
                              {hall.block}
                            </span>
                          </span>
                          <span className="text-slate-600">
                            {hall.occupied}/{hall.capacity} · {hall.utilization_percent}%
                          </span>
                        </div>
                        <ProgressBar value={hall.utilization_percent} />
                      </li>
                    ))}
                  </ul>
                ) : (
                  <Alert tone={isDraft ? 'info' : 'warning'} title="No seating generated yet">
                    {isDraft
                      ? 'Add candidates, then click “Allocate seats” to generate a conflict-free plan.'
                      : 'This examination has no active seat allocations.'}
                  </Alert>
                )}
              </div>
            </Card>

            <Card>
              <CardHeader title="Examination record" />
              <dl className="grid gap-x-8 gap-y-3 px-5 py-5 text-sm sm:grid-cols-2">
                <div>
                  <dt className="text-slate-500">Course code</dt>
                  <dd className="font-medium text-slate-900">{exam.course_code}</dd>
                </div>
                <div>
                  <dt className="text-slate-500">Course name</dt>
                  <dd className="font-medium text-slate-900">{exam.course_name}</dd>
                </div>
                <div>
                  <dt className="text-slate-500">Date</dt>
                  <dd className="flex items-center gap-1.5 font-medium text-slate-900">
                    <CalendarDays className="h-4 w-4 text-slate-400" />
                    {formatDate(exam.exam_date)}
                  </dd>
                </div>
                <div>
                  <dt className="text-slate-500">Time</dt>
                  <dd className="flex items-center gap-1.5 font-medium text-slate-900">
                    <Clock className="h-4 w-4 text-slate-400" />
                    {formatTime(exam.start_time)} – {formatTime(exam.end_time)}
                  </dd>
                </div>
                <div>
                  <dt className="text-slate-500">Created</dt>
                  <dd className="font-medium text-slate-900">{formatDateTime(exam.created_at)}</dd>
                </div>
                <div>
                  <dt className="text-slate-500">Last updated</dt>
                  <dd className="font-medium text-slate-900">{formatDateTime(exam.updated_at)}</dd>
                </div>
              </dl>
            </Card>
          </div>
        )}

        {tab === 'candidates' && (
          <CandidatesTab
            exam={exam}
            candidates={candidates}
            students={students}
            loading={candidatesQ.loading}
            onChanged={refreshAll}
            onNotice={setNotice}
          />
        )}

        {tab === 'invigilators' && (
          <InvigilatorsTab
            exam={exam}
            assignments={assignments}
            invigilators={invigilators}
            halls={halls}
            chartHalls={
              chart?.halls.map((hall) => ({
                id: hall.hall_id,
                name: hall.hall_name,
                block: hall.block,
              })) ?? []
            }
            loading={assignmentsQ.loading}
            onChanged={refreshAll}
            onNotice={setNotice}
          />
        )}
      </div>

      <Modal
        open={Boolean(confirm)}
        onClose={() => {
          setConfirm(null)
          setConfirmError(null)
        }}
        title={confirm?.title ?? ''}
        description={confirm?.description}
        size="md"
        footer={
          <>
            <Button
              variant="secondary"
              onClick={() => {
                setConfirm(null)
                setConfirmError(null)
              }}
            >
              Cancel
            </Button>
            <Button
              variant={confirm?.tone ?? 'primary'}
              loading={confirmBusy}
              onClick={() => confirm && runAction(confirm)}
            >
              {confirm?.confirmLabel ?? 'Confirm'}
            </Button>
          </>
        }
      >
        {confirmError && <Alert tone="error">{confirmError}</Alert>}
        {!confirmError && (
          <p className="text-sm text-slate-600">
            Please confirm this action. It is recorded in the audit trail with your account.
          </p>
        )}
      </Modal>
    </div>
  )
}

function StatusStepper({ status }: { status: ExamView['exam_status'] }) {
  const steps = [
    { key: 'draft', label: 'Draft' },
    { key: 'allocated', label: 'Allocated' },
    { key: 'published', label: 'Published' },
  ] as const
  const order = steps.findIndex((step) => step.key === status)
  const canceled = status === 'cancelled'

  return (
    <div className="flex flex-wrap items-center gap-2">
      {steps.map((step, index) => {
        const reached = !canceled && order >= index
        return (
          <div key={step.key} className="flex items-center gap-2">
            <span
              className={cx(
                'flex h-6 w-6 items-center justify-center rounded-full text-xs font-semibold',
                reached ? 'bg-brand-600 text-white' : 'bg-slate-100 text-slate-500',
              )}
            >
              {index + 1}
            </span>
            <span
              className={cx('text-sm', reached ? 'font-medium text-slate-900' : 'text-slate-500')}
            >
              {step.label}
            </span>
            {index < steps.length - 1 && (
              <span className="mx-1 hidden h-px w-8 bg-slate-200 sm:block" />
            )}
          </div>
        )
      })}
      {canceled && (
        <Badge tone="rose">
          <XCircle className="mr-1 h-3 w-3" /> Cancelled
        </Badge>
      )}
    </div>
  )
}

/* --------------------------------------------------------------- Candidates */

function CandidatesTab({
  exam,
  candidates,
  students,
  loading,
  onChanged,
  onNotice,
}: {
  exam: ExamView
  candidates: import('../../api/types').CandidateView[]
  students: import('../../api/types').User[]
  loading: boolean
  onChanged: () => void
  onNotice: (notice: Notice) => void
}) {
  const [search, setSearch] = useState('')
  const [addOpen, setAddOpen] = useState(false)

  const filtered = useMemo(() => {
    const term = search.trim().toLowerCase()
    if (!term) return candidates
    return candidates.filter(
      (candidate) =>
        candidate.student_name.toLowerCase().includes(term) ||
        candidate.register_no.toLowerCase().includes(term) ||
        candidate.dept.toLowerCase().includes(term),
    )
  }, [candidates, search])

  return (
    <Card>
      <CardHeader
        title="Examination candidates"
        description="Students who will be seated for this examination."
        action={
          exam.exam_status === 'draft' ? (
            <Button size="sm" icon={<UserPlus className="h-4 w-4" />} onClick={() => setAddOpen(true)}>
              Add candidates
            </Button>
          ) : (
            <Badge tone="slate">
              <Lock className="mr-1 h-3 w-3" /> Locked after allocation
            </Badge>
          )
        }
      />
      <div className="border-b border-slate-100 px-5 py-3">
        <div className="relative max-w-xs">
          <Search className="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-slate-400" />
          <Input
            value={search}
            onChange={(event) => setSearch(event.target.value)}
            placeholder="Search name, register no or department"
            className="pl-9"
          />
        </div>
      </div>
      {loading && candidates.length === 0 ? (
        <div className="flex justify-center py-14">
          <Spinner />
        </div>
      ) : filtered.length === 0 ? (
        <EmptyState
          icon={<Users className="h-5 w-5" />}
          title={candidates.length === 0 ? 'No candidates added' : 'No matching candidates'}
          description={
            candidates.length === 0
              ? 'Add eligible students before generating a seating plan.'
              : 'Try a different search term.'
          }
          action={
            candidates.length === 0 && exam.exam_status === 'draft' ? (
              <Button size="sm" onClick={() => setAddOpen(true)}>
                Add candidates
              </Button>
            ) : undefined
          }
        />
      ) : (
        <div className="overflow-x-auto">
          <table className="min-w-full divide-y divide-slate-100 text-sm">
            <thead>
              <tr className="text-left text-xs uppercase tracking-wide text-slate-500">
                <th className="px-5 py-3 font-medium">Student</th>
                <th className="px-5 py-3 font-medium">Register no</th>
                <th className="px-5 py-3 font-medium">Department</th>
                <th className="px-5 py-3 font-medium">Added</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-100">
              {filtered.map((candidate) => (
                <tr key={candidate.id} className="hover:bg-slate-50/60">
                  <td className="px-5 py-3">
                    <p className="font-medium text-slate-900">{candidate.student_name}</p>
                    <p className="text-xs text-slate-500">{candidate.student_email}</p>
                  </td>
                  <td className="px-5 py-3 font-mono text-xs text-slate-700">
                    {candidate.register_no}
                  </td>
                  <td className="px-5 py-3">
                    <Badge tone="slate">{candidate.dept}</Badge>
                  </td>
                  <td className="px-5 py-3 text-xs text-slate-500">
                    {formatDateTime(candidate.created_at)}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}

      <AddCandidatesModal
        open={addOpen}
        onClose={() => setAddOpen(false)}
        exam={exam}
        students={students}
        existingUserIDs={new Set(candidates.map((candidate) => candidate.user_id))}
        onDone={() => {
          setAddOpen(false)
          onChanged()
          onNotice({
            tone: 'success',
            title: 'Candidates added',
            message: 'The roster has been updated.',
          })
        }}
        onNotice={onNotice}
      />
    </Card>
  )
}

function AddCandidatesModal({
  open,
  onClose,
  exam,
  students,
  existingUserIDs,
  onDone,
  onNotice,
}: {
  open: boolean
  onClose: () => void
  exam: ExamView
  students: import('../../api/types').User[]
  existingUserIDs: Set<number>
  onDone: () => void
  onNotice: (notice: Notice) => void
}) {
  const [search, setSearch] = useState('')
  const [selected, setSelected] = useState<Record<number, { dept: string; register: string }>>({})
  const [error, setError] = useState<string | null>(null)
  const [details, setDetails] = useState<string[]>([])
  const [saving, setSaving] = useState(false)

  useEffect(() => {
    if (open) {
      setSelected({})
      setSearch('')
      setError(null)
      setDetails([])
    }
  }, [open])

  const available = useMemo(() => {
    const term = search.trim().toLowerCase()
    return students
      .filter((student) => !existingUserIDs.has(student.id))
      .filter(
        (student) =>
          !term ||
          student.name.toLowerCase().includes(term) ||
          student.email.toLowerCase().includes(term),
      )
  }, [students, existingUserIDs, search])

  const toggle = (studentID: number) => {
    setSelected((current) => {
      const next = { ...current }
      if (next[studentID]) {
        delete next[studentID]
      } else {
        next[studentID] = {
          dept: 'CSE',
          register: `IECC-REG-${studentID}`,
        }
      }
      return next
    })
  }

  const updateField = (studentID: number, field: 'dept' | 'register', value: string) => {
    setSelected((current) => ({
      ...current,
      [studentID]: { ...current[studentID], [field]: value },
    }))
  }

  const submit = async () => {
    setError(null)
    setDetails([])
    const entries = Object.entries(selected)
    if (entries.length === 0) {
      setError('Select at least one student.')
      return
    }
    const candidates: CandidateInput[] = []
    for (const [rawID, value] of entries) {
      const register = value.register.trim()
      const dept = value.dept.trim()
      if (!register || register.length < 2) {
        setError('Every selected student needs a register number of at least 2 characters.')
        return
      }
      if (!dept) {
        setError('Every selected student needs a department.')
        return
      }
      candidates.push({ user_id: Number(rawID), dept, register_no: register })
    }
    setSaving(true)
    try {
      await api.addCandidates(exam.id, candidates)
      onDone()
    } catch (err) {
      setError(errorMessage(err))
      setDetails(errorDetails(err))
      onNotice({
        tone: 'error',
        title: 'Candidates could not be added',
        message: errorMessage(err),
        details: errorDetails(err),
      })
    } finally {
      setSaving(false)
    }
  }

  return (
    <Modal
      open={open}
      onClose={onClose}
      title="Add candidates"
      description={`${exam.course_code} · ${formatDate(exam.exam_date)}`}
      size="lg"
      footer={
        <>
          <Button variant="secondary" onClick={onClose}>
            Cancel
          </Button>
          <Button loading={saving} onClick={submit} icon={<Plus className="h-4 w-4" />}>
            Add {Object.keys(selected).length || ''} candidate
            {Object.keys(selected).length === 1 ? '' : 's'}
          </Button>
        </>
      }
    >
      <div className="space-y-3">
        {error && (
          <Alert tone="error" title="Could not add candidates">
            <p>{error}</p>
            {details.length > 0 && (
              <ul className="mt-2 list-disc space-y-0.5 pl-4">
                {details.map((detail) => (
                  <li key={detail}>{detail}</li>
                ))}
              </ul>
            )}
          </Alert>
        )}
        <div className="relative">
          <Search className="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-slate-400" />
          <Input
            value={search}
            onChange={(event) => setSearch(event.target.value)}
            placeholder="Search students by name or email"
            className="pl-9"
          />
        </div>

        {available.length === 0 ? (
          <p className="py-6 text-center text-sm text-slate-500">
            No eligible students are left to add.
          </p>
        ) : (
          <ul className="divide-y divide-slate-100 rounded-lg border border-slate-200">
            {available.map((student) => {
              const chosen = selected[student.id]
              return (
                <li key={student.id} className="px-4 py-3">
                  <label className="flex items-start gap-3">
                    <input
                      type="checkbox"
                      checked={Boolean(chosen)}
                      onChange={() => toggle(student.id)}
                      className="mt-1 h-4 w-4 rounded border-slate-300 text-brand-600 focus:ring-brand-500"
                    />
                    <div className="min-w-0 flex-1">
                      <p className="text-sm font-medium text-slate-900">{student.name}</p>
                      <p className="text-xs text-slate-500">{student.email}</p>
                      {chosen && (
                        <div className="mt-2 grid gap-2 sm:grid-cols-2">
                          <Field label="Department">
                            <Input
                              value={chosen.dept}
                              onChange={(event) => updateField(student.id, 'dept', event.target.value)}
                              placeholder="CSE"
                            />
                          </Field>
                          <Field label="Register number">
                            <Input
                              value={chosen.register}
                              onChange={(event) =>
                                updateField(student.id, 'register', event.target.value)
                              }
                              placeholder="IECC-CSE-2023-001"
                            />
                          </Field>
                        </div>
                      )}
                    </div>
                  </label>
                </li>
              )
            })}
          </ul>
        )}

        {Object.keys(selected).length > 0 && (
          <p className="text-xs text-slate-500">
            {Object.keys(selected).length} student(s) selected. Same-day time clashes are rejected by
            the server with full detail.
          </p>
        )}
      </div>
    </Modal>
  )
}

/* -------------------------------------------------------------- Invigilators */

function InvigilatorsTab({
  exam,
  assignments,
  invigilators,
  halls,
  chartHalls,
  loading,
  onChanged,
  onNotice,
}: {
  exam: ExamView
  assignments: import('../../api/types').AssignmentView[]
  invigilators: import('../../api/types').User[]
  halls: Hall[]
  chartHalls: { id: number; name: string; block: string }[]
  loading: boolean
  onChanged: () => void
  onNotice: (notice: Notice) => void
}) {
  const [invigilatorID, setInvigilatorID] = useState('')
  const [hallID, setHallID] = useState('')
  const [error, setError] = useState<string | null>(null)
  const [saving, setSaving] = useState(false)
  const [removingID, setRemovingID] = useState<number | null>(null)

  const liveHalls =
    exam.exam_status === 'allocated' || exam.exam_status === 'published'
      ? chartHalls
      : halls.map((hall) => ({ id: hall.id, name: hall.name, block: hall.block }))

  const assign = async (event: React.FormEvent) => {
    event.preventDefault()
    setError(null)
    if (!invigilatorID || !hallID) {
      setError('Select both an invigilator and a hall.')
      return
    }
    setSaving(true)
    try {
      await api.assignInvigilator(exam.id, Number(invigilatorID), Number(hallID))
      setInvigilatorID('')
      setHallID('')
      onChanged()
      onNotice({
        tone: 'success',
        title: 'Invigilator assigned',
        message: 'The assignment is now active for this examination.',
      })
    } catch (err) {
      setError(errorMessage(err))
    } finally {
      setSaving(false)
    }
  }

  const remove = async (assignmentID: number) => {
    setError(null)
    setRemovingID(assignmentID)
    try {
      await api.removeInvigilator(exam.id, assignmentID)
      onChanged()
    } catch (err) {
      setError(errorMessage(err))
    } finally {
      setRemovingID(null)
    }
  }

  return (
    <div className="space-y-6">
      <Card>
        <CardHeader
          title="Assign an invigilator"
          description="Each invigilator can be assigned once per hall. Students never see this data."
        />
        <form onSubmit={assign} className="space-y-3 px-5 py-4">
          {error && <Alert tone="error">{error}</Alert>}
          <div className="grid gap-4 sm:grid-cols-3">
            <Field label="Invigilator">
              <Select value={invigilatorID} onChange={(event) => setInvigilatorID(event.target.value)}>
                <option value="">Select invigilator</option>
                {invigilators.map((invigilator) => (
                  <option key={invigilator.id} value={invigilator.id}>
                    {invigilator.name}
                  </option>
                ))}
              </Select>
            </Field>
            <Field label="Hall">
              <Select value={hallID} onChange={(event) => setHallID(event.target.value)}>
                <option value="">Select hall</option>
                {liveHalls.map((hall) => (
                  <option key={hall.id} value={hall.id}>
                    {hall.name} · {hall.block}
                  </option>
                ))}
              </Select>
            </Field>
            <div className="flex items-end">
              <Button type="submit" loading={saving} icon={<UserPlus className="h-4 w-4" />}>
                Assign
              </Button>
            </div>
          </div>
          {liveHalls.length === 0 && (
            <Alert tone="warning" title="No halls available">
              Allocate seats first, or create a hall before assigning invigilators.
            </Alert>
          )}
        </form>
      </Card>

      <Card>
        <CardHeader title="Current assignments" />
        {loading && assignments.length === 0 ? (
          <div className="flex justify-center py-12">
            <Spinner />
          </div>
        ) : assignments.length === 0 ? (
          <EmptyState
            icon={<Users className="h-5 w-5" />}
            title="No invigilators assigned"
            description="Assign staff to each hall used by this examination."
          />
        ) : (
          <div className="overflow-x-auto">
            <table className="min-w-full divide-y divide-slate-100 text-sm">
              <thead>
                <tr className="text-left text-xs uppercase tracking-wide text-slate-500">
                  <th className="px-5 py-3 font-medium">Invigilator</th>
                  <th className="px-5 py-3 font-medium">Hall</th>
                  <th className="px-5 py-3 font-medium">Assigned</th>
                  <th className="px-5 py-3 text-right font-medium">Actions</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-slate-100">
                {assignments.map((assignment) => (
                  <tr key={assignment.id} className="hover:bg-slate-50/60">
                    <td className="px-5 py-3">
                      <p className="font-medium text-slate-900">{assignment.invigilator_name}</p>
                      <p className="text-xs text-slate-500">{assignment.invigilator_email}</p>
                    </td>
                    <td className="px-5 py-3">
                      <p className="text-slate-800">{assignment.hall_name}</p>
                      <p className="text-xs text-slate-500">{assignment.block}</p>
                    </td>
                    <td className="px-5 py-3 text-xs text-slate-500">
                      {formatDateTime(assignment.created_at)}
                    </td>
                    <td className="px-5 py-3 text-right">
                      <Button
                        variant="ghost"
                        size="sm"
                        className="text-rose-600 hover:bg-rose-50"
                        loading={removingID === assignment.id}
                        onClick={() => remove(assignment.id)}
                      >
                        Remove
                      </Button>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </Card>
    </div>
  )
}

/* -------------------------------------------------------------------- Edit */

function EditExamButton({ exam, onSaved }: { exam: ExamView; onSaved: () => void }) {
  const [open, setOpen] = useState(false)
  const [form, setForm] = useState<ExamInput>({
    course_code: exam.course_code,
    course_name: exam.course_name,
    exam_date: exam.exam_date,
    start_time: exam.start_time,
    end_time: exam.end_time,
  })
  const [error, setError] = useState<string | null>(null)
  const [saving, setSaving] = useState(false)

  useEffect(() => {
    if (open) {
      setForm({
        course_code: exam.course_code,
        course_name: exam.course_name,
        exam_date: exam.exam_date,
        start_time: exam.start_time,
        end_time: exam.end_time,
      })
      setError(null)
    }
  }, [open, exam])

  const submit = async (event: React.FormEvent) => {
    event.preventDefault()
    setError(null)
    if (form.start_time >= form.end_time) {
      setError('End time must be after the start time.')
      return
    }
    setSaving(true)
    try {
      await api.updateExam(exam.id, {
        ...form,
        course_code: form.course_code.trim().toUpperCase(),
        course_name: form.course_name.trim(),
      })
      setOpen(false)
      onSaved()
    } catch (err) {
      setError(errorMessage(err))
    } finally {
      setSaving(false)
    }
  }

  return (
    <>
      <Button variant="secondary" icon={<Edit3 className="h-4 w-4" />} onClick={() => setOpen(true)}>
        Edit
      </Button>
      <Modal
        open={open}
        onClose={() => setOpen(false)}
        title="Edit examination"
        description="Only draft examinations can be edited. Candidate clashes are re-checked."
        footer={
          <>
            <Button variant="secondary" onClick={() => setOpen(false)}>
              Cancel
            </Button>
            <Button form="edit-exam-form" type="submit" loading={saving}>
              Save changes
            </Button>
          </>
        }
      >
        <form id="edit-exam-form" onSubmit={submit} className="space-y-4">
          {error && <Alert tone="error">{error}</Alert>}
          <div className="grid grid-cols-2 gap-4">
            <Field label="Course code">
              <Input
                value={form.course_code}
                onChange={(event) => setForm({ ...form, course_code: event.target.value })}
                required
              />
            </Field>
            <Field label="Course name">
              <Input
                value={form.course_name}
                onChange={(event) => setForm({ ...form, course_name: event.target.value })}
                required
              />
            </Field>
          </div>
          <Field label="Examination date">
            <Input
              type="date"
              value={form.exam_date}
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
    </>
  )
}
