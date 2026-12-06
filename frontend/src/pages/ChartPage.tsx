import { useMemo, useState } from 'react'
import { Link, useParams } from 'react-router-dom'
import {
  Armchair,
  ArrowLeft,
  CalendarDays,
  CheckCircle2,
  Info,
  MoveRight,
  Users,
  X,
} from 'lucide-react'
import { api } from '../api/client'
import type { ChartHall, ChartSeat } from '../api/types'
import { errorMessage, useApiData } from '../lib/useApiData'
import { useAuth } from '../auth/AuthContext'
import {
  Alert,
  Badge,
  Button,
  Card,
  EmptyState,
  ExamStatusBadge,
  Modal,
  PageHeader,
  ProgressBar,
  Select,
  Spinner,
  StatCard,
  cx,
} from '../components/ui'
import { formatDate, formatTime } from '../lib/format'

interface Selection {
  allocationID: number
  hallID: number
  hallName: string
  seatLabel: string
  registerNo?: string
  studentName?: string
}

interface MoveTarget {
  hallID: number
  hallName: string
  seatLabel: string
}

export default function ChartPage() {
  const { id } = useParams()
  const examID = Number(id)
  if (!Number.isInteger(examID) || examID <= 0) {
    return (
      <Alert tone="error" title="Invalid examination">
        The examination identifier in the URL is not valid.
      </Alert>
    )
  }
  return <ChartInner examID={examID} />
}

function ChartInner({ examID }: { examID: number }) {
  const { user } = useAuth()
  const { data: chart, loading, error, reload } = useApiData(() => api.chart(examID), [examID])
  const [hallFilter, setHallFilter] = useState('all')
  const [selection, setSelection] = useState<Selection | null>(null)
  const [moveTarget, setMoveTarget] = useState<MoveTarget | null>(null)
  const [moving, setMoving] = useState(false)
  const [moveError, setMoveError] = useState<string | null>(null)
  const [detailSeat, setDetailSeat] = useState<{ seat: ChartSeat; hall: ChartHall } | null>(null)
  const [notice, setNotice] = useState<string | null>(null)

  const isAdmin = user?.role === 'coe_admin'
  const canMove = isAdmin && chart?.examination.exam_status === 'allocated'

  const halls = useMemo(() => {
    if (!chart) return []
    if (hallFilter === 'all') return chart.halls
    return chart.halls.filter((hall) => String(hall.hall_id) === hallFilter)
  }, [chart, hallFilter])

  const backTo =
    user?.role === 'invigilator' ? '/invigilator' : `/admin/exams/${examID}`

  if (loading && !chart) {
    return (
      <div className="flex justify-center py-20">
        <Spinner className="h-8 w-8" />
      </div>
    )
  }

  if (error != null || !chart) {
    return (
      <div>
        <Link
          to={backTo}
          className="mb-4 inline-flex items-center gap-1 text-sm font-medium text-slate-600 hover:text-slate-900"
        >
          <ArrowLeft className="h-4 w-4" /> Back
        </Link>
        <Alert tone="error" title="Seating chart unavailable">
          {errorMessage(error, 'You may not have access to this examination.')}
        </Alert>
      </div>
    )
  }

  const totalCapacity = chart.halls.reduce((sum, hall) => sum + hall.capacity, 0)

  const handleSeatClick = (seat: ChartSeat, hall: ChartHall) => {
    if (seat.occupied && seat.allocation_id) {
      if (canMove) {
        if (selection?.allocationID === seat.allocation_id) {
          setSelection(null)
          return
        }
        setSelection({
          allocationID: seat.allocation_id,
          hallID: hall.hall_id,
          hallName: hall.hall_name,
          seatLabel: seat.seat_label,
          registerNo: seat.register_no,
          studentName: seat.student_name,
        })
        setNotice(null)
        return
      }
      setDetailSeat({ seat, hall })
      return
    }

    // Vacant seat.
    if (canMove && selection) {
      setMoveTarget({ hallID: hall.hall_id, hallName: hall.hall_name, seatLabel: seat.seat_label })
      setMoveError(null)
      return
    }
    setDetailSeat({ seat, hall })
  }

  const confirmMove = async () => {
    if (!selection || !moveTarget) return
    setMoving(true)
    setMoveError(null)
    try {
      await api.moveSeat(selection.allocationID, moveTarget.hallID, moveTarget.seatLabel)
      setNotice(
        `${selection.studentName ?? 'Student'} moved from ${selection.seatLabel} to ${moveTarget.seatLabel} (${moveTarget.hallName}).`,
      )
      setMoveTarget(null)
      setSelection(null)
      reload()
    } catch (err) {
      setMoveError(errorMessage(err))
    } finally {
      setMoving(false)
    }
  }

  const exam = chart.examination

  return (
    <div>
      <Link
        to={backTo}
        className="mb-4 inline-flex items-center gap-1 text-sm font-medium text-slate-600 hover:text-slate-900"
      >
        <ArrowLeft className="h-4 w-4" /> {user?.role === 'invigilator' ? 'My assignments' : 'Examination'}
      </Link>

      <PageHeader
        title={`${exam.course_code} · ${exam.course_name}`}
        description={`${formatDate(exam.exam_date)} · ${formatTime(exam.start_time)} – ${formatTime(exam.end_time)}`}
        actions={<ExamStatusBadge status={exam.exam_status} />}
      />

      {notice && (
        <div className="mb-5">
          <Alert tone="success" title="Seat updated">
            {notice}
          </Alert>
        </div>
      )}

      {chart.examination.exam_status === 'published' && (
        <div className="mb-5">
          <Alert tone="info" title="Published seating plan">
            This plan is live and read-only. Students see only their own seat; invigilators see the
            halls they are assigned to.
          </Alert>
        </div>
      )}

      <div className="mb-6 grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
        <StatCard
          label="Candidates"
          value={chart.candidate_count}
          icon={<Users className="h-5 w-5" />}
          tone="brand"
        />
        <StatCard
          label="Seats allocated"
          value={chart.allocated_count}
          hint={isAdmin ? undefined : 'In your assigned halls'}
          icon={<Armchair className="h-5 w-5" />}
          tone="emerald"
        />
        <StatCard
          label={isAdmin ? 'Occupied' : 'Vacant seats'}
          value={isAdmin ? chart.total_occupied : chart.total_vacant}
          hint={
            isAdmin
              ? `${chart.total_vacant} vacant across ${totalCapacity} seats`
              : `${chart.total_occupied} occupied across ${totalCapacity} seats`
          }
          icon={<CheckCircle2 className="h-5 w-5" />}
          tone="amber"
        />
        <StatCard
          label="Halls in use"
          value={chart.halls.length}
          icon={<CalendarDays className="h-5 w-5" />}
          tone="slate"
        />
      </div>

      {selection && canMove && (
        <div className="mb-5 flex flex-wrap items-center justify-between gap-3 rounded-xl border border-amber-200 bg-amber-50 px-4 py-3 text-sm text-amber-900">
          <span className="flex items-center gap-2">
            <MoveRight className="h-4 w-4" />
            Moving <strong>{selection.studentName}</strong> ({selection.registerNo}) from{' '}
            <strong>{selection.seatLabel}</strong>. Click a vacant seat in any hall.
          </span>
          <Button
            size="sm"
            variant="secondary"
            icon={<X className="h-4 w-4" />}
            onClick={() => setSelection(null)}
          >
            Cancel
          </Button>
        </div>
      )}

      <div className="mb-4 flex flex-wrap items-center justify-between gap-3">
        <div className="flex flex-wrap items-center gap-4 text-xs text-slate-600">
          <span className="flex items-center gap-1.5">
            <span className="inline-block h-3.5 w-3.5 rounded bg-brand-600" /> Occupied
          </span>
          <span className="flex items-center gap-1.5">
            <span className="inline-block h-3.5 w-3.5 rounded border border-slate-300 bg-white" />{' '}
            Vacant
          </span>
          {selection && (
            <span className="flex items-center gap-1.5">
              <span className="inline-block h-3.5 w-3.5 rounded bg-amber-400 ring-2 ring-amber-500" />{' '}
              Selected
            </span>
          )}
        </div>
        {chart.halls.length > 1 && (
          <div className="w-full sm:w-56">
            <Select value={hallFilter} onChange={(event) => setHallFilter(event.target.value)}>
              <option value="all">All halls</option>
              {chart.halls.map((hall) => (
                <option key={hall.hall_id} value={hall.hall_id}>
                  {hall.hall_name}
                </option>
              ))}
            </Select>
          </div>
        )}
      </div>

      {halls.length === 0 ? (
        <Card>
          <EmptyState
            icon={<Armchair className="h-5 w-5" />}
            title="No seats to display"
            description={
              chart.examination.exam_status === 'draft'
                ? 'Generate seat allocations from the examination page to see the chart.'
                : 'No active allocations are available for this examination.'
            }
            action={
              user?.role === 'coe_admin' ? (
                <Link to={`/admin/exams/${examID}`}>
                  <Button size="sm">Go to examination</Button>
                </Link>
              ) : undefined
            }
          />
        </Card>
      ) : (
        <div className="space-y-6">
          {halls.map((hall) => (
            <HallCard
              key={hall.hall_id}
              hall={hall}
              selection={selection}
              canMove={canMove}
              onSeatClick={handleSeatClick}
            />
          ))}
        </div>
      )}

      {canMove && (
        <p className="mt-4 flex items-center gap-1.5 text-xs text-slate-500">
          <Info className="h-3.5 w-3.5" />
          Click an occupied seat to select a student, then click a vacant seat to move them. Every
          move is validated and audited.
        </p>
      )}

      <Modal
        open={Boolean(moveTarget)}
        onClose={() => setMoveTarget(null)}
        title="Confirm seat move"
        size="sm"
        footer={
          <>
            <Button variant="secondary" onClick={() => setMoveTarget(null)}>
              Keep current seat
            </Button>
            <Button loading={moving} onClick={confirmMove} icon={<MoveRight className="h-4 w-4" />}>
              Move student
            </Button>
          </>
        }
      >
        {moveError && <Alert tone="error">{moveError}</Alert>}
        {!moveError && selection && moveTarget && (
          <div className="space-y-2 text-sm text-slate-600">
            <p>
              Move <strong className="text-slate-900">{selection.studentName}</strong> (
              {selection.registerNo}) to seat <strong className="text-slate-900">{moveTarget.seatLabel}</strong>{' '}
              in {moveTarget.hallName}?
            </p>
            <p className="text-xs text-slate-500">
              The destination must be vacant. If another invigilator or administrator moves the same
              seat first, the database will reject this change.
            </p>
          </div>
        )}
      </Modal>

      <Modal
        open={Boolean(detailSeat)}
        onClose={() => setDetailSeat(null)}
        title={detailSeat ? `Seat ${detailSeat.seat.seat_label}` : 'Seat'}
        size="sm"
        footer={
          <Button variant="secondary" onClick={() => setDetailSeat(null)}>
            Close
          </Button>
        }
      >
        {detailSeat && (
          <div className="space-y-3 text-sm">
            <div className="flex items-center justify-between">
              <span className="text-slate-500">Hall</span>
              <span className="font-medium text-slate-900">
                {detailSeat.hall.hall_name} · {detailSeat.hall.block}
              </span>
            </div>
            <div className="flex items-center justify-between">
              <span className="text-slate-500">Position</span>
              <span className="font-medium text-slate-900">
                Row {detailSeat.seat.row}, Seat {detailSeat.seat.seat}
              </span>
            </div>
            <div className="flex items-center justify-between">
              <span className="text-slate-500">Status</span>
              {detailSeat.seat.occupied ? (
                <Badge tone="brand">Occupied</Badge>
              ) : (
                <Badge tone="slate">Vacant</Badge>
              )}
            </div>
            {detailSeat.seat.occupied && (
              <>
                <div className="flex items-center justify-between">
                  <span className="text-slate-500">Student</span>
                  <span className="font-medium text-slate-900">{detailSeat.seat.student_name}</span>
                </div>
                <div className="flex items-center justify-between">
                  <span className="text-slate-500">Register no</span>
                  <span className="font-mono text-xs text-slate-700">
                    {detailSeat.seat.register_no}
                  </span>
                </div>
                <div className="flex items-center justify-between">
                  <span className="text-slate-500">Department</span>
                  <Badge tone="slate">{detailSeat.seat.dept}</Badge>
                </div>
              </>
            )}
          </div>
        )}
      </Modal>
    </div>
  )
}

function HallCard({
  hall,
  selection,
  canMove,
  onSeatClick,
}: {
  hall: ChartHall
  selection: Selection | null
  canMove: boolean
  onSeatClick: (seat: ChartSeat, hall: ChartHall) => void
}) {
  const rows = new Map<number, ChartSeat[]>()
  for (const seat of hall.seats) {
    const list = rows.get(seat.row) ?? []
    list.push(seat)
    rows.set(seat.row, list)
  }
  const rowNumbers = Array.from(rows.keys()).sort((a, b) => a - b)

  return (
    <Card>
      <div className="flex flex-wrap items-center justify-between gap-3 border-b border-slate-100 px-5 py-4">
        <div>
          <h2 className="text-sm font-semibold text-slate-900">{hall.hall_name}</h2>
          <p className="text-xs text-slate-500">
            {hall.block} · {hall.rows} × {hall.seats_per_row} layout
          </p>
        </div>
        <div className="flex items-center gap-3 text-sm">
          <Badge tone="brand">{hall.occupied} occupied</Badge>
          <Badge tone="slate">{hall.vacant} vacant</Badge>
          <span className="font-semibold text-slate-700">{hall.utilization_percent}%</span>
        </div>
      </div>

      <div className="px-5 pb-2 pt-4">
        <ProgressBar value={hall.utilization_percent} />
      </div>

      <div className="overflow-x-auto p-5">
        <div className="inline-block min-w-full space-y-2">
          <div className="mb-1 flex items-center gap-2 pl-10 text-[10px] font-medium uppercase tracking-wide text-slate-400">
            {Array.from({ length: hall.seats_per_row }, (_, index) => (
              <span key={index} className="w-8 text-center">
                {index + 1}
              </span>
            ))}
          </div>
          {rowNumbers.map((rowNumber) => {
            const seats = (rows.get(rowNumber) ?? []).sort((a, b) => a.seat - b.seat)
            return (
              <div key={rowNumber} className="flex items-center gap-2">
                <span className="w-8 shrink-0 text-right text-xs font-medium text-slate-400">
                  R{String(rowNumber).padStart(2, '0')}
                </span>
                <div className="flex gap-2">
                  {seats.map((seat) => {
                    const isSelected = selection?.allocationID === seat.allocation_id
                    return (
                      <button
                        key={seat.seat_label}
                        onClick={() => onSeatClick(seat, hall)}
                        title={
                          seat.occupied
                            ? `${seat.seat_label} — ${seat.student_name} (${seat.register_no})`
                            : `${seat.seat_label} — vacant`
                        }
                        className={cx(
                          'flex h-8 w-8 items-center justify-center rounded text-[11px] font-semibold transition',
                          seat.occupied
                            ? 'bg-brand-600 text-white hover:bg-brand-700'
                            : 'border border-slate-200 bg-white text-slate-400 hover:border-brand-300 hover:text-brand-600',
                          isSelected && 'ring-2 ring-amber-500 ring-offset-1',
                          canMove && 'cursor-pointer',
                        )}
                      >
                        {seat.seat}
                      </button>
                    )
                  })}
                </div>
              </div>
            )
          })}
        </div>
      </div>
    </Card>
  )
}
