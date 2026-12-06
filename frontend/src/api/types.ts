export type Role = 'coe_admin' | 'student' | 'invigilator'
export type ExamStatus = 'draft' | 'allocated' | 'published' | 'cancelled'

export interface User {
  id: number
  name: string
  email: string
  role: Role
  created_at: string
}

export interface LoginResult {
  token: string
  token_type: string
  expires_at: string
  user: User
}

export interface Hall {
  id: number
  name: string
  block: string
  capacity: number
  rows: number
  seats_per_row: number
  created_by: number
  status: string
  created_at: string
  updated_at: string
  active_allocations: number
  utilization_percent: number
}

export interface Examination {
  id: number
  course_code: string
  course_name: string
  exam_date: string
  start_time: string
  end_time: string
  exam_status: ExamStatus
  created_by: number
  status: string
  created_at: string
  updated_at: string
}

export interface ExamView extends Examination {
  candidate_count: number
  allocation_count: number
}

export interface CandidateView {
  id: number
  user_id: number
  student_name: string
  student_email: string
  dept: string
  register_no: string
  created_at: string
}

export interface HallSeatSummary {
  hall_id: number
  hall_name: string
  block: string
  capacity: number
  occupied: number
  vacant: number
  utilization_percent: number
  used: boolean
}

export interface AllocationSummary {
  exam_id: number
  course_code: string
  candidate_count: number
  total_capacity: number
  allocated_count: number
  halls_used: number
  occupied_seats: number
  vacant_seats: number
  utilization_percent: number
  status: ExamStatus
  halls: HallSeatSummary[]
}

export interface MoveResult {
  allocation_id: number
  examination_id: number
  hall_id: number
  hall_name: string
  seat_label: string
  register_no: string
}

export interface PublishResult {
  exam_id: number
  candidate_count: number
  allocation_count: number
  status: ExamStatus
  message: string
}

export interface ChartSeat {
  seat_label: string
  row: number
  seat: number
  occupied: boolean
  allocation_id?: number
  register_no?: string
  student_name?: string
  dept?: string
}

export interface ChartHall {
  hall_id: number
  hall_name: string
  block: string
  capacity: number
  rows: number
  seats_per_row: number
  occupied: number
  vacant: number
  utilization_percent: number
  seats: ChartSeat[]
}

export interface ExamChart {
  examination: {
    id: number
    course_code: string
    course_name: string
    exam_date: string
    start_time: string
    end_time: string
    exam_status: ExamStatus
  }
  candidate_count: number
  allocated_count: number
  halls: ChartHall[]
  total_occupied: number
  total_vacant: number
}

export interface MySeatItem {
  examination_id: number
  course_code: string
  course_name: string
  exam_date: string
  start_time: string
  end_time: string
  hall_name: string
  block: string
  row: number
  desk: number
  seat_label: string
}

export interface AssignmentView {
  id: number
  examination_id: number
  hall_id: number
  invigilator_user_id: number
  course_code: string
  course_name: string
  exam_date: string
  start_time: string
  end_time: string
  exam_status: ExamStatus
  hall_name: string
  block: string
  invigilator_name: string
  invigilator_email: string
  created_at: string
}

export interface AuditView {
  id: number
  actor_user_id: number
  actor_name: string
  actor_email: string
  action: string
  entity_type: string
  entity_id: number
  details: string
  created_at: string
}

export interface DashboardStats {
  total_halls: number
  total_capacity: number
  total_exams: number
  total_candidates: number
  total_allocations: number
  draft_exams: number
  allocated_exams: number
  published_exams: number
  cancelled_exams: number
}

export interface HallUtilization {
  hall_id: number
  hall_name: string
  block: string
  capacity: number
  occupied: number
  vacant: number
  utilization_percent: number
  exam_id?: number
  exam_course_code?: string
}

export interface Dashboard {
  stats: DashboardStats
  halls: HallUtilization[]
  recent_audit: AuditView[]
}

export interface ExamInput {
  course_code: string
  course_name: string
  exam_date: string
  start_time: string
  end_time: string
}

export interface HallInput {
  name: string
  block: string
  capacity: number
  rows: number
  seats_per_row: number
}

export interface CandidateInput {
  user_id: number
  dept: string
  register_no: string
}
