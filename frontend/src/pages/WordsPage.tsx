import { Pencil, Plus, Search, Trash2, X } from 'lucide-react'
import { FormEvent, useEffect, useState } from 'react'
import { apiRequest, Word, WordListResult, WordTagsResult } from '../api/client'
import { useAuth } from '../context/AuthContext'

function difficultyBadge(diff?: string) {
  switch (diff) {
    case '简单':
      return 'badge-green'
    case '中等':
      return 'badge-blue'
    case '较难':
      return 'badge-amber'
    case '困难':
      return 'badge-red'
    default:
      return 'badge-gray'
  }
}

export function WordsPage() {
  const { user } = useAuth()
  const canManage = user?.role === 'mini-admin' || user?.role === 'admin'
  const [q, setQ] = useState('')
  const [pos, setPos] = useState('all')
  const [source, setSource] = useState('all')
  const [difficulty, setDifficulty] = useState('all')
  const [filter, setFilter] = useState('all')
  const [sort, setSort] = useState('id_asc')
  const [page, setPage] = useState(1)
  const [tags, setTags] = useState<WordTagsResult>({ pos: [], sources: [], difficulties: [] })
  const [result, setResult] = useState<WordListResult>({ items: [], total: 0, page: 1, page_size: 30 })
  const [loading, setLoading] = useState(true)
  const [editingWord, setEditingWord] = useState<Word | null>(null)
  const [showForm, setShowForm] = useState(false)
  const [formWord, setFormWord] = useState('')
  const [formTrans, setFormTrans] = useState('')
  const [formSource, setFormSource] = useState('')
  const [formDiff, setFormDiff] = useState('')
  const [saving, setSaving] = useState(false)
  const [msg, setMsg] = useState('')
  const [err, setErr] = useState('')

  const loadTags = () => {
    apiRequest<WordTagsResult>('/api/words/tags').then((res) => {
      if (res.ok && res.data) setTags(res.data)
    })
  }

  useEffect(() => {
    loadTags()
  }, [])

  const load = async (targetPage = page) => {
    setLoading(true)
    const params = new URLSearchParams({
      q,
      pos,
      source,
      difficulty,
      filter,
      sort,
      page: String(targetPage),
      page_size: '30',
    })
    const res = await apiRequest<WordListResult>(`/api/words?${params.toString()}`)
    if (res.ok && res.data) setResult(res.data)
    setLoading(false)
  }

  useEffect(() => {
    void load(page)
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [pos, source, difficulty, filter, sort, page])

  const openCreate = () => {
    setEditingWord(null)
    setFormWord('')
    setFormTrans('')
    setFormSource('')
    setFormDiff('')
    setErr('')
    setMsg('')
    setShowForm(true)
  }

  const openEdit = (w: Word) => {
    setEditingWord(w)
    setFormWord(w.word)
    setFormTrans(w.trans)
    setFormSource(w.source || '')
    setFormDiff(w.difficulty || '')
    setErr('')
    setMsg('')
    setShowForm(true)
  }

  const handleSave = async (e: FormEvent) => {
    e.preventDefault()
    setErr('')
    setMsg('')
    setSaving(true)
    const payload = {
      word: formWord,
      trans: formTrans,
      source: formSource,
      difficulty: formDiff,
    }
    const res = editingWord
      ? await apiRequest<Word>(`/api/teacher/words/${editingWord.id}`, {
          method: 'PATCH',
          body: JSON.stringify(payload),
        })
      : await apiRequest<Word>('/api/teacher/words', {
          method: 'POST',
          body: JSON.stringify(payload),
        })
    setSaving(false)
    if (res.ok && res.data) {
      setMsg(editingWord ? `已更新单词「${res.data.word}」` : `已添加单词「${res.data.word}」`)
      setShowForm(false)
      setEditingWord(null)
      loadTags()
      void load(editingWord ? page : 1)
    } else {
      setErr(res.error || '保存失败')
    }
  }

  const handleDelete = async (w: Word) => {
    if (!window.confirm(`确定删除单词「${w.word}」吗？关联的错题和复习记录也会同步移除。`)) return
    setErr('')
    setMsg('')
    const res = await apiRequest(`/api/teacher/words/${w.id}`, { method: 'DELETE' })
    if (res.ok) {
      setMsg(`已删除单词「${w.word}」`)
      loadTags()
      void load(page)
    } else {
      setErr(res.error || '删除失败')
    }
  }

  const totalPages = Math.max(1, Math.ceil(result.total / result.page_size))

  return (
    <div>
      <div className="page-header">
        <div>
          <h1 className="page-title">所有单词</h1>
          <p className="page-subtitle">共匹配 {result.total} 个单词，支持按关键词、词性、来源、难度与错题筛选</p>
        </div>
        {canManage && (
          <button className="btn btn-primary" onClick={openCreate}>
            <Plus size={15} />
            新增单词
          </button>
        )}
      </div>

      {err && <div className="alert alert-error">{err}</div>}
      {msg && <div className="alert alert-success">{msg}</div>}

      {canManage && showForm && (
        <div className="card" style={{ marginBottom: 16 }}>
          <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 12 }}>
            <h3 style={{ margin: 0, fontSize: 16 }}>{editingWord ? `编辑单词：${editingWord.word}` : '手动新增单词'}</h3>
            <button type="button" className="btn btn-outline btn-sm" onClick={() => setShowForm(false)}>
              <X size={14} />
              关闭
            </button>
          </div>
          <form onSubmit={handleSave}>
            <div className="grid-2" style={{ gap: 12, marginBottom: 12 }}>
              <div className="field" style={{ marginBottom: 0 }}>
                <label>单词</label>
                <input
                  className="input"
                  value={formWord}
                  onChange={(e) => setFormWord(e.target.value)}
                  placeholder="例如：abandon"
                  required
                />
              </div>
              <div className="field" style={{ marginBottom: 0 }}>
                <label>释义（须含带空格词性，如 v. / n. / modal v. ）</label>
                <input
                  className="input"
                  value={formTrans}
                  onChange={(e) => setFormTrans(e.target.value)}
                  placeholder="例如：v. 放弃；抛弃"
                  required
                />
              </div>
              <div className="field" style={{ marginBottom: 0 }}>
                <label>来源标签 (from)</label>
                <input
                  className="input"
                  value={formSource}
                  onChange={(e) => setFormSource(e.target.value)}
                  placeholder="例如：CET-4 / 初中 / 手动添加"
                />
              </div>
              <div className="field" style={{ marginBottom: 0 }}>
                <label>难度标签</label>
                <select className="select" value={formDiff} onChange={(e) => setFormDiff(e.target.value)}>
                  <option value="">自动识别</option>
                  <option value="简单">简单</option>
                  <option value="中等">中等</option>
                  <option value="较难">较难</option>
                  <option value="困难">困难</option>
                </select>
              </div>
            </div>
            <button type="submit" className="btn btn-primary" disabled={saving}>
              {saving ? '保存中...' : '保存单词'}
            </button>
          </form>
        </div>
      )}

      <div className="card">
        <div className="toolbar">
          <input
            className="input"
            style={{ maxWidth: 220 }}
            placeholder="搜索英文或中文释义..."
            value={q}
            onChange={(e) => setQ(e.target.value)}
            onKeyDown={(e) => {
              if (e.key === 'Enter') {
                setPage(1)
                void load(1)
              }
            }}
          />
          <select
            className="select"
            style={{ width: 'auto' }}
            value={filter}
            onChange={(e) => {
              setFilter(e.target.value)
              setPage(1)
            }}
          >
            <option value="all">全部范围</option>
            <option value="mistakes">仅看错题</option>
            <option value="clean">仅看非错题</option>
            <option value="assigned">仅看老师分配</option>
          </select>
          <select
            className="select"
            style={{ width: 'auto' }}
            value={pos}
            onChange={(e) => {
              setPos(e.target.value)
              setPage(1)
            }}
          >
            <option value="all">全部词性</option>
            {tags.pos.map((p) => (
              <option key={p} value={p}>
                {p}
              </option>
            ))}
          </select>
          <select
            className="select"
            style={{ width: 'auto' }}
            value={source}
            onChange={(e) => {
              setSource(e.target.value)
              setPage(1)
            }}
          >
            <option value="all">全部来源</option>
            {tags.sources.map((s) => (
              <option key={s} value={s}>
                {s}
              </option>
            ))}
          </select>
          <select
            className="select"
            style={{ width: 'auto' }}
            value={difficulty}
            onChange={(e) => {
              setDifficulty(e.target.value)
              setPage(1)
            }}
          >
            <option value="all">全部难度</option>
            {tags.difficulties.map((d) => (
              <option key={d} value={d}>
                {d}
              </option>
            ))}
          </select>
          <select
            className="select"
            style={{ width: 'auto' }}
            value={sort}
            onChange={(e) => {
              setSort(e.target.value)
              setPage(1)
            }}
          >
            <option value="id_asc">默认顺序</option>
            <option value="id_desc">最新导入</option>
            <option value="word_asc">字母 A-Z</option>
            <option value="mistakes_desc">错题次数最多</option>
          </select>
          <button
            className="btn btn-primary"
            onClick={() => {
              setPage(1)
              void load(1)
            }}
          >
            <Search size={15} />
            查询
          </button>
        </div>
        <div style={{ fontSize: 12, color: 'var(--text-muted)', marginBottom: 12, lineHeight: 1.55 }}>
          难度说明：<span className="badge badge-green" style={{ padding: '0 5px', fontSize: 10.5 }}>简单</span> 高频 Top 1500 / 小学初中 ·{' '}
          <span className="badge badge-blue" style={{ padding: '0 5px', fontSize: 10.5 }}>中等</span> 词频 1501–4000 / 高中 CET-4 ·{' '}
          <span className="badge badge-amber" style={{ padding: '0 5px', fontSize: 10.5 }}>较难</span> 词频 4001–8000 / CET-6 考研 TOEFL ·{' '}
          <span className="badge badge-red" style={{ padding: '0 5px', fontSize: 10.5 }}>困难</span> 低频词 / SAT GRE
        </div>

        {loading ? (
          <div className="empty-state">加载中...</div>
        ) : !result.items.length ? (
          <div className="empty-state">没有符合条件的单词</div>
        ) : (
          <>
            <div className="table-wrap">
              <table>
                <thead>
                  <tr>
                    <th>ID</th>
                    <th>单词</th>
                    <th>词性</th>
                    <th>释义</th>
                    <th>标签</th>
                    {canManage && <th>操作</th>}
                  </tr>
                </thead>
                <tbody>
                  {result.items.map((w) => (
                    <tr key={w.id}>
                      <td style={{ color: 'var(--text-muted)', fontSize: 12 }}>{w.id}</td>
                      <td style={{ fontWeight: 600 }}>{w.word}</td>
                      <td>{w.pos ? <span className="badge badge-blue">{w.pos}</span> : '-'}</td>
                      <td>{w.trans}</td>
                      <td>
                        <div className="row-actions" style={{ flexWrap: 'wrap' }}>
                          {w.source && <span className="badge badge-gray">{w.source}</span>}
                          {w.difficulty && <span className={`badge ${difficultyBadge(w.difficulty)}`}>{w.difficulty}</span>}
                          {w.is_assigned && <span className="badge badge-amber">已分配</span>}
                          {w.mistake_times && w.mistake_times > 0 ? (
                            <span className="badge badge-red">错 {w.mistake_times} 次</span>
                          ) : null}
                        </div>
                      </td>
                      {canManage && (
                        <td>
                          <div className="row-actions">
                            <button type="button" className="btn btn-outline btn-sm" onClick={() => openEdit(w)}>
                              <Pencil size={13} />
                              编辑
                            </button>
                            <button
                              type="button"
                              className="btn btn-outline btn-sm"
                              style={{ color: 'var(--danger)' }}
                              onClick={() => void handleDelete(w)}
                            >
                              <Trash2 size={13} />
                            </button>
                          </div>
                        </td>
                      )}
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>

            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginTop: 16 }}>
              <span style={{ fontSize: 13, color: 'var(--text-muted)' }}>
                第 {result.page} / {totalPages} 页
              </span>
              <div className="row-actions">
                <button className="btn btn-outline btn-sm" disabled={page <= 1} onClick={() => setPage(page - 1)}>
                  上一页
                </button>
                <button
                  className="btn btn-outline btn-sm"
                  disabled={page >= totalPages}
                  onClick={() => setPage(page + 1)}
                >
                  下一页
                </button>
              </div>
            </div>
          </>
        )}
      </div>
    </div>
  )
}
