const API_BASE = (import.meta.env.VITE_API_BASE as string | undefined)?.replace(/\/$/, '') || ''

export interface ApiResponse<T> {
  ok: boolean
  data?: T
  error?: string
  message?: string
}

export type Role = 'user' | 'mini-admin' | 'admin'

export interface User {
  id: number
  username: string
  name: string
  role: Role
  is_active: boolean
  created_at: string
  updated_at: string
}

export interface Word {
  id: number
  word: string
  trans: string
  pos: string
  created_at: string
  mistake_times?: number
  is_assigned?: boolean
}

export interface WordListResult {
  items: Word[]
  total: number
  page: number
  page_size: number
}

export interface StudentAssignment {
  id: number
  title: string
  teacher_name: string
  due_date: string
  word_count: number
  created_at: string
}

export interface RecordSummary {
  id: number
  range: string
  cc: number
  ic: number
  created_at: string
}

export interface StudentOverview {
  total_words: number
  mistake_count: number
  total_correct: number
  total_wrong: number
  session_count: number
  assignments: StudentAssignment[]
  recent_records: RecordSummary[]
}

export interface SessionWord {
  id: number
  word: string
  trans: string
  pos: string
  options: string[]
  mistake_times: number
}

export interface MistakeItem {
  id: number
  wid: number
  word: string
  trans: string
  pos: string
  times: number
  created_at: string
  updated_at: string
}

export interface StudentProgress {
  id: number
  username: string
  name: string
  session_count: number
  total_correct: number
  total_wrong: number
  mistake_count: number
  last_studied_at: string
}

export interface StudentDetail {
  id: number
  username: string
  name: string
  records: RecordSummary[]
  mistakes: { wid: number; word: string; trans: string; times: number; updated_at: string }[]
}

export interface InviteCodeItem {
  id: number
  code: string
  used_by?: number
  used_at?: string
  expires_at: string
  created_at: string
  status: 'active' | 'used' | 'expired'
}

export interface AssignmentSummary {
  id: number
  title: string
  student_id: number
  student_name: string
  due_date: string
  word_count: number
  created_at: string
}

export interface ImportResult {
  inserted: number
  updated: number
  rejected: { word: string; trans: string; reason: string }[]
}

export interface LoginLogRow {
  id: number
  uid?: number
  username: string
  role: string
  ip: string
  user_agent: string
  success: boolean
  reason: string
  created_at: string
}

export interface AdminSummary {
  total_users: number
  student_count: number
  teacher_count: number
  admin_count: number
  total_logins_24h: number
  failed_logins_24h: number
}

const TOKEN_KEY = 'wordrec_token'

export function getToken(): string {
  return localStorage.getItem(TOKEN_KEY) || ''
}

export function setToken(token: string) {
  if (token) {
    localStorage.setItem(TOKEN_KEY, token)
  } else {
    localStorage.removeItem(TOKEN_KEY)
  }
}

export async function apiRequest<T>(path: string, options: RequestInit = {}): Promise<ApiResponse<T>> {
  const token = getToken()
  const headers = new Headers(options.headers || {})
  if (token) {
    headers.set('Authorization', `Bearer ${token}`)
  }
  if (options.body && !(options.body instanceof FormData) && !headers.has('Content-Type')) {
    headers.set('Content-Type', 'application/json')
  }

  const res = await fetch(`${API_BASE}${path}`, { ...options, headers })
  const payload = (await res.json().catch(() => ({ ok: false, error: '服务器响应异常' }))) as ApiResponse<T>
  if (!res.ok && payload.ok !== false) {
    return { ok: false, error: payload.error || `请求失败 (${res.status})` }
  }
  return payload
}
