import { Search } from 'lucide-react'
import { useEffect, useState } from 'react'
import { apiRequest, WordListResult, WordTagsResult } from '../api/client'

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

  useEffect(() => {
    apiRequest<WordTagsResult>('/api/words/tags').then((res) => {
      if (res.ok && res.data) setTags(res.data)
    })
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

  const totalPages = Math.max(1, Math.ceil(result.total / result.page_size))

  return (
    <div>
      <div className="page-header">
        <div>
          <h1 className="page-title">所有单词</h1>
          <p className="page-subtitle">共匹配 {result.total} 个单词，支持按关键词、词性、来源、难度与错题筛选</p>
        </div>
      </div>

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
