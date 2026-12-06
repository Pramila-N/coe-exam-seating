import axios, { AxiosError, type AxiosRequestConfig } from 'axios'
import type {
  AllocationSummary,
  AssignmentView,
  AuditView,
  CandidateInput,
  CandidateView,
  Dashboard,
  ExamChart,
  ExamInput,
  ExamView,
  Hall,
  HallInput,
  LoginResult,
  MoveResult,
  MySeatItem,
  PublishResult,
  User,
} from './types'

export const API_BASE_URL =
  import.meta.env.VITE_API_BASE_URL || 'http://localhost:8080'

export const TOKEN_KEY = 'coe.token'
export const USER_KEY = 'coe.user'

export class ApiError extends Error {
  status: number
  code: string
  details?: unknown

  constructor(message: string, status: number, code: string, details?: unknown) {
    super(message)
    this.name = 'ApiError'
    this.status = status
    this.code = code
    this.details = details
  }
}

const http = axios.create({
  baseURL: API_BASE_URL,
  headers: { 'Content-Type': 'application/json' },
  timeout: 20000,
})

http.interceptors.request.use((config) => {
  const token = localStorage.getItem(TOKEN_KEY)
  if (token) {
    config.headers = config.headers ?? {}
    config.headers.Authorization = `Bearer ${token}`
  }
  return config
})

http.interceptors.response.use(
  (response) => response,
  (error: AxiosError) => {
    const status = error.response?.status ?? 0
    if (status === 401) {
      // The token is missing, expired, or the account was deactivated. Clear
      // local credentials and let the auth context redirect to /login.
      localStorage.removeItem(TOKEN_KEY)
      localStorage.removeItem(USER_KEY)
      window.dispatchEvent(new Event('coe:unauthorized'))
    }

    const body = error.response?.data as
      | { error?: { code?: string; message?: string; details?: unknown } }
      | undefined
    const message =
      body?.error?.message ||
      (status === 0
        ? 'Cannot reach the API. Is the backend running?'
        : 'The request could not be completed.')
    return Promise.reject(
      new ApiError(message, status, body?.error?.code ?? 'request_failed', body?.error?.details),
    )
  },
)

async function unwrap<T>(config: AxiosRequestConfig): Promise<T> {
  const response = await http.request<{ success: boolean; data: T }>(config)
  return response.data.data
}

export const api = {
  login(email: string, password: string) {
    return unwrap<LoginResult>({
      url: '/auth/login',
      method: 'POST',
      data: { email, password },
    })
  },

  me() {
    return unwrap<User>({ url: '/auth/me', method: 'GET' })
  },

  dashboard() {
    return unwrap<Dashboard>({ url: '/coe/dashboard', method: 'GET' })
  },

  auditLogs(limit = 100) {
    return unwrap<AuditView[]>({
      url: '/coe/audit-logs',
      method: 'GET',
      params: { limit },
    })
  },

  students(search?: string) {
    return unwrap<User[]>({
      url: '/coe/students',
      method: 'GET',
      params: search ? { search } : undefined,
    })
  },

  invigilators(search?: string) {
    return unwrap<User[]>({
      url: '/coe/invigilators',
      method: 'GET',
      params: search ? { search } : undefined,
    })
  },

  halls(search?: string) {
    return unwrap<Hall[]>({
      url: '/coe/halls',
      method: 'GET',
      params: search ? { search } : undefined,
    })
  },

  hall(id: number) {
    return unwrap<Hall>({ url: `/coe/halls/${id}`, method: 'GET' })
  },

  createHall(input: HallInput) {
    return unwrap<Hall>({ url: '/coe/halls', method: 'POST', data: input })
  },

  updateHall(id: number, input: HallInput) {
    return unwrap<Hall>({ url: `/coe/halls/${id}`, method: 'PUT', data: input })
  },

  deleteHall(id: number) {
    return unwrap<null>({ url: `/coe/halls/${id}`, method: 'DELETE' })
  },

  exams(filters?: { search?: string; status?: string; date?: string }) {
    return unwrap<ExamView[]>({
      url: '/coe/exams',
      method: 'GET',
      params: filters,
    })
  },

  exam(id: number) {
    return unwrap<ExamView>({ url: `/coe/exams/${id}`, method: 'GET' })
  },

  createExam(input: ExamInput) {
    return unwrap<ExamView>({ url: '/coe/exams', method: 'POST', data: input })
  },

  updateExam(id: number, input: ExamInput) {
    return unwrap<ExamView>({ url: `/coe/exams/${id}`, method: 'PUT', data: input })
  },

  deleteExam(id: number) {
    return unwrap<null>({ url: `/coe/exams/${id}`, method: 'DELETE' })
  },

  cancelExam(id: number) {
    return unwrap<null>({ url: `/coe/exams/${id}/cancel`, method: 'POST' })
  },

  candidates(examID: number, search?: string) {
    return unwrap<CandidateView[]>({
      url: `/coe/exams/${examID}/candidates`,
      method: 'GET',
      params: search ? { search } : undefined,
    })
  },

  addCandidates(examID: number, candidates: CandidateInput[]) {
    return unwrap<CandidateView[]>({
      url: `/coe/exams/${examID}/candidates`,
      method: 'POST',
      data: { candidates },
    })
  },

  allocate(examID: number) {
    return unwrap<AllocationSummary>({
      url: `/coe/exams/${examID}/allocate`,
      method: 'POST',
    })
  },

  moveSeat(allocationID: number, hallID: number, seatLabel: string) {
    return unwrap<MoveResult>({
      url: `/coe/exams/allocations/${allocationID}`,
      method: 'PUT',
      data: { hall_id: hallID, seat_label: seatLabel },
    })
  },

  clearAllocations(examID: number) {
    return unwrap<null>({
      url: `/coe/exams/${examID}/allocations`,
      method: 'DELETE',
    })
  },

  publish(examID: number) {
    return unwrap<PublishResult>({
      url: `/coe/exams/${examID}/publish`,
      method: 'POST',
    })
  },

  chart(examID: number, hallID?: number) {
    return unwrap<ExamChart>({
      url: `/coe/exams/${examID}/chart`,
      method: 'GET',
      params: hallID ? { hall_id: hallID } : undefined,
    })
  },

  mySeat() {
    return unwrap<MySeatItem[]>({ url: '/coe/exams/my-seat', method: 'GET' })
  },

  invigilatorAssignments(examID: number) {
    return unwrap<AssignmentView[]>({
      url: `/coe/exams/${examID}/invigilators`,
      method: 'GET',
    })
  },

  assignInvigilator(examID: number, invigilatorUserID: number, hallID: number) {
    return unwrap<{ id: number }>({
      url: `/coe/exams/${examID}/invigilators`,
      method: 'POST',
      data: { invigilator_user_id: invigilatorUserID, hall_id: hallID },
    })
  },

  removeInvigilator(examID: number, assignmentID: number) {
    return unwrap<null>({
      url: `/coe/exams/${examID}/invigilators/${assignmentID}`,
      method: 'DELETE',
    })
  },

  myAssignments() {
    return unwrap<AssignmentView[]>({
      url: '/coe/invigilator/assignments',
      method: 'GET',
    })
  },
}
