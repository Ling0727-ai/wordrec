import { CheckCircle2, LogOut, RotateCcw, ArrowRight } from 'lucide-react'
import { useCallback, useEffect, useState } from 'react'
import { Link, useNavigate, useSearchParams } from 'react-router-dom'
import { apiRequest, SessionWord } from '../api/client'

interface SingleAnswerResult {
  record_id: number
  cc: number
  ic: number
}

export function StudyPage() {
  const navigate = useNavigate()
  const [searchParams, setSearchParams] = useSearchParams()
  const modeParam = searchParams.get('mode') || 'all'
  const [rangeLabel, setRangeLabel] = useState('')
  const [words, setWords] = useState<SessionWord[]>([])
  const [idx, setIdx] = useState(0)
  const [selectedWrong, setSelectedWrong] = useState<string | null>(null)
  const [recordId, setRecordId] = useState(0)
  const [answeredCount, setAnsweredCount] = useState(0)
  const [saving, setSaving] = useState(false)
  const [exhausted, setExhausted] = useState(false)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')

  const fetchBatch = useCallback(async (targetMode: string, resetStats: boolean) => {
    if (resetStats) {
      setLoading(true)
      setRecordId(0)
      setAnsweredCount(0)
      setExhausted(false)
    }
    setError('')
    setSelectedWrong(null)
    const batchSize = targetMode === 'all' ? 20 : 50
    const res = await apiRequest<{ range: string; words: SessionWord[] }>(
      `/api/study/session?mode=${encodeURIComponent(targetMode)}&limit=${batchSize}`,
    )
    if (res.ok && res.data) {
      setRangeLabel(res.data.range)
      setWords(res.data.words)
      setIdx(0)
    } else {
      setError(res.error || '无法加载练习词单')
    }
    setLoading(false)
  }, [])

  useEffect(() => {
    void fetchBatch(modeParam, true)
  }, [fetchBatch, modeParam])

  const current = words[idx]

  const nextWord = useCallback(async () => {
    setSelectedWrong(null)
    if (idx + 1 < words.length) {
      setIdx(idx + 1)
      return
    }
    if (modeParam === 'all') {
      await fetchBatch(modeParam, false)
      return
    }
    setExhausted(true)
  }, [fetchBatch, idx, modeParam, words.length])

  const chooseOption = useCallback(
    async (opt: string) => {
      if (!current || selectedWrong !== null || saving) return
      const correct = opt === current.trans
      setSaving(true)

      if (!correct) {
        setSelectedWrong(opt)
      }

      const res = await apiRequest<SingleAnswerResult>('/api/study/answer', {
        method: 'POST',
        body: JSON.stringify({
          record_id: recordId,
          range: rangeLabel || '词库练习',
          wid: current.id,
          correct,
        }),
      })
      setSaving(false)

      if (res.ok && res.data) {
        setRecordId(res.data.record_id)
        setAnsweredCount(res.data.cc + res.data.ic)
      } else {
        setError(res.error || '保存答题进度失败')
        if (correct) return
      }

      // Only pause and show feedback when wrong; auto-advance on correct
      if (correct) {
        await nextWord()
      }
    },
    [current, nextWord, rangeLabel, recordId, saving, selectedWrong],
  )

  // Keyboard shortcuts: 1-4 to pick option, Enter/Space to continue after wrong answer
  useEffect(() => {
    const onKeyDown = (e: KeyboardEvent) => {
      if (exhausted || loading || !current) return
      if (selectedWrong === null && ['1', '2', '3', '4'].includes(e.key)) {
        const optionIdx = Number(e.key) - 1
        if (current.options[optionIdx]) {
          e.preventDefault()
          void chooseOption(current.options[optionIdx])
        }
      } else if (selectedWrong !== null && (e.key === 'Enter' || e.key === ' ')) {
        e.preventDefault()
        void nextWord()
      }
    }
    window.addEventListener('keydown', onKeyDown)
    return () => window.removeEventListener('keydown', onKeyDown)
  }, [chooseOption, current, exhausted, loading, nextWord, selectedWrong])

  const changeMode = (m: string) => {
    setSearchParams({ mode: m })
  }

  return (
    <div>
      <div className="page-header">
        <div>
          <h1 className="page-title">背单词</h1>
          <p className="page-subtitle">答对自动进入下一词，答错停留提示并记入错题本</p>
        </div>
        <div className="toolbar" style={{ marginBottom: 0 }}>
          <select
            className="select"
            style={{ width: 'auto' }}
            value={modeParam}
            onChange={(e) => changeMode(e.target.value)}
          >
            <option value="all">词库练习</option>
            <option value="assigned">老师分配词汇</option>
            <option value="mistakes">错题本复习</option>
            {modeParam.startsWith('assignment:') && <option value={modeParam}>当前指定任务</option>}
          </select>
          <button className="btn btn-outline" onClick={() => navigate('/')}>
            <LogOut size={15} />
            结束并返回
          </button>
        </div>
      </div>

      {error && <div className="alert alert-error">{error}</div>}

      {loading ? (
        <div className="card empty-state">正在准备单词...</div>
      ) : exhausted ? (
        <div className="study-card" style={{ textAlign: 'center' }}>
          <CheckCircle2 size={52} color="var(--success)" />
          <h2 style={{ margin: '14px 0 6px' }}>当前范围已过完一遍</h2>
          <p style={{ color: 'var(--text-muted)', marginBottom: 24 }}>
            本次共背 {answeredCount} 词，记录已实时保存
          </p>
          <div style={{ display: 'flex', justifyContent: 'center', gap: 10, flexWrap: 'wrap' }}>
            <button className="btn btn-primary" onClick={() => fetchBatch(modeParam, true)}>
              <RotateCcw size={15} />
              再过一遍
            </button>
            <Link to="/mistakes" className="btn btn-outline">
              查看错题本
            </Link>
            <Link to="/" className="btn btn-outline">
              返回主页
            </Link>
          </div>
        </div>
      ) : !current ? (
        <div className="card empty-state">
          <p>当前模式下暂无可练习的单词。</p>
          <button className="btn btn-primary" onClick={() => changeMode('all')}>
            切换到词库练习
          </button>
        </div>
      ) : (
        <div className="study-card">
          <div
            style={{
              display: 'flex',
              justifyContent: 'space-between',
              alignItems: 'center',
              fontSize: 13,
              color: 'var(--text-muted)',
              marginBottom: 8,
            }}
          >
            <span>已背 <strong>{answeredCount}</strong> 词</span>
            <span className="badge badge-gray">实时记录</span>
          </div>

          <div className="study-word">{current.word}</div>
          <div style={{ textAlign: 'center', color: 'var(--text-muted)', fontSize: 13 }}>
            {current.pos ? <span className="badge badge-blue">{current.pos}</span> : '请选择正确释义'}
          </div>

          <div className="option-grid">
            {current.options.map((opt, i) => {
              let cls = 'option-btn'
              if (selectedWrong !== null) {
                if (opt === current.trans) cls += ' correct'
                else if (opt === selectedWrong) cls += ' wrong'
              }
              return (
                <button
                  key={opt}
                  className={cls}
                  disabled={selectedWrong !== null || saving}
                  onClick={() => void chooseOption(opt)}
                >
                  <span className="option-key">{i + 1}</span>
                  <span>{opt}</span>
                </button>
              )
            })}
          </div>

          {selectedWrong !== null && (
            <div style={{ marginTop: 22, display: 'flex', justifyContent: 'space-between', alignItems: 'center', gap: 10 }}>
              <span style={{ fontSize: 14, fontWeight: 600, color: 'var(--danger)' }}>
                答错了，已记入错题本
              </span>
              <button className="btn btn-primary" onClick={() => void nextWord()}>
                下一词
                <ArrowRight size={15} />
              </button>
            </div>
          )}
        </div>
      )}
    </div>
  )
}
