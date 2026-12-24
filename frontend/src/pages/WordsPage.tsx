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
  const [pageSize, setPageSize] = useState(() => {
    try {
      const saved = Number(localStorage.getItem('wordrec_words_page_size') || '30')
      return [30, 50, 100, 200].includes(saved) ? saved : 30
    } catch {
      return 30
    }
  })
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
  const [selectedIds, setSelectedIds] = useState<number[]>([])
  const [batchSource, setBatchSource] = useState('')
  const [batchDiff, setBatchDiff] = useState('')
  const [batchBusy, setBatchBusy] = useState(false)

  const loadTags = () => {
    apiRequest<WordTagsResult>('/api/words/tags').then((res) => {
      if (res.ok && res.data) setTags(res.data)
    })
  }

  useEffect(() => {
    loadTags()
  }, [])

  const load = async (targetPage = page, targetPageSize = pageSize) => {
    setLoading(true)
    const params = new URLSearchParams({
      q,
      pos,
      source,
      difficulty,
      filter,
      sort,
      page: String(targetPage),
      page_size: String(targetPageSize),
    })
    const res = await apiRequest<WordListResult>(`/api/words?${params.toString()}`)
    if (res.ok && res.data) setResult(res.data)
    setLoading(false)
  }

  useEffect(() => {
    void load(page, pageSize)
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [pos, source, difficulty, filter, sort, page, pageSize])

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
      setSelectedIds((prev) => prev.filter((id) => id !== w.id))
      loadTags()
      void load(page)
    } else {
      setErr(res.error || '删除失败')
    }
  }

  const pageIds = result.items.map((w) => w.id)
  const allPageChecked = pageIds.length > 0 && pageIds.every((id) => selectedIds.includes(id))

  const toggleSelectOne = (id: number) => {
    setSelectedIds((prev) => (prev.includes(id) ? prev.filter((x) => x !== id) : [...prev, id]))
  }

  const toggleSelectPage = () => {
    if (allPageChecked) {
      setSelectedIds((prev) => prev.filter((id) => !pageIds.includes(id)))
    } else {
      setSelectedIds((prev) => Array.from(new Set([...prev, ...pageIds])))
    }
  }

  const selectAllMatching = async (overrideSource?: string) => {
    setErr('')
    setMsg('')
    setBatchBusy(true)
    const targetSrc = overrideSource !== undefined ? overrideSource : source
    const params = new URLSearchParams({
      q: overrideSource !== undefined ? '' : q,
      pos: overrideSource !== undefined ? 'all' : pos,
      source: targetSrc,
      difficulty: overrideSource !== undefined ? 'all' : difficulty,
    })
    const res = await apiRequest<number[]>(`/api/teacher/words/ids?${params.toString()}`)
    setBatchBusy(false)
    if (res.ok && res.data) {
      setSelectedIds(res.data)
      if (overrideSource !== undefined) {
        setMsg(`已选中词库「${overrideSource}」的全部 ${res.data.length} 个单词`)
      } else {
        setMsg(`已全选当前筛选的全部 ${res.data.length} 个单词`)
      }
    } else {
      setErr(res.error || '全选失败')
    }
  }

  const handlePageSizeChange = (nextSize: number) => {
    setPageSize(nextSize)
    setPage(1)
    try {
      localStorage.setItem('wordrec_words_page_size', String(nextSize))
    } catch {
      // Ignore storage errors.
    }
  }

  const handleBatchUpdate = async () => {
    if (!selectedIds.length) return
    if (!batchSource.trim() && !batchDiff) {
      setErr('请至少填写要批量修改的来源或选择新难度')
      return
    }
    setErr('')
    setMsg('')
    setBatchBusy(true)
    const res = await apiRequest<{ affected: number }>('/api/teacher/words/batch-update', {
      method: 'POST',
      body: JSON.stringify({
        ids: selectedIds,
        source: batchSource.trim() ? batchSource.trim() : undefined,
        difficulty: batchDiff || undefined,
      }),
    })
    setBatchBusy(false)
    if (res.ok && res.data) {
      setMsg(`已批量修改 ${res.data.affected} 个单词的标签`)
      setBatchSource('')
      setBatchDiff('')
      loadTags()
      void load(page)
    } else {
      setErr(res.error || '批量修改失败')
    }
  }

  const handleBatchDelete = async () => {
    if (!selectedIds.length) return
    if (!window.confirm(`确定批量删除已选的 ${selectedIds.length} 个单词吗？此操作不可撤销。`)) return
    setErr('')
    setMsg('')
    setBatchBusy(true)
    const res = await apiRequest<{ affected: number }>('/api/teacher/words/batch-delete', {
      method: 'POST',
      body: JSON.stringify({ ids: selectedIds }),
    })
    setBatchBusy(false)
    if (res.ok && res.data) {
      setMsg(`已批量删除 ${res.data.affected} 个单词`)
      setSelectedIds([])
      loadTags()
      void load(page)
    } else {
      setErr(res.error || '批量删除失败')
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
          {canManage && tags.sources.length > 0 && (
            <select
              className="select"
              style={{ width: 'auto' }}
              value=""
              disabled={batchBusy}
              onChange={(e) => {
                const src = e.target.value
                if (src) void selectAllMatching(src)
              }}
              title="直接选中某个词库的全部单词进行批量操作"
            >
              <option value="">按词库全选...</option>
              {tags.sources.map((s) => (
                <option key={s} value={s}>
                  选中「{s}」全部
                </option>
              ))}
            </select>
          )}
          {canManage && result.total > 0 && (
            <button
              type="button"
              className="btn btn-outline btn-sm"
              disabled={batchBusy}
              onClick={() => void selectAllMatching()}
            >
              全选筛选全部 ({result.total})
            </button>
          )}
        </div>
        <div style={{ fontSize: 12, color: 'var(--text-muted)', marginBottom: 12, lineHeight: 1.55 }}>
          难度说明：<span className="badge badge-green" style={{ padding: '0 5px', fontSize: 10.5 }}>简单</span> 高频 Top 1500 / 小学初中 ·{' '}
          <span className="badge badge-blue" style={{ padding: '0 5px', fontSize: 10.5 }}>中等</span> 词频 1501–4000 / 高中 CET-4 ·{' '}
          <span className="badge badge-amber" style={{ padding: '0 5px', fontSize: 10.5 }}>较难</span> 词频 4001–8000 / CET-6 考研 TOEFL ·{' '}
          <span className="badge badge-red" style={{ padding: '0 5px', fontSize: 10.5 }}>困难</span> 低频词 / SAT GRE
        </div>

        {canManage && selectedIds.length > 0 && (
          <div
            style={{
              marginBottom: 12,
              padding: '10px 12px',
              borderRadius: 12,
              border: '1px solid rgba(37, 99, 235, 0.25)',
              background: 'var(--primary-soft)',
              display: 'flex',
              flexWrap: 'wrap',
              alignItems: 'center',
              gap: 8,
            }}
          >
            <span style={{ fontSize: 13, fontWeight: 700, color: 'var(--primary)' }}>
              已选 {selectedIds.length} 词
            </span>
            <input
              className="input"
              style={{ width: 140, padding: '5px 8px', fontSize: 13 }}
              placeholder="新来源 (可选)"
              value={batchSource}
              onChange={(e) => setBatchSource(e.target.value)}
            />
            <select
              className="select"
              style={{ width: 'auto', padding: '5px 8px', fontSize: 13 }}
              value={batchDiff}
              onChange={(e) => setBatchDiff(e.target.value)}
            >
              <option value="">新难度 (不修改)</option>
              <option value="简单">简单</option>
              <option value="中等">中等</option>
              <option value="较难">较难</option>
              <option value="困难">困难</option>
            </select>
            <button
              type="button"
              className="btn btn-primary btn-sm"
              disabled={batchBusy}
              onClick={() => void handleBatchUpdate()}
            >
              批量修改标签
            </button>
            <button
              type="button"
              className="btn btn-danger btn-sm"
              disabled={batchBusy}
              onClick={() => void handleBatchDelete()}
            >
              <Trash2 size={13} />
              批量删除
            </button>
            <button
              type="button"
              className="btn btn-outline btn-sm"
              disabled={batchBusy}
              onClick={() => setSelectedIds([])}
            >
              取消选择
            </button>
          </div>
        )}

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
                    {canManage && (
                      <th style={{ width: 38 }}>
                        <input
                          type="checkbox"
                          checked={allPageChecked}
                          onChange={toggleSelectPage}
                          aria-label="全选本页"
                        />
                      </th>
                    )}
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
                      {canManage && (
                        <td>
                          <input
                            type="checkbox"
                            checked={selectedIds.includes(w.id)}
                            onChange={() => toggleSelectOne(w.id)}
                            aria-label={`选择 ${w.word}`}
                          />
                        </td>
                      )}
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

            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginTop: 16, flexWrap: 'wrap', gap: 10 }}>
              <div style={{ display: 'flex', alignItems: 'center', gap: 10, fontSize: 13, color: 'var(--text-muted)' }}>
                <span>第 {result.page} / {totalPages} 页（共 {result.total} 词）</span>
                <select
                  className="select"
                  style={{ width: 'auto', padding: '4px 8px', fontSize: 12.5 }}
                  value={pageSize}
                  onChange={(e) => handlePageSizeChange(Number(e.target.value))}
                  aria-label="每页显示词数"
                >
                  {[30, 50, 100, 200].map((sz) => (
                    <option key={sz} value={sz}>
                      {sz} 词/页
                    </option>
                  ))}
                </select>
              </div>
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
