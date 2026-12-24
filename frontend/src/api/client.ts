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
  source?: string
  difficulty?: string
  created_at: string
  mistake_times?: number
  is_assigned?: boolean
}

export interface WordTagsResult {
  pos: string[]
  sources: string[]
  difficulties: string[]
}

export interface WordBankPreset {
  key: string
  name: string
  source: string
  difficulty: string
  url: string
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
  done_count?: number
  correct_count?: number
  wrong_count?: number
  completion_pct?: number
  status?: 'not_started' | 'in_progress' | 'completed'
  is_overdue?: boolean
  created_at: string
}

export interface RecordSummary {
  id: number
  range: string
  cc: number
  ic: number
  created_at: string
}

export type MemoryStage = 'new' | 'learning' | 'reviewing' | 'mastered'

export interface StudentOverview {
  total_words: number
  mistake_count: number
  due_count: number
  today_studied?: number
  streak_days?: number
  total_correct: number
  total_wrong: number
  session_count: number
  avg_retention: number
  assignments: StudentAssignment[]
  recent_records: RecordSummary[]
}

export interface CurvePoint {
  day_offset: number
  label: string
  due_count: number
  avg_retention: number
}

export interface DueWordItem {
  wid: number
  word: string
  trans: string
  pos: string
  memory_stage: MemoryStage
  retention: number
  interval_days: number
  lapses: number
  next_review_at: string
  is_overdue: boolean
}

export interface ForgettingCurveSummary {
  due_count: number
  new_count: number
  learning_count: number
  reviewing_count: number
  mastered_count: number
  avg_retention: number
  curve_points: CurvePoint[]
  due_words: DueWordItem[]
}

export interface SessionWord {
  id: number
  word: string
  trans: string
  pos: string
  options: string[]
  mistake_times: number
  memory_stage: MemoryStage
  retention: number
  interval_days: number
  next_review_at: string
  reps: number
  lapses: number
  is_spot_check?: boolean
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
  memory_stage: MemoryStage
  retention: number
  interval_days: number
  next_review_at: string
  is_due: boolean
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

export interface StudentStudiedWord {
  wid: number
  word: string
  trans: string
  pos: string
  reps: number
  lapses: number
  interval_days: number
  last_result: boolean
  mistake_times: number
  stage: 'learning' | 'reviewing' | 'mastered'
  last_review_at: string
  next_review_at: string
}

export interface StudentDetail {
  id: number
  username: string
  name: string
  records: RecordSummary[]
  mistakes: { wid: number; word: string; trans: string; pos?: string; times: number; updated_at: string }[]
  studied_words: StudentStudiedWord[]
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
  done_count?: number
  correct_count?: number
  wrong_count?: number
  completion_pct?: number
  status?: 'not_started' | 'in_progress' | 'completed'
  is_overdue?: boolean
  created_at: string
}

export interface AssignmentWordProgress {
  wid: number
  word: string
  pos: string
  trans: string
  state: 'pending' | 'correct' | 'wrong'
  mistake_times: number
  last_review_at: string
}

export interface AssignmentProgressDetail extends AssignmentSummary {
  words: AssignmentWordProgress[]
}

export interface AutoDailyTaskItem {
  id: number
  student_id: number
  student_name: string
  title_prefix: string
  word_count: number
  pos: string
  source?: string
  difficulty?: string
  exclude_studied: boolean
  timezone: string
  is_active: boolean
  last_generated_date: string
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

export interface WebhookConfig {
  id: number
  name: string
  channel: 'telegram' | 'generic'
  url: string
  bot_token_masked: string
  chat_id: string
  events: string[]
  is_active: boolean
  created_at: string
  updated_at: string
}

const TOKEN_KEY = 'wordrec_token'
const REFRESH_TOKEN_KEY = 'wordrec_refresh_token'
const REFRESH_AT_KEY = 'wordrec_rt_at'
export const REFRESH_COOLDOWN_MS = 8 * 60 * 60 * 1000 // 8 hours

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

export function getRefreshToken(): string {
  return localStorage.getItem(REFRESH_TOKEN_KEY) || ''
}

export function setRefreshToken(token: string, markRefreshed = true) {
  if (token) {
    localStorage.setItem(REFRESH_TOKEN_KEY, token)
    if (markRefreshed) {
      localStorage.setItem(REFRESH_AT_KEY, String(Date.now()))
    }
  } else {
    localStorage.removeItem(REFRESH_TOKEN_KEY)
    localStorage.removeItem(REFRESH_AT_KEY)
  }
}

export function shouldProactivelyRefresh(): boolean {
  const rt = getRefreshToken()
  if (!rt) return false
  const last = Number(localStorage.getItem(REFRESH_AT_KEY) || '0')
  return !last || Date.now() - last >= REFRESH_COOLDOWN_MS
}

let inflightRefresh: Promise<boolean> | null = null

async function tryRefreshTokens(): Promise<boolean> {
  if (inflightRefresh) return inflightRefresh
  const refreshToken = getRefreshToken()
  if (!refreshToken) return false

  inflightRefresh = (async () => {
    try {
      const res = await fetch(`${API_BASE}/api/auth/refresh`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ refresh_token: refreshToken }),
      })
      const payload = (await res.json().catch(() => null)) as ApiResponse<{
        token: string
        refresh_token: string
        user: User
      }> | null
      if (res.ok && payload?.ok && payload.data?.token) {
        setToken(payload.data.token)
        if (payload.data.refresh_token) {
          const rotated = payload.data.refresh_token !== refreshToken
          setRefreshToken(payload.data.refresh_token, rotated)
        }
        return true
      }
      setToken('')
      setRefreshToken('')
      return false
    } catch {
      return false
    } finally {
      inflightRefresh = null
    }
  })()

  return inflightRefresh
}

export async function apiRequest<T>(
  path: string,
  options: RequestInit = {},
  allowRefresh = true,
): Promise<ApiResponse<T>> {
  const token = getToken()
  const headers = new Headers(options.headers || {})
  if (token) {
    headers.set('Authorization', `Bearer ${token}`)
  }
  if (options.body && !(options.body instanceof FormData) && !headers.has('Content-Type')) {
    headers.set('Content-Type', 'application/json')
  }

  const res = await fetch(`${API_BASE}${path}`, { ...options, headers })

  // Silently refresh expired access token once and retry original request.
  if (
    res.status === 401 &&
    allowRefresh &&
    !path.startsWith('/api/auth/login') &&
    !path.startsWith('/api/auth/register') &&
    !path.startsWith('/api/auth/refresh')
  ) {
    const refreshed = await tryRefreshTokens()
    if (refreshed) {
      return apiRequest<T>(path, options, false)
    }
  }

  const payload = (await res.json().catch(() => ({ ok: false, error: '服务器响应异常' }))) as ApiResponse<T>
  if (!res.ok && payload.ok !== false) {
    return { ok: false, error: payload.error || `请求失败 (${res.status})` }
  }
  return payload
}
