import { AlertCircle, BookMarked, GraduationCap, Play, Search } from 'lucide-react'
import { useEffect, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { apiRequest, StudentOverview } from '../api/client'
import { useAuth } from '../context/AuthContext'

export function StudentHome() {
  const { user } = useAuth()
  const navigate = useNavigate()
  const [data, setData] = useState<StudentOverview | null>(null)
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    apiRequest<StudentOverview>('/api/study/overview').then((res) => {
      if (res.ok && res.data) setData(res.data)
      setLoading(false)
    })
  }, [])

  const accuracy =
    data && data.total_correct + data.total_wrong > 0
      ? Math.round((data.total_correct / (data.total_correct + data.total_wrong)) * 100)
      : 0

  return (
    <div>
      <section className="hero-banner">
        <div>
          <h1 className="hero-banner-title">你好，{user?.name}</h1>
          <p className="hero-banner-sub">
            {data?.mistake_count
              ? `当前有 ${data.mistake_count} 个错词待巩固，建议优先完成老师任务或错题复习。`
              : '保持每天一小步，随时开始今日单词练习。'}
          </p>
        </div>
        <button className="hero-cta" onClick={() => navigate('/study')}>
          <Play size={16} />
          立即开始背单词
        </button>
      </section>

      <div className="grid-3" style={{ marginBottom: 22 }}>
        <div className="action-card" onClick={() => navigate('/study')}>
          <span className="action-icon" style={{ background: 'var(--primary-soft)', color: 'var(--primary)' }}>
            <GraduationCap size={23} />
          </span>
          <div style={{ flex: 1 }}>
            <div style={{ fontSize: 17, fontWeight: 700 }}>背单词</div>
            <div style={{ fontSize: 13, color: 'var(--text-muted)', marginTop: 3 }}>
              随机练习、错题复习与老师任务
            </div>
          </div>
          <div className="action-card-arrow" style={{ fontSize: 13, fontWeight: 600, color: 'var(--primary)' }}>
            开始练习 →
          </div>
        </div>

        <div className="action-card" onClick={() => navigate('/mistakes')}>
          <span className="action-icon" style={{ background: 'var(--danger-soft)', color: 'var(--danger)' }}>
            <AlertCircle size={23} />
          </span>
          <div style={{ flex: 1 }}>
            <div style={{ fontSize: 17, fontWeight: 700 }}>错题本</div>
            <div style={{ fontSize: 13, color: 'var(--text-muted)', marginTop: 3 }}>
              共 {data?.mistake_count ?? 0} 个错词等待巩固
            </div>
          </div>
          <div className="action-card-arrow" style={{ fontSize: 13, fontWeight: 600, color: 'var(--danger)' }}>
            查看错题 →
          </div>
        </div>

        <div className="action-card" onClick={() => navigate('/words')}>
          <span className="action-icon" style={{ background: 'var(--success-soft)', color: 'var(--success)' }}>
            <Search size={23} />
          </span>
          <div style={{ flex: 1 }}>
            <div style={{ fontSize: 17, fontWeight: 700 }}>所有单词</div>
            <div style={{ fontSize: 13, color: 'var(--text-muted)', marginTop: 3 }}>
              按词性、错题与分配范围筛选
            </div>
          </div>
          <div className="action-card-arrow" style={{ fontSize: 13, fontWeight: 600, color: 'var(--success)' }}>
            浏览词库 ({data?.total_words ?? 0}) →
          </div>
        </div>
      </div>

      <div className="grid-4" style={{ marginBottom: 22 }}>
        <div className="stat-card">
          <div className="stat-label">词库总数</div>
          <div className="stat-value">{data?.total_words ?? 0}</div>
        </div>
        <div className="stat-card">
          <div className="stat-label">累计练习轮数</div>
          <div className="stat-value">{data?.session_count ?? 0}</div>
        </div>
        <div className="stat-card">
          <div className="stat-label">总体正确率</div>
          <div className="stat-value" style={{ color: accuracy >= 80 ? 'var(--success)' : undefined }}>
            {accuracy}%
          </div>
        </div>
        <div className="stat-card">
          <div className="stat-label">待复习错词</div>
          <div className="stat-value" style={{ color: (data?.mistake_count ?? 0) > 0 ? 'var(--danger)' : undefined }}>
            {data?.mistake_count ?? 0}
          </div>
        </div>
      </div>

      <div className="grid-2">
        <div className="card">
          <div style={{ display: 'flex', alignItems: 'center', gap: 8, marginBottom: 14 }}>
            <BookMarked size={18} color="var(--primary)" />
            <h3 style={{ margin: 0, fontSize: 16 }}>老师分配的近期任务</h3>
          </div>
          {loading ? (
            <div className="empty-state">加载中...</div>
          ) : !data?.assignments.length ? (
            <div className="empty-state">暂无老师分配的任务</div>
          ) : (
            <div style={{ display: 'flex', flexDirection: 'column', gap: 10 }}>
              {data.assignments.map((a) => (
                <div
                  key={a.id}
                  style={{
                    display: 'flex',
                    justifyContent: 'space-between',
                    alignItems: 'center',
                    gap: 10,
                    padding: '12px 14px',
                    borderRadius: 12,
                    border: '1px solid var(--border)',
                    background: 'var(--surface-hover)',
                  }}
                >
                  <div style={{ minWidth: 0 }}>
                    <div style={{ fontWeight: 600, fontSize: 14 }}>{a.title}</div>
                    <div style={{ fontSize: 12, color: 'var(--text-muted)', marginTop: 2 }}>
                      {a.teacher_name} · {a.word_count} 词 {a.due_date ? `· 截止 ${a.due_date}` : ''}
                    </div>
                  </div>
                  <button
                    className="btn btn-primary btn-sm"
                    onClick={() => navigate(`/study?mode=assignment:${a.id}`)}
                  >
                    <Play size={13} />
                    去背诵
                  </button>
                </div>
              ))}
            </div>
          )}
        </div>

        <div className="card">
          <h3 style={{ margin: '0 0 14px', fontSize: 16 }}>最近背诵记录</h3>
          {loading ? (
            <div className="empty-state">加载中...</div>
          ) : !data?.recent_records.length ? (
            <div className="empty-state">还没有练习记录，去背第一组单词吧</div>
          ) : (
            <div className="table-wrap">
              <table>
                <thead>
                  <tr>
                    <th>范围</th>
                    <th>对 / 错</th>
                    <th>时间</th>
                  </tr>
                </thead>
                <tbody>
                  {data.recent_records.map((r) => (
                    <tr key={r.id}>
                      <td>{r.range}</td>
                      <td>
                        <span className="badge badge-green">{r.cc} 对</span>{' '}
                        <span className="badge badge-red">{r.ic} 错</span>
                      </td>
                      <td style={{ fontSize: 12, color: 'var(--text-muted)', whiteSpace: 'nowrap' }}>
                        {new Date(r.created_at).toLocaleString()}
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </div>
      </div>
    </div>
  )
}
