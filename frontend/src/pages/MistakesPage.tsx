import { Check, Play, Search } from 'lucide-react'
import { useEffect, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { apiRequest, MistakeItem } from '../api/client'

export function MistakesPage() {
  const navigate = useNavigate()
  const [items, setItems] = useState<MistakeItem[]>([])
  const [query, setQuery] = useState('')
  const [loading, setLoading] = useState(true)

  const load = async (kw = query) => {
    setLoading(true)
    const res = await apiRequest<MistakeItem[]>(`/api/study/mistakes?q=${encodeURIComponent(kw)}`)
    if (res.ok && res.data) setItems(res.data)
    setLoading(false)
  }

  useEffect(() => {
    void load('')
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  const remove = async (wid: number) => {
    const res = await apiRequest(`/api/study/mistakes/${wid}`, { method: 'DELETE' })
    if (res.ok) {
      setItems((prev) => prev.filter((it) => it.wid !== wid))
    }
  }

  return (
    <div>
      <div className="page-header">
        <div>
          <h1 className="page-title">错题本</h1>
          <p className="page-subtitle">记录你在练习中答错的单词及错误次数</p>
        </div>
        <button className="btn btn-primary" onClick={() => navigate('/study?mode=mistakes')} disabled={!items.length}>
          <Play size={15} />
          复习错题
        </button>
      </div>

      <div className="card">
        <div className="toolbar">
          <input
            className="input"
            style={{ maxWidth: 300 }}
            placeholder="搜索单词或释义..."
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            onKeyDown={(e) => e.key === 'Enter' && load(query)}
          />
          <button className="btn btn-outline" onClick={() => load(query)}>
            <Search size={15} />
            搜索
          </button>
        </div>

        {loading ? (
          <div className="empty-state">加载中...</div>
        ) : !items.length ? (
          <div className="empty-state">错题本为空，继续保持！</div>
        ) : (
          <div className="table-wrap">
            <table>
              <thead>
                <tr>
                  <th>单词</th>
                  <th>词性</th>
                  <th>释义</th>
                  <th>错误次数</th>
                  <th>最近错误时间</th>
                  <th>操作</th>
                </tr>
              </thead>
              <tbody>
                {items.map((it) => (
                  <tr key={it.id}>
                    <td style={{ fontWeight: 600 }}>{it.word}</td>
                    <td>{it.pos ? <span className="badge badge-blue">{it.pos}</span> : '-'}</td>
                    <td>{it.trans}</td>
                    <td>
                      <span className="badge badge-red">{it.times} 次</span>
                    </td>
                    <td style={{ fontSize: 12, color: 'var(--text-muted)' }}>
                      {new Date(it.updated_at).toLocaleString()}
                    </td>
                    <td>
                      <button className="btn btn-success btn-sm" onClick={() => remove(it.wid)}>
                        <Check size={14} />
                        已掌握
                      </button>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </div>
    </div>
  )
}
