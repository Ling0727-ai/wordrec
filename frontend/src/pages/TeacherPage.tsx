import { Copy, KeyRound, Send, Upload, Users } from 'lucide-react'
import { useEffect, useState } from 'react'
import {
  apiRequest,
  AssignmentSummary,
  ImportResult,
  InviteCodeItem,
  StudentDetail,
  StudentProgress,
  Word,
  WordListResult,
} from '../api/client'

type Tab = 'students' | 'import' | 'assign' | 'invites'

export function TeacherPage() {
  const [tab, setTab] = useState<Tab>('students')
  const [students, setStudents] = useState<StudentProgress[]>([])
  const [selectedStudent, setSelectedStudent] = useState<StudentDetail | null>(null)
  const [invites, setInvites] = useState<InviteCodeItem[]>([])
  const [inviteCount, setInviteCount] = useState(5)
  const [assignments, setAssignments] = useState<AssignmentSummary[]>([])
  const [words, setWords] = useState<Word[]>([])
  const [wordSearch, setWordSearch] = useState('')
  const [assignTitle, setAssignTitle] = useState('')
  const [assignDue, setAssignDue] = useState('')
  const [assignStudentIds, setAssignStudentIds] = useState<number[]>([])
  const [assignWordIds, setAssignWordIds] = useState<number[]>([])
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

  const loadWords = async (kw = wordSearch) => {
    const res = await apiRequest<WordListResult>(
      `/api/words?q=${encodeURIComponent(kw)}&page=1&page_size=100`,
    )
    if (res.ok && res.data) setWords(res.data.items)
  }

  useEffect(() => {
    void loadStudents()
    void loadInvites()
    void loadAssignments()
    void loadWords('')
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  const openStudentDetail = async (id: number) => {
    const res = await apiRequest<StudentDetail>(`/api/teacher/students/${id}`)
    if (res.ok && res.data) setSelectedStudent(res.data)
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
      void loadWords()
    } else {
      setErr(res.error || '导入失败')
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
      void loadWords()
    } else {
      setErr(res.error || '文件导入失败')
    }
  }

  const toggleId = (list: number[], id: number, setter: (v: number[]) => void) => {
    setter(list.includes(id) ? list.filter((x) => x !== id) : [...list, id])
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
      setAssignWordIds([])
      void loadAssignments()
    } else {
      setErr(res.error || '创建任务失败')
    }
  }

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

          {selectedStudent && (
            <div className="card">
              <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 14 }}>
                <h3 style={{ margin: 0, fontSize: 16 }}>
                  {selectedStudent.name} (@{selectedStudent.username})
                </h3>
                <button className="btn btn-outline btn-sm" onClick={() => setSelectedStudent(null)}>
                  关闭
                </button>
              </div>
              <h4 style={{ fontSize: 13, color: 'var(--text-muted)', margin: '0 0 8px' }}>近期记录</h4>
              {!selectedStudent.records.length ? (
                <div style={{ fontSize: 13, color: 'var(--text-muted)', marginBottom: 16 }}>暂无记录</div>
              ) : (
                <div className="table-wrap" style={{ marginBottom: 16 }}>
                  <table>
                    <thead>
                      <tr>
                        <th>范围</th>
                        <th>对/错</th>
                      </tr>
                    </thead>
                    <tbody>
                      {selectedStudent.records.slice(0, 8).map((r) => (
                        <tr key={r.id}>
                          <td>{r.range}</td>
                          <td>
                            {r.cc} / {r.ic}
                          </td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              )}
              <h4 style={{ fontSize: 13, color: 'var(--text-muted)', margin: '0 0 8px' }}>高频错词</h4>
              {!selectedStudent.mistakes.length ? (
                <div style={{ fontSize: 13, color: 'var(--text-muted)' }}>暂无错词</div>
              ) : (
                <div style={{ display: 'flex', flexDirection: 'column', gap: 6 }}>
                  {selectedStudent.mistakes.slice(0, 12).map((m) => (
                    <div
                      key={m.wid}
                      style={{
                        display: 'flex',
                        justifyContent: 'space-between',
                        fontSize: 13,
                        padding: '6px 10px',
                        borderRadius: 8,
                        background: 'var(--surface-subtle)',
                      }}
                    >
                      <span>
                        <strong>{m.word}</strong> · {m.trans}
                      </span>
                      <span className="badge badge-red">{m.times} 次</span>
                    </div>
                  ))}
                </div>
              )}
            </div>
          )}
        </div>
      )}

      {tab === 'import' && (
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
      )}

      {tab === 'assign' && (
        <div className="grid-2">
          <div className="card">
            <h3 style={{ margin: '0 0 14px', fontSize: 16 }}>新建背诵任务</h3>
            <div className="field">
              <label>任务标题</label>
              <input
                className="input"
                value={assignTitle}
                onChange={(e) => setAssignTitle(e.target.value)}
                placeholder="例如：第一周高频动词打卡"
              />
            </div>
            <div className="field">
              <label>截止日期（可选）</label>
              <input className="input" type="date" value={assignDue} onChange={(e) => setAssignDue(e.target.value)} />
            </div>

            <div className="field">
              <label>选择学生（已选 {assignStudentIds.length} 人）</label>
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
                      {s.name}
                    </button>
                  )
                })}
                {!students.length && <span style={{ fontSize: 13, color: 'var(--text-muted)' }}>暂无学生</span>}
              </div>
            </div>

            <div className="field">
              <label>选择单词（已选 {assignWordIds.length} 词）</label>
              <div className="toolbar" style={{ marginBottom: 8 }}>
                <input
                  className="input"
                  placeholder="搜索单词..."
                  value={wordSearch}
                  onChange={(e) => setWordSearch(e.target.value)}
                  onKeyDown={(e) => e.key === 'Enter' && loadWords(wordSearch)}
                  style={{ maxWidth: 200 }}
                />
                <button className="btn btn-outline btn-sm" onClick={() => loadWords(wordSearch)}>
                  筛选
                </button>
                <button
                  className="btn btn-outline btn-sm"
                  onClick={() => setAssignWordIds(words.slice(0, 10).map((w) => w.id))}
                >
                  快选前10词
                </button>
              </div>
              <div
                style={{
                  maxHeight: 220,
                  overflowY: 'auto',
                  border: '1px solid var(--border)',
                  borderRadius: 10,
                  padding: 8,
                  display: 'flex',
                  flexWrap: 'wrap',
                  gap: 6,
                }}
              >
                {words.map((w) => {
                  const active = assignWordIds.includes(w.id)
                  return (
                    <button
                      key={w.id}
                      type="button"
                      className={`btn btn-sm ${active ? 'btn-primary' : 'btn-outline'}`}
                      onClick={() => toggleId(assignWordIds, w.id, setAssignWordIds)}
                      title={w.trans}
                    >
                      {w.word}
                    </button>
                  )
                })}
              </div>
            </div>

            <button className="btn btn-primary" onClick={handleCreateAssignment}>
              <Send size={15} />
              下发任务
            </button>
          </div>

          <div className="card">
            <h3 style={{ margin: '0 0 14px', fontSize: 16 }}>已分配任务</h3>
            {!assignments.length ? (
              <div className="empty-state">还没有分配过任务</div>
            ) : (
              <div className="table-wrap">
                <table>
                  <thead>
                    <tr>
                      <th>任务</th>
                      <th>学生</th>
                      <th>词数</th>
                      <th>截止</th>
                    </tr>
                  </thead>
                  <tbody>
                    {assignments.map((a) => (
                      <tr key={a.id}>
                        <td style={{ fontWeight: 600 }}>{a.title}</td>
                        <td>{a.student_name}</td>
                        <td>{a.word_count}</td>
                        <td style={{ fontSize: 12, color: 'var(--text-muted)' }}>{a.due_date || '-'}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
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
    </div>
  )
}
