import { Check, Play, Search } from 'lucide-react'
import { useEffect, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { apiRequest, MistakeItem } from '../api/client'

function formatReviewTime(raw: string, isDue: boolean) {
  if (!raw) return '立即复习'
  if (isDue) return '已到期 · 待复习'
  const diffMs = new Date(raw).getTime() - Date.now()
  if (diffMs <= 0) return '已到期 · 待复习'
  const mins = Math.round(diffMs / 60000)
  if (mins < 60) return `${Math.max(1, mins)} 分钟后`
  const hours = Math.round(mins / 60)
  if (hours < 24) return `${hours} 小时后`
  return `${Math.round(hours / 24)} 天后`
}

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
          <p className="page-subtitle">结合遗忘曲线展示每个错词的记忆保持率与下次复习时间</p>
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
                  <th>记忆保持率</th>
                  <th>下次复习</th>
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
                    <td>
                      <span
                        className={`badge ${
                          it.retention >= 70 ? 'badge-green' : it.retention >= 40 ? 'badge-blue' : 'badge-red'
                        }`}
                      >
                        {it.retention}%
                      </span>
                    </td>
                    <td style={{ fontSize: 12, color: it.is_due ? 'var(--danger)' : 'var(--text-muted)' }}>
                      {formatReviewTime(it.next_review_at, it.is_due)}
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
