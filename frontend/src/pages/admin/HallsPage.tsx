import { useEffect, useState } from 'react'
import {
  Building2,
  Grid3x3,
  Lock,
  Pencil,
  Plus,
  Search,
  Trash2,
} from 'lucide-react'
import { api } from '../../api/client'
import type { Hall, HallInput } from '../../api/types'
import { errorMessage, useApiData } from '../../lib/useApiData'
import {
  Alert,
  Button,
  Card,
  EmptyState,
  Field,
  Input,
  Modal,
  PageHeader,
  Spinner,
} from '../../components/ui'

interface HallForm {
  name: string
  block: string
  rows: string
  seatsPerRow: string
}

const emptyForm: HallForm = { name: '', block: '', rows: '', seatsPerRow: '' }

export default function HallsPage() {
  const [search, setSearch] = useState('')
  const { data, loading, error, reload } = useApiData(() => api.halls(search), [search])

  const [modalOpen, setModalOpen] = useState(false)
  const [editing, setEditing] = useState<Hall | null>(null)
  const [form, setForm] = useState<HallForm>(emptyForm)
  const [formError, setFormError] = useState<string | null>(null)
  const [saving, setSaving] = useState(false)

  const [deleting, setDeleting] = useState<Hall | null>(null)
  const [deleteError, setDeleteError] = useState<string | null>(null)
  const [deletingBusy, setDeletingBusy] = useState(false)

  const rows = Number(form.rows) || 0
  const seatsPerRow = Number(form.seatsPerRow) || 0
  const capacity = rows * seatsPerRow

  useEffect(() => {
    if (!modalOpen) return
    if (editing) {
      setForm({
        name: editing.name,
        block: editing.block,
        rows: String(editing.rows),
        seatsPerRow: String(editing.seats_per_row),
      })
    } else {
      setForm(emptyForm)
    }
    setFormError(null)
  }, [modalOpen, editing])

  const openCreate = () => {
    setEditing(null)
    setModalOpen(true)
  }

  const openEdit = (hall: Hall) => {
    setEditing(hall)
    setModalOpen(true)
  }

  const submit = async (event: React.FormEvent) => {
    event.preventDefault()
    setFormError(null)
    if (form.name.trim().length < 2) {
      setFormError('Hall name must be at least 2 characters.')
      return
    }
    if (!form.block.trim()) {
      setFormError('Block is required.')
      return
    }
    if (rows <= 0 || seatsPerRow <= 0) {
      setFormError('Rows and seats per row must both be greater than zero.')
      return
    }
    const payload: HallInput = {
      name: form.name.trim(),
      block: form.block.trim(),
      rows,
      seats_per_row: seatsPerRow,
      capacity,
    }
    setSaving(true)
    try {
      if (editing) {
        await api.updateHall(editing.id, payload)
      } else {
        await api.createHall(payload)
      }
      setModalOpen(false)
      setEditing(null)
      reload()
    } catch (err) {
      setFormError(errorMessage(err))
    } finally {
      setSaving(false)
    }
  }

  const confirmDelete = async () => {
    if (!deleting) return
    setDeleteError(null)
    setDeletingBusy(true)
    try {
      await api.deleteHall(deleting.id)
      setDeleting(null)
      reload()
    } catch (err) {
      setDeleteError(errorMessage(err))
    } finally {
      setDeletingBusy(false)
    }
  }

  return (
    <div>
      <PageHeader
        title="Exam halls"
        description="Define venue layouts. Seat labels are generated automatically from the grid."
        actions={
          <Button icon={<Plus className="h-4 w-4" />} onClick={openCreate}>
            Add hall
          </Button>
        }
      />

      <Card>
        <div className="flex flex-wrap items-center justify-between gap-3 border-b border-slate-100 px-5 py-3">
          <div className="relative w-full max-w-xs">
            <Search className="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-slate-400" />
            <Input
              value={search}
              onChange={(event) => setSearch(event.target.value)}
              placeholder="Search halls or blocks"
              className="pl-9"
            />
          </div>
          <p className="text-xs text-slate-500">
            {data ? `${data.length} hall${data.length === 1 ? '' : 's'}` : 'Loading…'}
          </p>
        </div>

        {error != null && (
          <div className="p-5">
            <Alert tone="error" title="Could not load halls">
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
            icon={<Building2 className="h-5 w-5" />}
            title={search ? 'No halls match your search' : 'No halls yet'}
            description={
              search
                ? 'Try a different name or block.'
                : 'Create a hall, set its grid, and it will be available for allocation.'
            }
            action={
              !search ? (
                <Button size="sm" onClick={openCreate}>
                  Add your first hall
                </Button>
              ) : undefined
            }
          />
        ) : (
          <div className="overflow-x-auto">
            <table className="min-w-full divide-y divide-slate-100 text-sm">
              <thead>
                <tr className="text-left text-xs uppercase tracking-wide text-slate-500">
                  <th className="px-5 py-3 font-medium">Hall</th>
                  <th className="px-5 py-3 font-medium">Layout</th>
                  <th className="px-5 py-3 font-medium">Capacity</th>
                  <th className="px-5 py-3 font-medium">Live allocations</th>
                  <th className="px-5 py-3 text-right font-medium">Actions</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-slate-100">
                {data?.map((hall) => {
                  const locked = hall.active_allocations > 0
                  return (
                    <tr key={hall.id} className="hover:bg-slate-50/60">
                      <td className="px-5 py-4">
                        <p className="font-medium text-slate-900">{hall.name}</p>
                        <p className="text-xs text-slate-500">{hall.block}</p>
                      </td>
                      <td className="px-5 py-4">
                        <span className="inline-flex items-center gap-1.5 text-slate-600">
                          <Grid3x3 className="h-4 w-4 text-slate-400" />
                          {hall.rows} rows × {hall.seats_per_row}
                        </span>
                      </td>
                      <td className="px-5 py-4 font-medium text-slate-800">{hall.capacity}</td>
                      <td className="px-5 py-4">
                        {locked ? (
                          <span className="inline-flex items-center gap-1.5 text-amber-700">
                            <Lock className="h-4 w-4" />
                            {hall.active_allocations} seat(s)
                          </span>
                        ) : (
                          <span className="text-slate-500">None</span>
                        )}
                      </td>
                      <td className="px-5 py-4">
                        <div className="flex justify-end gap-1">
                          <Button
                            variant="ghost"
                            size="sm"
                            icon={<Pencil className="h-4 w-4" />}
                            disabled={locked}
                            title={locked ? 'Clear allocations before editing this hall' : 'Edit hall'}
                            onClick={() => openEdit(hall)}
                          >
                            Edit
                          </Button>
                          <Button
                            variant="ghost"
                            size="sm"
                            className="text-rose-600 hover:bg-rose-50 hover:text-rose-700"
                            icon={<Trash2 className="h-4 w-4" />}
                            disabled={locked}
                            title={locked ? 'This hall is in use' : 'Delete hall'}
                            onClick={() => {
                              setDeleting(hall)
                              setDeleteError(null)
                            }}
                          >
                            Delete
                          </Button>
                        </div>
                      </td>
                    </tr>
                  )
                })}
              </tbody>
            </table>
          </div>
        )}
      </Card>

      <Modal
        open={modalOpen}
        onClose={() => setModalOpen(false)}
        title={editing ? 'Edit hall' : 'Add examination hall'}
        description="Seat labels use the pattern A-R01-S01 derived from the hall name."
        footer={
          <>
            <Button variant="secondary" onClick={() => setModalOpen(false)}>
              Cancel
            </Button>
            <Button form="hall-form" type="submit" loading={saving}>
              {editing ? 'Save changes' : 'Create hall'}
            </Button>
          </>
        }
      >
        <form id="hall-form" onSubmit={submit} className="space-y-4">
          {formError && <Alert tone="error">{formError}</Alert>}
          <Field label="Hall name">
            <Input
              value={form.name}
              onChange={(event) => setForm({ ...form, name: event.target.value })}
              placeholder="e.g. Hall A"
              required
            />
          </Field>
          <Field label="Block / building">
            <Input
              value={form.block}
              onChange={(event) => setForm({ ...form, block: event.target.value })}
              placeholder="e.g. Block A"
              required
            />
          </Field>
          <div className="grid grid-cols-2 gap-4">
            <Field label="Rows" hint="Number of desk rows">
              <Input
                type="number"
                min={1}
                value={form.rows}
                onChange={(event) => setForm({ ...form, rows: event.target.value })}
                placeholder="6"
                required
              />
            </Field>
            <Field label="Seats per row">
              <Input
                type="number"
                min={1}
                value={form.seatsPerRow}
                onChange={(event) => setForm({ ...form, seatsPerRow: event.target.value })}
                placeholder="10"
                required
              />
            </Field>
          </div>
          <div className="rounded-lg bg-slate-50 px-4 py-3 text-sm text-slate-600">
            Calculated capacity:{' '}
            <span className="font-semibold text-slate-900">{capacity || 0} seats</span>
          </div>
        </form>
      </Modal>

      <Modal
        open={Boolean(deleting)}
        onClose={() => setDeleting(null)}
        title="Delete hall"
        description={deleting ? `${deleting.name} · ${deleting.block}` : undefined}
        size="sm"
        footer={
          <>
            <Button variant="secondary" onClick={() => setDeleting(null)}>
              Cancel
            </Button>
            <Button variant="danger" loading={deletingBusy} onClick={confirmDelete}>
              Delete hall
            </Button>
          </>
        }
      >
        <p className="text-sm text-slate-600">
          The hall is soft-deleted: historical allocations remain intact, but the hall can no longer
          be used for new allocations. This action cannot be undone from the UI.
        </p>
        {deleteError && (
          <div className="mt-3">
            <Alert tone="error">{deleteError}</Alert>
          </div>
        )}
      </Modal>
    </div>
  )
}
