import { Bell, Check, ChevronLeft, ChevronRight, CloudDownload, Copy, KeyRound, Pencil, Search, Send, Shuffle, Sparkles, Trash2, Upload, Users, X } from 'lucide-react'
import { useEffect, useState } from 'react'
import {
  apiRequest,
  AssignmentProgressDetail,
  AssignmentSummary,
  AutoDailyTaskItem,
  ImportResult,
  InviteCodeItem,
  StudentDetail,
  StudentProgress,
  Word,
  WordBankPreset,
  WordListResult,
  WordTagsResult,
} from '../api/client'
import { WebhookPanel } from '../components/WebhookPanel'

type Tab = 'students' | 'import' | 'assign' | 'invites' | 'notify'

export function TeacherPage() {
  const [tab, setTab] = useState<Tab>('students')
  const [students, setStudents] = useState<StudentProgress[]>([])
  const [selectedStudent, setSelectedStudent] = useState<StudentDetail | null>(null)
  const [detailTab, setDetailTab] = useState<'studied' | 'mistakes' | 'records'>('studied')
  const [studiedFilter, setStudiedFilter] = useState<'all' | 'wrong' | 'learning' | 'reviewing' | 'mastered'>('all')
  const [invites, setInvites] = useState<InviteCodeItem[]>([])
  const [inviteCount, setInviteCount] = useState(5)
  const [assignments, setAssignments] = useState<AssignmentSummary[]>([])
  const [selectedAssignDetail, setSelectedAssignDetail] = useState<AssignmentProgressDetail | null>(null)
  const [editingAssignmentId, setEditingAssignmentId] = useState<number | null>(null)
  const [editAssignTitle, setEditAssignTitle] = useState('')
  const [editAssignDue, setEditAssignDue] = useState('')
  const [autoTasks, setAutoTasks] = useState<AutoDailyTaskItem[]>([])
  const [autoTitlePrefix, setAutoTitlePrefix] = useState('每日背诵任务')
  const [autoWordCount, setAutoWordCount] = useState(20)
  const [autoTimezone, setAutoTimezone] = useState(() => {
    try {
      return Intl.DateTimeFormat().resolvedOptions().timeZone || 'Asia/Shanghai'
    } catch {
      return 'Asia/Shanghai'
    }
  })
  const [autoPos, setAutoPos] = useState('all')
  const [autoSource, setAutoSource] = useState('all')
  const [autoDifficulty, setAutoDifficulty] = useState('all')
  const [autoExcludeStudied, setAutoExcludeStudied] = useState(true)
  const [words, setWords] = useState<Word[]>([])
  const [wordTotal, setWordTotal] = useState(0)
  const [wordPage, setWordPage] = useState(1)
  const wordPageSize = 24
  const [wordSearch, setWordSearch] = useState('')
  const [wordPos, setWordPos] = useState('all')
  const [wordSource, setWordSource] = useState('all')
  const [wordDifficulty, setWordDifficulty] = useState('all')
  const [wordSort, setWordSort] = useState<'id_asc' | 'id_desc' | 'word_asc'>('id_asc')
  const [posOptions, setPosOptions] = useState<string[]>([])
  const [sourceOptions, setSourceOptions] = useState<string[]>([])
  const [difficultyOptions, setDifficultyOptions] = useState<string[]>([])
  const [presets, setPresets] = useState<WordBankPreset[]>([])
  const [pullPreset, setPullPreset] = useState('cet4')
  const [pullCustomUrl, setPullCustomUrl] = useState('')
  const [pullSource, setPullSource] = useState('')
  const [pullDifficulty, setPullDifficulty] = useState('')
  const [pullLimit, setPullLimit] = useState(300)
  const [pullMode, setPullMode] = useState<'skip' | 'overwrite'>('skip')
  const [pulling, setPulling] = useState(false)
  const [autoTagging, setAutoTagging] = useState(false)
  const [calibrating, setCalibrating] = useState(false)
  const [wordsLoading, setWordsLoading] = useState(false)
  const [assignTitle, setAssignTitle] = useState('')
  const [assignDue, setAssignDue] = useState('')
  const [assignStudentIds, setAssignStudentIds] = useState<number[]>([])
  const [excludeStudied, setExcludeStudied] = useState(true)
  const [batchCount, setBatchCount] = useState(20)
  const [batchLoading, setBatchLoading] = useState(false)
  const [selectedWordsMap, setSelectedWordsMap] = useState<Record<number, Word>>({})
  const assignWordIds = Object.keys(selectedWordsMap).map(Number)
  const [importFormat, setImportFormat] = useState<'csv' | 'json'>('csv')
  const [importMode, setImportMode] = useState<'skip' | 'overwrite'>('skip')
  const [importText, setImportText] = useState('')
  const [importResult, setImportResult] = useState<ImportResult | null>(null)
  const [msg, setMsg] = useState('')
  const [err, setErr] = useState('')

  const loadStudents = async () => {
    const res = await apiRequest<StudentProgress[]>('/api/teacher/students')
    if (res.ok && res.data) setStudents(res.data)
  }

  const loadInvites = async () => {
    const res = await apiRequest<InviteCodeItem[]>('/api/teacher/invites')
    if (res.ok && res.data) setInvites(res.data)
  }

  const loadAssignments = async () => {
    const res = await apiRequest<AssignmentSummary[]>('/api/teacher/assignments')
    if (res.ok && res.data) setAssignments(res.data)
  }

  const loadAutoTasks = async () => {
    const res = await apiRequest<AutoDailyTaskItem[]>('/api/teacher/auto-tasks')
    if (res.ok && res.data) setAutoTasks(res.data)
  }

  const loadPOS = async () => {
    const res = await apiRequest<WordTagsResult>('/api/words/tags')
    if (res.ok && res.data) {
      setPosOptions(res.data.pos)
      setSourceOptions(res.data.sources)
      setDifficultyOptions(res.data.difficulties)
    }
  }

  const loadPresets = async () => {
    const res = await apiRequest<WordBankPreset[]>('/api/teacher/words/presets')
    if (res.ok && res.data) setPresets(res.data)
  }

  const loadWords = async (opts?: {
    kw?: string
    pos?: string
    source?: string
    difficulty?: string
    sort?: string
    page?: number
    studentIds?: number[]
    exclude?: boolean
  }) => {
    const kw = opts?.kw ?? wordSearch
    const pos = opts?.pos ?? wordPos
    const source = opts?.source ?? wordSource
    const difficulty = opts?.difficulty ?? wordDifficulty
    const sort = opts?.sort ?? wordSort
    const page = opts?.page ?? wordPage
    const studentIds = opts?.studentIds ?? assignStudentIds
    const exclude = opts?.exclude ?? excludeStudied
    setWordsLoading(true)
    const params = new URLSearchParams({
      q: kw,
      pos,
      source,
      difficulty,
      sort,
      page: String(page),
      page_size: String(wordPageSize),
    })
    if (exclude && studentIds.length > 0) {
      params.set('exclude_studied_by', studentIds.join(','))
    }
    const res = await apiRequest<WordListResult>(`/api/words?${params.toString()}`)
    if (res.ok && res.data) {
      setWords(res.data.items)
      setWordTotal(res.data.total)
      setWordPage(res.data.page)
    }
    setWordsLoading(false)
  }

  useEffect(() => {
    void loadStudents()
    void loadInvites()
    void loadAssignments()
    void loadAutoTasks()
    void loadPOS()
    void loadPresets()
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  useEffect(() => {
    void loadWords({ page: 1, studentIds: assignStudentIds, exclude: excludeStudied })
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [assignStudentIds, excludeStudied])

  const openStudentDetail = async (id: number) => {
    const res = await apiRequest<StudentDetail>(`/api/teacher/students/${id}`)
    if (res.ok && res.data) {
      setSelectedStudent(res.data)
      setDetailTab('studied')
      setStudiedFilter('all')
    }
  }

  const handleGenerateInvites = async () => {
    setErr('')
    setMsg('')
    const res = await apiRequest<InviteCodeItem[]>('/api/teacher/invites', {
      method: 'POST',
      body: JSON.stringify({ count: inviteCount }),
    })
    if (res.ok && res.data) {
      setMsg(`已批量生成 ${res.data.length} 个邀请码（12 小时有效，用完即失效）`)
      void loadInvites()
    } else {
      setErr(res.error || '生成失败')
    }
  }

  const copyCode = async (code: string) => {
    await navigator.clipboard.writeText(code).catch(() => undefined)
    setMsg(`已复制邀请码：${code}`)
  }

  const handleImportText = async () => {
    setErr('')
    setMsg('')
    setImportResult(null)
    if (!importText.trim()) {
      setErr('请先输入待导入的内容')
      return
    }
    const res = await apiRequest<ImportResult>(
      `/api/teacher/words/import?format=${importFormat}&mode=${importMode}`,
      {
        method: 'POST',
        headers: { 'Content-Type': importFormat === 'json' ? 'application/json' : 'text/plain' },
        body: importText,
      },
    )
    if (res.ok && res.data) {
      setImportResult(res.data)
      setMsg(`导入完成：新增 ${res.data.inserted}，更新 ${res.data.updated}，拒收 ${res.data.rejected.length}`)
      void loadPOS()
      void loadWords({ page: 1 })
    } else {
      setErr(res.error || '导入失败')
    }
  }

  const handlePullWordBank = async () => {
    setErr('')
    setMsg('')
    setImportResult(null)
    setPulling(true)
    const isCustom = pullPreset === 'custom'
    const res = await apiRequest<ImportResult>('/api/teacher/words/pull', {
      method: 'POST',
      body: JSON.stringify({
        preset_key: isCustom ? '' : pullPreset,
        url: isCustom ? pullCustomUrl : '',
        source: pullSource,
        difficulty: pullDifficulty,
        mode: pullMode,
        limit: pullLimit,
      }),
    })
    setPulling(false)
    if (res.ok && res.data) {
      setImportResult(res.data)
      setMsg(`网络词库拉取完成：新增 ${res.data.inserted}，更新 ${res.data.updated}，跳过/拒收 ${res.data.rejected.length}`)
      void loadPOS()
      void loadWords({ page: 1 })
    } else {
      setErr(res.error || '拉取词库失败')
    }
  }

  const handleAutoTag = async () => {
    setErr('')
    setMsg('')
    setAutoTagging(true)
    const res = await apiRequest<{ updated: number }>('/api/teacher/words/auto-tag', { method: 'POST' })
    setAutoTagging(false)
    if (res.ok && res.data) {
      setMsg(`已自动为 ${res.data.updated} 个缺失标签的单词标注来源 (from) 与难度`)
      void loadPOS()
      void loadWords({ page: 1 })
    } else {
      setErr(res.error || '自动标注失败')
    }
  }

  const handleCalibrateDifficulty = async () => {
    setErr('')
    setMsg('')
    setCalibrating(true)
    const res = await apiRequest<{ total: number; matched_freq: number; updated: number }>(
      '/api/teacher/words/calibrate-difficulty',
      { method: 'POST' },
    )
    setCalibrating(false)
    if (res.ok && res.data) {
      setMsg(
        `词频精准校准完成：共扫描 ${res.data.total} 词，命中 Google 10k 高频词表 ${res.data.matched_freq} 词，更新难度 ${res.data.updated} 词`,
      )
      void loadPOS()
      void loadWords({ page: 1 })
    } else {
      setErr(res.error || '精准校准失败')
    }
  }

  const handleImportFile = async (file: File | undefined) => {
    if (!file) return
    setErr('')
    setMsg('')
    setImportResult(null)
    const fd = new FormData()
    fd.append('file', file)
    fd.append('mode', importMode)
    const res = await apiRequest<ImportResult>(`/api/teacher/words/import?format=auto&mode=${importMode}`, {
      method: 'POST',
      body: fd,
    })
    if (res.ok && res.data) {
      setImportResult(res.data)
      setMsg(`文件导入完成：新增 ${res.data.inserted}，更新 ${res.data.updated}，拒收 ${res.data.rejected.length}`)
      void loadPOS()
      void loadWords({ page: 1 })
    } else {
      setErr(res.error || '文件导入失败')
    }
  }

  const toggleId = (list: number[], id: number, setter: (v: number[]) => void) => {
    setter(list.includes(id) ? list.filter((x) => x !== id) : [...list, id])
  }

  const toggleWord = (w: Word) => {
    setSelectedWordsMap((prev) => {
      if (prev[w.id]) {
        const next = { ...prev }
        delete next[w.id]
        return next
      }
      return { ...prev, [w.id]: w }
    })
  }

  const removeSelectedWord = (id: number) => {
    setSelectedWordsMap((prev) => {
      const next = { ...prev }
      delete next[id]
      return next
    })
  }

  const selectPageWords = () => {
    setSelectedWordsMap((prev) => {
      const next = { ...prev }
      for (const w of words) next[w.id] = w
      return next
    })
  }

  const deselectPageWords = () => {
    setSelectedWordsMap((prev) => {
      const next = { ...prev }
      for (const w of words) delete next[w.id]
      return next
    })
  }

  const formatDateOffset = (days: number) => {
    const d = new Date()
    d.setDate(d.getDate() + days)
    const y = d.getFullYear()
    const m = String(d.getMonth() + 1).padStart(2, '0')
    const day = String(d.getDate()).padStart(2, '0')
    return `${y}-${m}-${day}`
  }

  const selectFirstNWords = async (rawCount: number) => {
    const count = Math.max(1, Math.min(200, Math.floor(rawCount || 0)))
    if (!count) return
    setBatchLoading(true)
    const params = new URLSearchParams({
      q: wordSearch,
      pos: wordPos,
      source: wordSource,
      difficulty: wordDifficulty,
      sort: wordSort,
      page: '1',
      page_size: String(count),
    })
    if (excludeStudied && assignStudentIds.length > 0) {
      params.set('exclude_studied_by', assignStudentIds.join(','))
    }
    const res = await apiRequest<WordListResult>(`/api/words?${params.toString()}`)
    if (res.ok && res.data) {
      setSelectedWordsMap((prev) => {
        const next = { ...prev }
        for (const w of res.data!.items) next[w.id] = w
        return next
      })
      setMsg(`已批量选中前 ${res.data.items.length} 个符合条件的单词`)
    }
    setBatchLoading(false)
  }

  const randomPickFromBank = async (rawCount: number) => {
    const count = Math.max(1, Math.min(200, Math.floor(rawCount || 0)))
    if (!count) return
    setBatchLoading(true)
    const params = new URLSearchParams({
      q: wordSearch,
      pos: wordPos,
      source: wordSource,
      difficulty: wordDifficulty,
      sort: 'random',
      page: '1',
      page_size: String(count),
    })
    if (excludeStudied && assignStudentIds.length > 0) {
      params.set('exclude_studied_by', assignStudentIds.join(','))
    }
    const res = await apiRequest<WordListResult>(`/api/words?${params.toString()}`)
    if (res.ok && res.data) {
      setSelectedWordsMap((prev) => {
        const next = { ...prev }
        for (const w of res.data!.items) next[w.id] = w
        return next
      })
      setMsg(`已从全库随机抽取 ${res.data.items.length} 个符合条件的单词`)
    }
    setBatchLoading(false)
  }

  const handleCreateAutoDailyTasks = async () => {
    setErr('')
    setMsg('')
    if (!assignStudentIds.length) {
      setErr('请先在上方选择至少一名学生')
      return
    }
    const res = await apiRequest<AutoDailyTaskItem[]>('/api/teacher/auto-tasks', {
      method: 'POST',
      body: JSON.stringify({
        student_ids: assignStudentIds,
        title_prefix: autoTitlePrefix,
        word_count: autoWordCount,
        pos: autoPos === 'all' ? '' : autoPos,
        source: autoSource === 'all' ? '' : autoSource,
        difficulty: autoDifficulty === 'all' ? '' : autoDifficulty,
        exclude_studied: autoExcludeStudied,
        timezone: autoTimezone,
      }),
    })
    if (res.ok && res.data) {
      setMsg(`已为 ${res.data.length} 名学生启用自动每日任务（今日任务已同步生成）`)
      void loadAutoTasks()
      void loadAssignments()
    } else {
      setErr(res.error || '创建自动每日任务失败')
    }
  }

  const toggleAutoTask = async (item: AutoDailyTaskItem) => {
    const res = await apiRequest(`/api/teacher/auto-tasks/${item.id}`, {
      method: 'PATCH',
      body: JSON.stringify({ is_active: !item.is_active }),
    })
    if (res.ok) {
      void loadAutoTasks()
    }
  }

  const deleteAutoTask = async (id: number) => {
    const res = await apiRequest(`/api/teacher/auto-tasks/${id}`, { method: 'DELETE' })
    if (res.ok) {
      setAutoTasks((prev) => prev.filter((it) => it.id !== id))
    }
  }

  const startEditAssignment = (a: AssignmentSummary) => {
    setEditingAssignmentId(a.id)
    setEditAssignTitle(a.title)
    setEditAssignDue(a.due_date || '')
  }

  const openAssignmentProgress = async (id: number) => {
    const res = await apiRequest<AssignmentProgressDetail>(`/api/teacher/assignments/${id}/progress`)
    if (res.ok && res.data) {
      setSelectedAssignDetail(res.data)
    } else {
      setErr(res.error || '获取任务进度失败')
    }
  }

  const saveEditAssignment = async (id: number) => {
    setErr('')
    setMsg('')
    const res = await apiRequest(`/api/teacher/assignments/${id}`, {
      method: 'PATCH',
      body: JSON.stringify({ title: editAssignTitle, due_date: editAssignDue }),
    })
    if (res.ok) {
      setMsg('任务已更新')
      setEditingAssignmentId(null)
      void loadAssignments()
    } else {
      setErr(res.error || '更新任务失败')
    }
  }

  const deleteAssignment = async (id: number) => {
    if (!window.confirm('确定删除该任务吗？学生端任务列表也会同步移除。')) return
    setErr('')
    setMsg('')
    const res = await apiRequest(`/api/teacher/assignments/${id}`, { method: 'DELETE' })
    if (res.ok) {
      setMsg('任务已删除')
      setAssignments((prev) => prev.filter((a) => a.id !== id))
    } else {
      setErr(res.error || '删除任务失败')
    }
  }

  const handleCreateAssignment = async () => {
    setErr('')
    setMsg('')
    const res = await apiRequest<AssignmentSummary[]>('/api/teacher/assignments', {
      method: 'POST',
      body: JSON.stringify({
        title: assignTitle,
        due_date: assignDue,
        student_ids: assignStudentIds,
        word_ids: assignWordIds,
      }),
    })
    if (res.ok && res.data) {
      setMsg(`成功下发 ${res.data.length} 条背诵任务`)
      setAssignTitle('')
      setSelectedWordsMap({})
      void loadAssignments()
    } else {
      setErr(res.error || '创建任务失败')
    }
  }

  const totalWordPages = Math.max(1, Math.ceil(wordTotal / wordPageSize))
  const allPageSelected = words.length > 0 && words.every((w) => !!selectedWordsMap[w.id])
  const selectedWordsList = Object.values(selectedWordsMap)

  return (
    <div>
      <div className="page-header">
        <div>
          <h1 className="page-title">老师工作台</h1>
          <p className="page-subtitle">查看学生背诵情况、导入词库、分配任务与批量生成邀请码</p>
        </div>
      </div>

      <div className="tabs">
        <button
          className={`tab-btn ${tab === 'students' ? 'active' : ''}`}
          onClick={() => {
            setTab('students')
            setMsg('')
            setErr('')
          }}
        >
          <Users size={14} />
          学生情况
        </button>
        <button
          className={`tab-btn ${tab === 'import' ? 'active' : ''}`}
          onClick={() => {
            setTab('import')
            setMsg('')
            setErr('')
          }}
        >
          <Upload size={14} />
          导入单词
        </button>
        <button
          className={`tab-btn ${tab === 'assign' ? 'active' : ''}`}
          onClick={() => {
            setTab('assign')
            setMsg('')
            setErr('')
          }}
        >
          <Send size={14} />
          分配背诵任务
        </button>
        <button
          className={`tab-btn ${tab === 'invites' ? 'active' : ''}`}
          onClick={() => {
            setTab('invites')
            setMsg('')
            setErr('')
          }}
        >
          <KeyRound size={14} />
          邀请码管理
        </button>
        <button
          className={`tab-btn ${tab === 'notify' ? 'active' : ''}`}
          onClick={() => {
            setTab('notify')
            setMsg('')
            setErr('')
          }}
        >
          <Bell size={14} />
          通知 Bot
        </button>
      </div>

      {err && <div className="alert alert-error">{err}</div>}
      {msg && <div className="alert alert-success">{msg}</div>}

      {tab === 'students' && (
        <div className="grid-2" style={{ gridTemplateColumns: selectedStudent ? '1.2fr 1fr' : '1fr' }}>
          <div className="card">
            <h3 style={{ margin: '0 0 14px', fontSize: 16 }}>学生背诵概览</h3>
            {!students.length ? (
              <div className="empty-state">暂无学生账号，请先在「邀请码管理」生成邀请码发给学生注册</div>
            ) : (
              <div className="table-wrap">
                <table>
                  <thead>
                    <tr>
                      <th>学生</th>
                      <th>轮数</th>
                      <th>对 / 错</th>
                      <th>错词数</th>
                      <th>操作</th>
                    </tr>
                  </thead>
                  <tbody>
                    {students.map((s) => (
                      <tr key={s.id}>
                        <td>
                          <div style={{ fontWeight: 600 }}>{s.name}</div>
                          <div style={{ fontSize: 12, color: 'var(--text-muted)' }}>@{s.username}</div>
                        </td>
                        <td>{s.session_count}</td>
                        <td>
                          <span className="badge badge-green">{s.total_correct}</span>{' '}
                          <span className="badge badge-red">{s.total_wrong}</span>
                        </td>
                        <td>{s.mistake_count}</td>
                        <td>
                          <button className="btn btn-outline btn-sm" onClick={() => openStudentDetail(s.id)}>
                            查看详情
                          </button>
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            )}
          </div>

          {selectedStudent && (() => {
            const studiedAll = selectedStudent.studied_words || []
            const filteredStudied = studiedAll.filter((w) => {
              if (studiedFilter === 'wrong') return w.mistake_times > 0 || !w.last_result
              if (studiedFilter === 'learning') return w.stage === 'learning'
              if (studiedFilter === 'reviewing') return w.stage === 'reviewing'
              if (studiedFilter === 'mastered') return w.stage === 'mastered'
              return true
            })
            const wrongTotal = studiedAll.filter((w) => w.mistake_times > 0 || !w.last_result).length
            return (
              <div className="card">
                <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 12 }}>
                  <div>
                    <h3 style={{ margin: 0, fontSize: 16 }}>
                      {selectedStudent.name} (@{selectedStudent.username})
                    </h3>
                    <div style={{ fontSize: 12, color: 'var(--text-muted)', marginTop: 2 }}>
                      已背 {studiedAll.length} 词 · 错词 {selectedStudent.mistakes.length} 个 · {selectedStudent.records.length} 轮记录
                    </div>
                  </div>
                  <button className="btn btn-outline btn-sm" onClick={() => setSelectedStudent(null)}>
                    关闭
                  </button>
                </div>

                <div className="tabs" style={{ marginBottom: 12 }}>
                  <button
                    className={`tab-btn ${detailTab === 'studied' ? 'active' : ''}`}
                    onClick={() => setDetailTab('studied')}
                  >
                    已背单词 ({studiedAll.length})
                  </button>
                  <button
                    className={`tab-btn ${detailTab === 'mistakes' ? 'active' : ''}`}
                    onClick={() => setDetailTab('mistakes')}
                  >
                    高频错词 ({selectedStudent.mistakes.length})
                  </button>
                  <button
                    className={`tab-btn ${detailTab === 'records' ? 'active' : ''}`}
                    onClick={() => setDetailTab('records')}
                  >
                    近期记录 ({selectedStudent.records.length})
                  </button>
                </div>

                {detailTab === 'studied' && (
                  <div>
                    <div style={{ display: 'flex', flexWrap: 'wrap', gap: 6, marginBottom: 10 }}>
                      {(
                        [
                          ['all', `全部 (${studiedAll.length})`],
                          ['wrong', `答错过 (${wrongTotal})`],
                          ['learning', '学习中'],
                          ['reviewing', '巩固中'],
                          ['mastered', '已掌握'],
                        ] as const
                      ).map(([key, label]) => (
                        <button
                          key={key}
                          type="button"
                          className={`btn btn-sm ${studiedFilter === key ? 'btn-primary' : 'btn-outline'}`}
                          onClick={() => setStudiedFilter(key)}
                        >
                          {label}
                        </button>
                      ))}
                    </div>

                    {!filteredStudied.length ? (
                      <div className="empty-state" style={{ padding: '20px 10px' }}>该筛选下暂无单词</div>
                    ) : (
                      <div className="table-wrap" style={{ maxHeight: 380, overflowY: 'auto' }}>
                        <table>
                          <thead>
                            <tr>
                              <th>单词 / 释义</th>
                              <th>最近结果</th>
                              <th>阶段</th>
                              <th>错次</th>
                            </tr>
                          </thead>
                          <tbody>
                            {filteredStudied.map((w) => (
                              <tr key={w.wid}>
                                <td>
                                  <div style={{ display: 'flex', alignItems: 'center', gap: 6 }}>
                                    <span style={{ fontWeight: 600 }}>{w.word}</span>
                                    {w.pos && <span className="badge badge-blue" style={{ padding: '1px 5px', fontSize: 10.5 }}>{w.pos}</span>}
                                  </div>
                                  <div style={{ fontSize: 12, color: 'var(--text-muted)' }}>{w.trans}</div>
                                </td>
                                <td>
                                  {w.last_result ? (
                                    <span className="badge badge-green">对</span>
                                  ) : (
                                    <span className="badge badge-red">错</span>
                                  )}
                                </td>
                                <td>
                                  {w.stage === 'mastered' && <span className="badge badge-green">已掌握</span>}
                                  {w.stage === 'reviewing' && <span className="badge badge-blue">巩固中</span>}
                                  {w.stage === 'learning' && <span className="badge badge-red">学习中</span>}
                                </td>
                                <td>
                                  {w.mistake_times > 0 ? (
                                    <span className="badge badge-red">{w.mistake_times} 次</span>
                                  ) : (
                                    <span style={{ fontSize: 12, color: 'var(--text-muted)' }}>0</span>
                                  )}
                                </td>
                              </tr>
                            ))}
                          </tbody>
                        </table>
                      </div>
                    )}
                  </div>
                )}

                {detailTab === 'mistakes' && (
                  !selectedStudent.mistakes.length ? (
                    <div className="empty-state" style={{ padding: '20px 10px' }}>暂无错词</div>
                  ) : (
                    <div style={{ display: 'flex', flexDirection: 'column', gap: 6, maxHeight: 380, overflowY: 'auto' }}>
                      {selectedStudent.mistakes.map((m) => (
                        <div
                          key={m.wid}
                          style={{
                            display: 'flex',
                            justifyContent: 'space-between',
                            alignItems: 'center',
                            gap: 8,
                            fontSize: 13,
                            padding: '8px 10px',
                            borderRadius: 8,
                            background: 'var(--surface-subtle)',
                          }}
                        >
                          <div style={{ minWidth: 0 }}>
                            <strong>{m.word}</strong>{' '}
                            {m.pos && <span className="badge badge-blue" style={{ padding: '1px 5px', fontSize: 10.5 }}>{m.pos}</span>}
                            <div style={{ fontSize: 12, color: 'var(--text-muted)' }}>{m.trans}</div>
                          </div>
                          <span className="badge badge-red">{m.times} 次</span>
                        </div>
                      ))}
                    </div>
                  )
                )}

                {detailTab === 'records' && (
                  !selectedStudent.records.length ? (
                    <div className="empty-state" style={{ padding: '20px 10px' }}>暂无记录</div>
                  ) : (
                    <div className="table-wrap" style={{ maxHeight: 380, overflowY: 'auto' }}>
                      <table>
                        <thead>
                          <tr>
                            <th>范围</th>
                            <th>对 / 错</th>
                            <th>时间</th>
                          </tr>
                        </thead>
                        <tbody>
                          {selectedStudent.records.map((r) => (
                            <tr key={r.id}>
                              <td>{r.range}</td>
                              <td>
                                <span className="badge badge-green">{r.cc}</span>{' '}
                                <span className="badge badge-red">{r.ic}</span>
                              </td>
                              <td style={{ fontSize: 11.5, color: 'var(--text-muted)', whiteSpace: 'nowrap' }}>
                                {new Date(r.created_at).toLocaleString()}
                              </td>
                            </tr>
                          ))}
                        </tbody>
                      </table>
                    </div>
                  )
                )}
              </div>
            )
          })()}
        </div>
      )}

      {tab === 'import' && (
        <div style={{ display: 'flex', flexDirection: 'column', gap: 18 }}>
          <div className="card">
            <div style={{ display: 'flex', flexWrap: 'wrap', alignItems: 'center', justifyContent: 'space-between', gap: 8, marginBottom: 8 }}>
              <h3 style={{ margin: 0, fontSize: 16, display: 'flex', alignItems: 'center', gap: 8 }}>
                <CloudDownload size={18} color="var(--primary)" />
                从网络拉取词库 & 自动标注标签
              </h3>
              <div style={{ display: 'flex', gap: 8, flexWrap: 'wrap' }}>
                <button
                  type="button"
                  className="btn btn-outline btn-sm"
                  disabled={autoTagging}
                  onClick={() => void handleAutoTag()}
                >
                  <Sparkles size={14} />
                  {autoTagging ? '标注中...' : '补全缺失标签'}
                </button>
                <button
                  type="button"
                  className="btn btn-primary btn-sm"
                  disabled={calibrating}
                  onClick={() => void handleCalibrateDifficulty()}
                  title="拉取 Google 10k 真实英语词频表，按词频排名精准重算全库难度"
                >
                  <Sparkles size={14} />
                  {calibrating ? '校准中...' : '按词频精准校准难度'}
                </button>
              </div>
            </div>
            <p style={{ margin: '0 0 14px', fontSize: 13, color: 'var(--text-muted)' }}>
              内置初中、高中、CET-4、CET-6、考研、TOEFL、SAT 开源词库，也可粘贴自定义 JSON / CSV 链接，拉取时自动标注 <strong>来源 (from)</strong> 与 <strong>难度</strong> 标签。
            </p>
            <div className="toolbar" style={{ marginBottom: 10 }}>
              <select
                className="select"
                style={{ width: 'auto', minWidth: 210 }}
                value={pullPreset}
                onChange={(e) => {
                  const val = e.target.value
                  setPullPreset(val)
                  const p = presets.find((x) => x.key === val)
                  if (p) {
                    setPullSource(p.source)
                    setPullDifficulty(p.difficulty)
                  } else {
                    setPullSource('')
                    setPullDifficulty('')
                  }
                }}
              >
                {presets.map((p) => (
                  <option key={p.key} value={p.key}>
                    {p.name}（{p.difficulty}）
                  </option>
                ))}
                <option value="custom">自定义网络 URL...</option>
              </select>
              {pullPreset === 'custom' && (
                <input
                  className="input mono"
                  style={{ minWidth: 260, flex: 1 }}
                  placeholder="https://raw.githubusercontent.com/.../words.json"
                  value={pullCustomUrl}
                  onChange={(e) => setPullCustomUrl(e.target.value)}
                />
              )}
              <input
                className="input"
                style={{ width: 130 }}
                placeholder="来源 tag（自动）"
                value={pullSource}
                onChange={(e) => setPullSource(e.target.value)}
              />
              <select
                className="select"
                style={{ width: 'auto' }}
                value={pullDifficulty}
                onChange={(e) => setPullDifficulty(e.target.value)}
              >
                <option value="">难度：自动识别</option>
                <option value="简单">简单</option>
                <option value="中等">中等</option>
                <option value="较难">较难</option>
                <option value="困难">困难</option>
              </select>
              <input
                type="number"
                min={10}
                max={50000}
                className="input"
                style={{ width: 105 }}
                value={pullLimit}
                onChange={(e) => setPullLimit(Math.max(10, Math.min(50000, Number(e.target.value) || 300)))}
                title="最多拉取词数（10–50000）"
              />
              <select
                className="select"
                style={{ width: 'auto' }}
                value={pullMode}
                onChange={(e) => setPullMode(e.target.value as 'skip' | 'overwrite')}
              >
                <option value="skip">重复跳过</option>
                <option value="overwrite">重复覆盖</option>
              </select>
              <button
                type="button"
                className="btn btn-primary"
                disabled={pulling || (pullPreset === 'custom' && !pullCustomUrl.trim())}
                onClick={() => void handlePullWordBank()}
              >
                <CloudDownload size={15} />
                {pulling ? '拉取中...' : '拉取并导入'}
              </button>
            </div>
            <div style={{ fontSize: 12, color: 'var(--text-muted)', lineHeight: 1.55 }}>
              难度说明：支持 <strong>Google 10k 真实词频表精准校准</strong>（Top 1500 → 简单、1501–4000 → 中等、4001–8000 → 较难、低频词 → 困难/回退考纲）；拉取覆盖重复词时自动保留更低难度。未校准前按词库来源映射（简单：小学/初中；中等：高中/CET-4；较难：CET-6/考研/TOEFL/IELTS；困难：SAT/GRE），未知来源按词形复杂度评分。
            </div>
          </div>

          <div className="card">
          <div style={{ display: 'flex', flexWrap: 'wrap', alignItems: 'center', justifyContent: 'space-between', gap: 8, marginBottom: 8 }}>
            <h3 style={{ margin: 0, fontSize: 16 }}>批量导入单词</h3>
            <span className="badge badge-gray mono">POST /api/teacher/words/import</span>
          </div>
          <p style={{ margin: '0 0 16px', fontSize: 13, color: 'var(--text-muted)' }}>
            释义必须包含带空格的词性标注（如 <code className="mono">n. </code>、<code className="mono">v. </code>、
            <code className="mono">adj. </code>、<code className="mono">adv. </code>、<code className="mono">prep. </code>），否则自动拒收。
          </p>

          <div className="toolbar">
            <select className="select" style={{ width: 'auto' }} value={importFormat} onChange={(e) => setImportFormat(e.target.value as 'csv' | 'json')}>
              <option value="csv">CSV（word,trans）</option>
              <option value="json">JSON（&#123;&quot;word&quot;: &quot;trans&quot;&#125;）</option>
            </select>
            <select className="select" style={{ width: 'auto' }} value={importMode} onChange={(e) => setImportMode(e.target.value as 'skip' | 'overwrite')}>
              <option value="skip">重复单词跳过</option>
              <option value="overwrite">重复单词覆盖释义</option>
            </select>
            <label className="btn btn-outline" style={{ cursor: 'pointer' }}>
              选择 .csv / .json 文件
              <input
                type="file"
                accept=".csv,.txt,.json"
                style={{ display: 'none' }}
                onChange={(e) => void handleImportFile(e.target.files?.[0])}
              />
            </label>
          </div>

          <textarea
            className="textarea"
            value={importText}
            onChange={(e) => setImportText(e.target.value)}
            placeholder={
              importFormat === 'csv'
                ? 'word,trans\napple,n. 苹果\nabandon,v. 放弃；抛弃'
                : '{\n  "apple": "n. 苹果",\n  "abandon": "v. 放弃；抛弃"\n}'
            }
          />
          <div style={{ marginTop: 12 }}>
            <button className="btn btn-primary" onClick={handleImportText}>
              <Upload size={15} />
              提交导入
            </button>
          </div>

          {importResult && importResult.rejected.length > 0 && (
            <div style={{ marginTop: 18 }}>
              <h4 style={{ margin: '0 0 8px', fontSize: 14, color: 'var(--danger)' }}>
                未收录条目（{importResult.rejected.length}）
              </h4>
              <div className="table-wrap">
                <table>
                  <thead>
                    <tr>
                      <th>单词</th>
                      <th>释义</th>
                      <th>原因</th>
                    </tr>
                  </thead>
                  <tbody>
                    {importResult.rejected.map((r, i) => (
                      <tr key={i}>
                        <td>{r.word}</td>
                        <td>{r.trans || '-'}</td>
                        <td style={{ color: 'var(--danger)', fontSize: 13 }}>{r.reason}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            </div>
          )}
          </div>
        </div>
      )}

      {tab === 'assign' && (
        <div style={{ display: 'flex', flexDirection: 'column', gap: 18 }}>
          <div className="card">
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', flexWrap: 'wrap', gap: 10, marginBottom: 16 }}>
              <div>
                <h3 style={{ margin: 0, fontSize: 17 }}>新建背诵任务</h3>
                <div style={{ fontSize: 12.5, color: 'var(--text-muted)', marginTop: 2 }}>
                  支持按关键词、词性筛选与翻页多选，跨页切换会保留已选单词
                </div>
              </div>
              <button
                className="btn btn-primary"
                onClick={handleCreateAssignment}
                disabled={!assignTitle.trim() || !assignStudentIds.length || !assignWordIds.length}
              >
                <Send size={15} />
                下发任务（{assignStudentIds.length} 人 · {assignWordIds.length} 词）
              </button>
            </div>

            <div className="grid-2" style={{ marginBottom: 14 }}>
              <div className="field" style={{ marginBottom: 0 }}>
                <label>任务标题</label>
                <input
                  className="input"
                  value={assignTitle}
                  onChange={(e) => setAssignTitle(e.target.value)}
                  placeholder="例如：第一周高频动词打卡"
                />
              </div>
              <div className="field" style={{ marginBottom: 0 }}>
                <label>截止日期（可选，支持快捷选择或日历勾选）</label>
                <div style={{ display: 'flex', gap: 8, alignItems: 'center', flexWrap: 'wrap' }}>
                  <input
                    className="input"
                    type="date"
                    style={{ width: 170 }}
                    value={assignDue}
                    onChange={(e) => setAssignDue(e.target.value)}
                  />
                  {[
                    { label: '今天', days: 0 },
                    { label: '明天', days: 1 },
                    { label: '3天后', days: 3 },
                    { label: '一周后', days: 7 },
                    { label: '两周后', days: 14 },
                  ].map((opt) => {
                    const target = formatDateOffset(opt.days)
                    const active = assignDue === target
                    return (
                      <button
                        key={opt.days}
                        type="button"
                        className={`btn btn-sm ${active ? 'btn-primary' : 'btn-outline'}`}
                        onClick={() => setAssignDue(target)}
                      >
                        {opt.label}
                      </button>
                    )
                  })}
                  {assignDue && (
                    <button
                      type="button"
                      className="btn btn-outline btn-sm"
                      onClick={() => setAssignDue('')}
                    >
                      不限
                    </button>
                  )}
                </div>
              </div>
            </div>

            <div className="field">
              <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 6 }}>
                <label style={{ margin: 0 }}>选择学生（已选 {assignStudentIds.length} / {students.length} 人）</label>
                {students.length > 0 && (
                  <div style={{ display: 'flex', gap: 6 }}>
                    <button
                      type="button"
                      className="btn btn-outline btn-sm"
                      onClick={() => setAssignStudentIds(students.map((s) => s.id))}
                    >
                      全选学生
                    </button>
                    {assignStudentIds.length > 0 && (
                      <button
                        type="button"
                        className="btn btn-outline btn-sm"
                        onClick={() => setAssignStudentIds([])}
                      >
                        清空
                      </button>
                    )}
                  </div>
                )}
              </div>
              <div style={{ display: 'flex', flexWrap: 'wrap', gap: 8 }}>
                {students.map((s) => {
                  const active = assignStudentIds.includes(s.id)
                  return (
                    <button
                      key={s.id}
                      type="button"
                      className={`btn btn-sm ${active ? 'btn-primary' : 'btn-outline'}`}
                      onClick={() => toggleId(assignStudentIds, s.id, setAssignStudentIds)}
                    >
                      {active && <Check size={13} />}
                      {s.name}
                    </button>
                  )
                })}
                {!students.length && <span style={{ fontSize: 13, color: 'var(--text-muted)' }}>暂无学生</span>}
              </div>
            </div>

            <div className="field" style={{ marginBottom: 0 }}>
              <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', flexWrap: 'wrap', gap: 8, marginBottom: 8 }}>
                <label style={{ margin: 0 }}>
                  选择单词（已选 <strong>{assignWordIds.length}</strong> 词 · 词库共 {wordTotal} 词）
                </label>
                <div style={{ display: 'flex', gap: 6, flexWrap: 'wrap', alignItems: 'center' }}>
                  <div style={{ display: 'inline-flex', alignItems: 'center', gap: 4 }}>
                    <input
                      type="number"
                      min={1}
                      max={200}
                      className="input"
                      style={{ width: 72, padding: '5px 8px', fontSize: 13 }}
                      value={batchCount}
                      onChange={(e) => setBatchCount(Math.max(1, Math.min(200, Number(e.target.value) || 1)))}
                      title="输入要批量选中的词数（1-200）"
                    />
                    <button
                      type="button"
                      className="btn btn-primary btn-sm"
                      onClick={() => void selectFirstNWords(batchCount)}
                      disabled={batchLoading || !wordTotal}
                    >
                      {batchLoading ? '选择中...' : `选前 ${batchCount} 词`}
                    </button>
                    <button
                      type="button"
                      className="btn btn-outline btn-sm"
                      onClick={() => void randomPickFromBank(batchCount)}
                      disabled={batchLoading || !wordTotal}
                      title="从整个筛选后的词库中随机抽取 N 个词"
                    >
                      <Shuffle size={13} />
                      全库随机抽 {batchCount} 词
                    </button>
                  </div>
                  <button
                    type="button"
                    className="btn btn-outline btn-sm"
                    onClick={allPageSelected ? deselectPageWords : selectPageWords}
                    disabled={!words.length}
                  >
                    {allPageSelected ? '取消本页' : '全选本页'}
                  </button>
                  {assignWordIds.length > 0 && (
                    <button
                      type="button"
                      className="btn btn-outline btn-sm"
                      style={{ color: 'var(--danger)' }}
                      onClick={() => setSelectedWordsMap({})}
                    >
                      <Trash2 size={13} />
                      清空已选
                    </button>
                  )}
                </div>
              </div>

              <div className="toolbar" style={{ marginBottom: 10 }}>
                <input
                  className="input"
                  placeholder="搜索单词或中文释义..."
                  value={wordSearch}
                  onChange={(e) => setWordSearch(e.target.value)}
                  onKeyDown={(e) => e.key === 'Enter' && void loadWords({ kw: wordSearch, page: 1 })}
                  style={{ maxWidth: 220 }}
                />
                <select
                  className="select"
                  style={{ width: 'auto' }}
                  value={wordPos}
                  onChange={(e) => {
                    const nextPos = e.target.value
                    setWordPos(nextPos)
                    void loadWords({ pos: nextPos, page: 1 })
                  }}
                >
                  <option value="all">全部词性</option>
                  {posOptions.map((p) => (
                    <option key={p} value={p}>
                      {p}
                    </option>
                  ))}
                </select>
                <select
                  className="select"
                  style={{ width: 'auto' }}
                  value={wordSource}
                  onChange={(e) => {
                    const nextSrc = e.target.value
                    setWordSource(nextSrc)
                    void loadWords({ source: nextSrc, page: 1 })
                  }}
                >
                  <option value="all">全部来源</option>
                  {sourceOptions.map((s) => (
                    <option key={s} value={s}>
                      {s}
                    </option>
                  ))}
                </select>
                <select
                  className="select"
                  style={{ width: 'auto' }}
                  value={wordDifficulty}
                  onChange={(e) => {
                    const nextDiff = e.target.value
                    setWordDifficulty(nextDiff)
                    void loadWords({ difficulty: nextDiff, page: 1 })
                  }}
                >
                  <option value="all">全部难度</option>
                  {difficultyOptions.map((d) => (
                    <option key={d} value={d}>
                      {d}
                    </option>
                  ))}
                </select>
                <select
                  className="select"
                  style={{ width: 'auto' }}
                  value={wordSort}
                  onChange={(e) => {
                    const nextSort = e.target.value as 'id_asc' | 'id_desc' | 'word_asc'
                    setWordSort(nextSort)
                    void loadWords({ sort: nextSort, page: 1 })
                  }}
                >
                  <option value="id_asc">默认顺序</option>
                  <option value="id_desc">最新导入</option>
                  <option value="word_asc">字母 A–Z</option>
                </select>
                <button className="btn btn-primary btn-sm" onClick={() => void loadWords({ kw: wordSearch, page: 1 })}>
                  <Search size={14} />
                  筛选
                </button>
                <label
                  style={{
                    display: 'inline-flex',
                    alignItems: 'center',
                    gap: 6,
                    fontSize: 13,
                    color: 'var(--text-secondary)',
                    cursor: 'pointer',
                    marginLeft: 4,
                    userSelect: 'none',
                  }}
                >
                  <input
                    type="checkbox"
                    checked={excludeStudied}
                    onChange={(e) => setExcludeStudied(e.target.checked)}
                  />
                  忽略所选学生已背过的单词
                </label>
                {excludeStudied && assignStudentIds.length > 0 && (
                  <span className="badge badge-green">已自动过滤</span>
                )}
              </div>

              {selectedWordsList.length > 0 && (
                <div
                  style={{
                    marginBottom: 12,
                    padding: '10px 12px',
                    borderRadius: 12,
                    border: '1px solid rgba(37, 99, 235, 0.25)',
                    background: 'var(--primary-soft)',
                  }}
                >
                  <div style={{ fontSize: 12, fontWeight: 600, color: 'var(--primary)', marginBottom: 6 }}>
                    已选清单（{selectedWordsList.length} 词，点击可移除）
                  </div>
                  <div style={{ display: 'flex', flexWrap: 'wrap', gap: 6, maxHeight: 96, overflowY: 'auto' }}>
                    {selectedWordsList.map((w) => (
                      <button
                        key={w.id}
                        type="button"
                        onClick={() => removeSelectedWord(w.id)}
                        title={`移除 ${w.word}：${w.trans}`}
                        style={{
                          display: 'inline-flex',
                          alignItems: 'center',
                          gap: 4,
                          padding: '3px 8px',
                          borderRadius: 999,
                          border: '1px solid rgba(37, 99, 235, 0.28)',
                          background: 'rgba(255,255,255,0.85)',
                          color: 'var(--text)',
                          fontSize: 12,
                          fontWeight: 600,
                          cursor: 'pointer',
                        }}
                      >
                        {w.word}
                        <X size={12} color="var(--text-muted)" />
                      </button>
                    ))}
                  </div>
                </div>
              )}

              {wordsLoading ? (
                <div className="empty-state" style={{ padding: '28px 16px' }}>正在加载词库...</div>
              ) : !words.length ? (
                <div className="empty-state" style={{ padding: '28px 16px' }}>没有匹配的单词，换个关键词或词性试试</div>
              ) : (
                <div
                  style={{
                    display: 'grid',
                    gridTemplateColumns: 'repeat(auto-fill, minmax(210px, 1fr))',
                    gap: 8,
                    maxHeight: 380,
                    overflowY: 'auto',
                    padding: 4,
                  }}
                >
                  {words.map((w) => {
                    const active = !!selectedWordsMap[w.id]
                    return (
                      <button
                        key={w.id}
                        type="button"
                        onClick={() => toggleWord(w)}
                        style={{
                          textAlign: 'left',
                          padding: '10px 12px',
                          borderRadius: 12,
                          border: active ? '1.5px solid var(--primary)' : '1px solid var(--border)',
                          background: active ? 'var(--primary-soft)' : 'var(--surface-hover)',
                          cursor: 'pointer',
                          display: 'flex',
                          flexDirection: 'column',
                          gap: 4,
                          transition: 'all 0.14s ease',
                        }}
                      >
                        <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', gap: 6, width: '100%' }}>
                          <span style={{ fontWeight: 700, fontSize: 14, color: 'var(--text)' }}>{w.word}</span>
                          <div style={{ display: 'flex', alignItems: 'center', gap: 4, flexShrink: 0 }}>
                            {w.pos && <span className="badge badge-blue" style={{ padding: '1px 6px', fontSize: 11 }}>{w.pos}</span>}
                            <span
                              style={{
                                width: 18,
                                height: 18,
                                borderRadius: 6,
                                display: 'inline-flex',
                                alignItems: 'center',
                                justifyContent: 'center',
                                border: active ? 'none' : '1.5px solid rgba(15, 23, 42, 0.2)',
                                background: active ? 'var(--primary)' : 'rgba(255,255,255,0.7)',
                                color: '#fff',
                              }}
                            >
                              {active && <Check size={12} strokeWidth={3} />}
                            </span>
                          </div>
                        </div>
                        <div
                          style={{
                            fontSize: 12,
                            color: 'var(--text-muted)',
                            overflow: 'hidden',
                            textOverflow: 'ellipsis',
                            whiteSpace: 'nowrap',
                            width: '100%',
                          }}
                          title={w.trans}
                        >
                          {w.trans}
                        </div>
                        {(w.source || w.difficulty) && (
                          <div style={{ display: 'flex', gap: 4, flexWrap: 'wrap', marginTop: 2 }}>
                            {w.source && (
                              <span className="badge badge-gray" style={{ padding: '0 6px', fontSize: 10.5 }}>
                                {w.source}
                              </span>
                            )}
                            {w.difficulty && (
                              <span
                                className={`badge ${
                                  w.difficulty === '简单'
                                    ? 'badge-green'
                                    : w.difficulty === '中等'
                                      ? 'badge-blue'
                                      : w.difficulty === '较难'
                                        ? 'badge-amber'
                                        : 'badge-red'
                                }`}
                                style={{ padding: '0 6px', fontSize: 10.5 }}
                              >
                                {w.difficulty}
                              </span>
                            )}
                          </div>
                        )}
                      </button>
                    )
                  })}
                </div>
              )}

              <div
                style={{
                  display: 'flex',
                  justifyContent: 'space-between',
                  alignItems: 'center',
                  marginTop: 12,
                  fontSize: 12.5,
                  color: 'var(--text-muted)',
                }}
              >
                <span>
                  第 {wordPage} / {totalWordPages} 页（共 {wordTotal} 词）
                </span>
                <div style={{ display: 'flex', gap: 6 }}>
                  <button
                    type="button"
                    className="btn btn-outline btn-sm"
                    disabled={wordPage <= 1 || wordsLoading}
                    onClick={() => void loadWords({ page: wordPage - 1 })}
                  >
                    <ChevronLeft size={14} />
                    上一页
                  </button>
                  <button
                    type="button"
                    className="btn btn-outline btn-sm"
                    disabled={wordPage >= totalWordPages || wordsLoading}
                    onClick={() => void loadWords({ page: wordPage + 1 })}
                  >
                    下一页
                    <ChevronRight size={14} />
                  </button>
                </div>
              </div>
            </div>
          </div>

          <div className="card">
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', flexWrap: 'wrap', gap: 10, marginBottom: 12 }}>
              <div>
                <h3 style={{ margin: 0, fontSize: 16 }}>自动每日任务（按学生时区自动抽词）</h3>
                <div style={{ fontSize: 12.5, color: 'var(--text-muted)', marginTop: 2 }}>
                  按所选学生时区每天自动随机生成一次新任务；学生打开主页或创建规则当天立即生效
                </div>
              </div>
              <button
                type="button"
                className="btn btn-primary btn-sm"
                onClick={() => void handleCreateAutoDailyTasks()}
                disabled={!assignStudentIds.length}
              >
                <Shuffle size={14} />
                为已选 {assignStudentIds.length} 名学生启用每日任务
              </button>
            </div>

            <div className="toolbar" style={{ marginBottom: 14 }}>
              <input
                className="input"
                style={{ maxWidth: 190 }}
                value={autoTitlePrefix}
                onChange={(e) => setAutoTitlePrefix(e.target.value)}
                placeholder="任务名称前缀"
              />
              <div style={{ display: 'inline-flex', alignItems: 'center', gap: 6, fontSize: 13 }}>
                <span>每天</span>
                <input
                  type="number"
                  min={1}
                  max={200}
                  className="input"
                  style={{ width: 70, padding: '6px 8px' }}
                  value={autoWordCount}
                  onChange={(e) => setAutoWordCount(Math.max(1, Math.min(200, Number(e.target.value) || 1)))}
                />
                <span>词</span>
              </div>
              <select
                className="select"
                style={{ width: 'auto' }}
                value={autoTimezone}
                onChange={(e) => setAutoTimezone(e.target.value)}
                title="选择学生所在时区"
              >
                {[
                  ['Asia/Shanghai', 'Asia/Shanghai (UTC+8)'],
                  ['Asia/Tokyo', 'Asia/Tokyo (UTC+9)'],
                  ['Asia/Singapore', 'Asia/Singapore (UTC+8)'],
                  ['UTC', 'UTC (UTC+0)'],
                  ['Europe/London', 'Europe/London'],
                  ['America/New_York', 'America/New_York'],
                  ['America/Los_Angeles', 'America/Los_Angeles'],
                  ['Australia/Sydney', 'Australia/Sydney'],
                ].map(([val, label]) => (
                  <option key={val} value={val}>
                    {label}
                  </option>
                ))}
                {![
                  'Asia/Shanghai',
                  'Asia/Tokyo',
                  'Asia/Singapore',
                  'UTC',
                  'Europe/London',
                  'America/New_York',
                  'America/Los_Angeles',
                  'Australia/Sydney',
                ].includes(autoTimezone) && <option value={autoTimezone}>{autoTimezone}</option>}
              </select>
              <select
                className="select"
                style={{ width: 'auto' }}
                value={autoPos}
                onChange={(e) => setAutoPos(e.target.value)}
              >
                <option value="all">全部词性</option>
                {posOptions.map((p) => (
                  <option key={p} value={p}>
                    {p}
                  </option>
                ))}
              </select>
              <select
                className="select"
                style={{ width: 'auto' }}
                value={autoSource}
                onChange={(e) => setAutoSource(e.target.value)}
              >
                <option value="all">全部词库来源</option>
                {sourceOptions.map((s) => (
                  <option key={s} value={s}>
                    {s}
                  </option>
                ))}
              </select>
              <select
                className="select"
                style={{ width: 'auto' }}
                value={autoDifficulty}
                onChange={(e) => setAutoDifficulty(e.target.value)}
              >
                <option value="all">全部难度</option>
                {difficultyOptions.map((d) => (
                  <option key={d} value={d}>
                    {d}
                  </option>
                ))}
              </select>
              <label
                style={{
                  display: 'inline-flex',
                  alignItems: 'center',
                  gap: 6,
                  fontSize: 13,
                  cursor: 'pointer',
                  userSelect: 'none',
                }}
              >
                <input
                  type="checkbox"
                  checked={autoExcludeStudied}
                  onChange={(e) => setAutoExcludeStudied(e.target.checked)}
                />
                忽略已背过
              </label>
            </div>

            {!autoTasks.length ? (
              <div className="empty-state" style={{ padding: '18px 10px' }}>暂无自动每日任务规则</div>
            ) : (
              <div className="table-wrap">
                <table>
                  <thead>
                    <tr>
                      <th>学生</th>
                      <th>任务规则</th>
                      <th>词性 / 过滤</th>
                      <th>学生时区</th>
                      <th>最近生成</th>
                      <th>状态</th>
                      <th>操作</th>
                    </tr>
                  </thead>
                  <tbody>
                    {autoTasks.map((t) => (
                      <tr key={t.id}>
                        <td style={{ fontWeight: 600 }}>{t.student_name}</td>
                        <td>
                          {t.title_prefix} · <strong>{t.word_count} 词/天</strong>
                        </td>
                        <td style={{ fontSize: 12 }}>
                          <div style={{ display: 'flex', flexWrap: 'wrap', gap: 4, alignItems: 'center' }}>
                            {t.pos ? <span className="badge badge-blue">{t.pos}</span> : null}
                            {t.source ? <span className="badge badge-gray">{t.source}</span> : null}
                            {t.difficulty ? (
                              <span
                                className={`badge ${
                                  t.difficulty === '简单'
                                    ? 'badge-green'
                                    : t.difficulty === '中等'
                                      ? 'badge-blue'
                                      : t.difficulty === '较难'
                                        ? 'badge-amber'
                                        : 'badge-red'
                                }`}
                              >
                                {t.difficulty}
                              </span>
                            ) : null}
                            {!t.pos && !t.source && !t.difficulty && <span>全部范围</span>}
                            {t.exclude_studied ? <span style={{ color: 'var(--text-muted)' }}>· 忽略已背</span> : null}
                          </div>
                        </td>
                        <td className="mono" style={{ fontSize: 12 }}>{t.timezone}</td>
                        <td style={{ fontSize: 12, color: 'var(--text-muted)' }}>
                          {t.last_generated_date || '待生成'}
                        </td>
                        <td>
                          {t.is_active ? (
                            <span className="badge badge-green">运行中</span>
                          ) : (
                            <span className="badge badge-gray">已暂停</span>
                          )}
                        </td>
                        <td>
                          <div style={{ display: 'flex', gap: 6 }}>
                            <button
                              type="button"
                              className="btn btn-outline btn-sm"
                              onClick={() => void toggleAutoTask(t)}
                            >
                              {t.is_active ? '暂停' : '启用'}
                            </button>
                            <button
                              type="button"
                              className="btn btn-outline btn-sm"
                              style={{ color: 'var(--danger)' }}
                              onClick={() => void deleteAutoTask(t.id)}
                            >
                              <Trash2 size={13} />
                            </button>
                          </div>
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            )}
          </div>

          <div className="card">
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', flexWrap: 'wrap', gap: 10, marginBottom: 14 }}>
              <h3 style={{ margin: 0, fontSize: 16 }}>已分配任务（完成情况）</h3>
              {assignments.length > 0 && (
                <div style={{ display: 'flex', gap: 6, flexWrap: 'wrap', fontSize: 12 }}>
                  <span className="badge badge-green">
                    已完成 {assignments.filter((a) => a.status === 'completed').length}
                  </span>
                  <span className="badge badge-blue">
                    进行中 {assignments.filter((a) => a.status === 'in_progress').length}
                  </span>
                  <span className="badge badge-gray">
                    未开始 {assignments.filter((a) => (a.status ?? 'not_started') === 'not_started').length}
                  </span>
                  {assignments.some((a) => a.is_overdue) && (
                    <span className="badge badge-red">
                      逾期 {assignments.filter((a) => a.is_overdue).length}
                    </span>
                  )}
                </div>
              )}
            </div>
            {!assignments.length ? (
              <div className="empty-state">还没有分配过任务</div>
            ) : (
              <div className="table-wrap">
                <table>
                  <thead>
                    <tr>
                      <th>任务</th>
                      <th>学生</th>
                      <th>完成进度</th>
                      <th>截止</th>
                      <th>操作</th>
                    </tr>
                  </thead>
                  <tbody>
                    {assignments.map((a) => {
                      const isEditing = editingAssignmentId === a.id
                      const pct = a.completion_pct ?? 0
                      const done = a.done_count ?? 0
                      const status = a.status ?? 'not_started'
                      return (
                        <tr key={a.id}>
                          <td style={{ fontWeight: 600 }}>
                            {isEditing ? (
                              <input
                                className="input"
                                style={{ minWidth: 160, padding: '5px 8px', fontSize: 13 }}
                                value={editAssignTitle}
                                onChange={(e) => setEditAssignTitle(e.target.value)}
                              />
                            ) : (
                              a.title
                            )}
                          </td>
                          <td>{a.student_name}</td>
                          <td style={{ minWidth: 170 }}>
                            <div style={{ display: 'flex', alignItems: 'center', gap: 6, marginBottom: 4 }}>
                              {status === 'completed' ? (
                                <span className="badge badge-green">已完成</span>
                              ) : a.is_overdue ? (
                                <span className="badge badge-red">已逾期</span>
                              ) : status === 'in_progress' ? (
                                <span className="badge badge-blue">进行中</span>
                              ) : (
                                <span className="badge badge-gray">未开始</span>
                              )}
                              <span style={{ fontSize: 12, color: 'var(--text-muted)' }}>
                                {done}/{a.word_count} ({pct}%)
                              </span>
                            </div>
                            <div style={{ height: 5, borderRadius: 999, background: 'rgba(15, 23, 42, 0.08)', overflow: 'hidden' }}>
                              <div
                                style={{
                                  height: '100%',
                                  width: `${pct}%`,
                                  borderRadius: 999,
                                  background: status === 'completed' ? 'var(--success)' : a.is_overdue ? 'var(--danger)' : 'var(--primary)',
                                }}
                              />
                            </div>
                          </td>
                          <td style={{ fontSize: 12, color: 'var(--text-muted)' }}>
                            {isEditing ? (
                              <input
                                className="input"
                                type="date"
                                style={{ width: 145, padding: '5px 8px', fontSize: 12.5 }}
                                value={editAssignDue}
                                onChange={(e) => setEditAssignDue(e.target.value)}
                              />
                            ) : (
                              a.due_date || '-'
                            )}
                          </td>
                          <td>
                            <div style={{ display: 'flex', gap: 6 }}>
                              {isEditing ? (
                                <>
                                  <button
                                    type="button"
                                    className="btn btn-primary btn-sm"
                                    onClick={() => void saveEditAssignment(a.id)}
                                  >
                                    保存
                                  </button>
                                  <button
                                    type="button"
                                    className="btn btn-outline btn-sm"
                                    onClick={() => setEditingAssignmentId(null)}
                                  >
                                    取消
                                  </button>
                                </>
                              ) : (
                                <>
                                  <button
                                    type="button"
                                    className="btn btn-outline btn-sm"
                                    onClick={() => void openAssignmentProgress(a.id)}
                                    title="查看逐词完成情况"
                                  >
                                    进度详情
                                  </button>
                                  <button
                                    type="button"
                                    className="btn btn-outline btn-sm"
                                    onClick={() => startEditAssignment(a)}
                                    title="编辑任务标题或截止日期"
                                  >
                                    <Pencil size={13} />
                                    编辑
                                  </button>
                                  <button
                                    type="button"
                                    className="btn btn-outline btn-sm"
                                    style={{ color: 'var(--danger)' }}
                                    onClick={() => void deleteAssignment(a.id)}
                                    title="删除任务"
                                  >
                                    <Trash2 size={13} />
                                  </button>
                                </>
                              )}
                            </div>
                          </td>
                        </tr>
                      )
                    })}
                  </tbody>
                </table>
              </div>
            )}

            {selectedAssignDetail && (
              <div style={{ marginTop: 16, paddingTop: 16, borderTop: '1px solid var(--border)' }}>
                <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', flexWrap: 'wrap', gap: 8, marginBottom: 10 }}>
                  <div>
                    <strong style={{ fontSize: 15 }}>
                      「{selectedAssignDetail.title}」· {selectedAssignDetail.student_name}
                    </strong>
                    <span style={{ marginLeft: 10, fontSize: 12.5, color: 'var(--text-muted)' }}>
                      已完成 {selectedAssignDetail.done_count}/{selectedAssignDetail.word_count} 词（对 {selectedAssignDetail.correct_count} · 错 {selectedAssignDetail.wrong_count}）
                    </span>
                  </div>
                  <button
                    type="button"
                    className="btn btn-outline btn-sm"
                    onClick={() => setSelectedAssignDetail(null)}
                  >
                    <X size={13} />
                    收起
                  </button>
                </div>
                <div className="table-wrap" style={{ maxHeight: 320, overflowY: 'auto' }}>
                  <table>
                    <thead>
                      <tr>
                        <th>单词</th>
                        <th>释义</th>
                        <th>完成状态</th>
                        <th>错次</th>
                      </tr>
                    </thead>
                    <tbody>
                      {selectedAssignDetail.words.map((wp) => (
                        <tr key={wp.wid}>
                          <td>
                            <strong>{wp.word}</strong>{' '}
                            {wp.pos && <span className="badge badge-blue" style={{ padding: '0 5px', fontSize: 10.5 }}>{wp.pos}</span>}
                          </td>
                          <td style={{ fontSize: 12.5, color: 'var(--text-muted)' }}>{wp.trans}</td>
                          <td>
                            {wp.state === 'correct' && <span className="badge badge-green">已背对</span>}
                            {wp.state === 'wrong' && <span className="badge badge-red">待重练(错)</span>}
                            {wp.state === 'pending' && <span className="badge badge-gray">未开始</span>}
                          </td>
                          <td>{wp.mistake_times > 0 ? <span className="badge badge-red">{wp.mistake_times} 次</span> : '0'}</td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              </div>
            )}
          </div>
        </div>
      )}

      {tab === 'invites' && (
        <div className="card">
          <div style={{ display: 'flex', flexWrap: 'wrap', justifyContent: 'space-between', alignItems: 'center', gap: 12, marginBottom: 16 }}>
            <div>
              <h3 style={{ margin: 0, fontSize: 16 }}>批量邀请码</h3>
              <div style={{ fontSize: 13, color: 'var(--text-muted)' }}>随机生成，存活周期 12 小时，被注册使用后立即过期</div>
            </div>
            <div className="toolbar" style={{ marginBottom: 0 }}>
              <input
                type="number"
                min={1}
                max={50}
                className="input"
                style={{ width: 90 }}
                value={inviteCount}
                onChange={(e) => setInviteCount(Number(e.target.value))}
              />
              <button className="btn btn-primary" onClick={handleGenerateInvites}>
                <KeyRound size={15} />
                批量生成
              </button>
            </div>
          </div>

          {!invites.length ? (
            <div className="empty-state">暂无邀请码，点击右上角生成</div>
          ) : (
            <div className="table-wrap">
              <table>
                <thead>
                  <tr>
                    <th>邀请码</th>
                    <th>状态</th>
                    <th>过期时间</th>
                    <th>操作</th>
                  </tr>
                </thead>
                <tbody>
                  {invites.map((it) => (
                    <tr key={it.id}>
                      <td className="mono" style={{ fontWeight: 600, letterSpacing: '0.06em' }}>
                        {it.code}
                      </td>
                      <td>
                        {it.status === 'active' && <span className="badge badge-green">可用</span>}
                        {it.status === 'used' && <span className="badge badge-gray">已使用</span>}
                        {it.status === 'expired' && <span className="badge badge-red">已过期</span>}
                      </td>
                      <td style={{ fontSize: 12, color: 'var(--text-muted)' }}>
                        {new Date(it.expires_at).toLocaleString()}
                      </td>
                      <td>
                        <button
                          className="btn btn-outline btn-sm"
                          disabled={it.status !== 'active'}
                          onClick={() => copyCode(it.code)}
                        >
                          <Copy size={13} />
                          复制
                        </button>
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </div>
      )}
      {tab === 'notify' && (
        <WebhookPanel
          apiBase="/api/teacher/webhooks"
          description="自行配置你的 Telegram Bot（@BotFather 创建机器人获取 Token 与 Chat ID）或通用 HTTP Webhook；仅接收你自己下发的任务、每日自动任务与邀请码通知。"
        />
      )}
    </div>
  )
}
