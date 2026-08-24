import { useEffect, useState } from 'react'
import { authFetch } from '../../utils/auth'
import '../css/MemberView.css'

interface Member {
  id: number
  name: string
  avatar: string
  genre: string
  preference: string
}

export default function MemberView() {
  const [members, setMembers] = useState<Member[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')

  useEffect(() => {
    void (async () => {
      try {
        const res = await authFetch('/api/v1/members')
        if (!res.ok) {
          setError(`加载失败（${res.status}）`)
          return
        }
        const data = await res.json()
        setMembers(data?.data ?? [])
      } catch (e) {
        setError('网络错误')
      } finally {
        setLoading(false)
      }
    })()
  }, [])

  // 详情跳转：详情页尚未实现，先用 alert 提示并打印 id
  const handleDetail = (m: Member) => {
    // TODO: 接入路由后改为 navigate(`/members/${m.id}`)
    alert(`查看成员 #${m.id} 详情：${m.name}\n（详情页待实现）`)
  }

  if (loading) {
    return <div className="member-loading">加载中…</div>
  }
  if (error) {
    return <div className="member-error">{error}</div>
  }
  if (members.length === 0) {
    return <div className="member-empty">暂无成员数据</div>
  }

  return (
    <div className="member-table-wrap">
    <table className="member-table">
      <thead>
        <tr>
          <th>头像</th>
          <th>名称</th>
          <th>流派</th>
          <th>喜好</th>
          <th>详情</th>
        </tr>
      </thead>
      <tbody>
        {members.map((m) => (
          <tr key={m.id}>
            <td>
              {m.avatar ? (
                <img
                  src={m.avatar}
                  alt={m.name}
                  className="member-avatar"
                />
              ) : (
                <div className="member-avatar member-avatar-placeholder">
                  {m.name?.charAt(0).toUpperCase()}
                </div>
              )}
            </td>
            <td>{m.name}</td>
            <td>{m.genre || '—'}</td>
            <td>{m.preference || '—'}</td>
            <td>
              <button
                className="member-detail-btn"
                onClick={() => handleDetail(m)}
              >
                查看详情
              </button>
            </td>
          </tr>
        ))}
      </tbody>
    </table>
    </div>
  )
}
