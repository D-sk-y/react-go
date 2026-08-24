import { useEffect, useRef, useState } from 'react'
import { authFetch } from '../../utils/auth'
import '../css/UserView.css'

interface Member {
  id: number
  name: string
  avatar: string
  genre: string
  preference: string
}

// interface DetailContent {
//   member_id: number
//   content: string
// }

export default function UserView() {
  const [members, setMembers] = useState<Member[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')

  // 编辑/新建弹窗状态
  const [editing, setEditing] = useState<Member | null>(null)
  const [isCreate, setIsCreate] = useState(false)
  // 表单字段
  const [formName, setFormName] = useState('')
  const [formAvatar, setFormAvatar] = useState('')
  const [formGenre, setFormGenre] = useState('')
  const [formPreference, setFormPreference] = useState('')
  const [formDetail, setFormDetail] = useState('')
  const [uploading, setUploading] = useState(false)
  const [saving, setSaving] = useState(false)
  const fileInputRef = useRef<HTMLInputElement>(null)

  // 拉取我创建的角色
  const loadMembers = async () => {
    setLoading(true)
    setError('')
    try {
      const res = await authFetch('/api/v1/members/mine')
      if (!res.ok) {
        setError(`加载失败（${res.status}）`)
        return
      }
      const data = await res.json()
      setMembers(data?.data ?? [])
    } catch {
      setError('网络错误')
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    void loadMembers()
  }, [])

  // 打开新建弹窗
  const handleCreate = () => {
    setIsCreate(true)
    setEditing(null)
    setFormName('')
    setFormAvatar('')
    setFormGenre('')
    setFormPreference('')
    setFormDetail('')
  }

  // 打开编辑弹窗：先拉详情介绍
  const handleEdit = async (m: Member) => {
    setIsCreate(false)
    setEditing(m)
    setFormName(m.name)
    setFormAvatar(m.avatar)
    setFormGenre(m.genre)
    setFormPreference(m.preference)
    setFormDetail('')
    // 异步拉详情介绍
    try {
      const res = await authFetch(`/api/v1/members/${m.id}/detail`)
      if (res.ok) {
        const data = await res.json()
        setFormDetail(data?.data?.content ?? '')
      }
    } catch {
      // 忽略，使用空字符串
    }
  }

  // 上传头像
  const handleUpload = async (file: File) => {
    setUploading(true)
    try {
      const fd = new FormData()
      fd.append('file', file)
      const res = await authFetch('/api/v1/upload', {
        method: 'POST',
        body: fd,
      })
      if (!res.ok) {
        const data = await res.json().catch(() => ({}))
        alert(data?.message ?? `上传失败（${res.status}）`)
        return
      }
      const data = await res.json()
      if (data?.url) setFormAvatar(data.url)
    } catch {
      alert('上传网络错误')
    } finally {
      setUploading(false)
    }
  }

  // 保存（新建或更新）
  const handleSave = async () => {
    if (!formName.trim()) {
      alert('名称不能为空')
      return
    }
    setSaving(true)
    try {
      const payload = {
        name: formName.trim(),
        avatar: formAvatar,
        genre: formGenre,
        preference: formPreference,
      }
      let memberId: number
      if (isCreate) {
        const res = await authFetch('/api/v1/members', {
          method: 'POST',
          body: JSON.stringify(payload),
        })
        if (!res.ok) {
          const data = await res.json().catch(() => ({}))
          alert(data?.message ?? `创建失败（${res.status}）`)
          return
        }
        const data = await res.json()
        memberId = data?.data?.id
        // 新建后若有详情介绍，再保存详情
        if (formDetail.trim() && memberId) {
          await authFetch(`/api/v1/members/${memberId}/detail`, {
            method: 'PUT',
            body: JSON.stringify({ content: formDetail }),
          })
        }
      } else if (editing) {
        const res = await authFetch(`/api/v1/members/${editing.id}`, {
          method: 'PUT',
          body: JSON.stringify(payload),
        })
        if (!res.ok) {
          const data = await res.json().catch(() => ({}))
          alert(data?.message ?? `更新失败（${res.status}）`)
          return
        }
        memberId = editing.id
        // 保存详情介绍
        await authFetch(`/api/v1/members/${memberId}/detail`, {
          method: 'PUT',
          body: JSON.stringify({ content: formDetail }),
        })
      }
      setEditing(null)
      await loadMembers()
    } catch {
      alert('保存网络错误')
    } finally {
      setSaving(false)
    }
  }

  const handleDelete = async (m: Member) => {
    if (!confirm(`确认删除「${m.name}」？详情介绍也会一并删除。`)) return
    try {
      const res = await authFetch(`/api/v1/members/${m.id}`, { method: 'DELETE' })
      if (!res.ok) {
        const data = await res.json().catch(() => ({}))
        alert(data?.message ?? `删除失败（${res.status}）`)
        return
      }
      await loadMembers()
    } catch {
      alert('删除网络错误')
    }
  }

  const closeEditor = () => {
    setEditing(null)
    setIsCreate(false)
  }

  if (loading) return <div className="user-loading">加载中…</div>
  if (error) return <div className="user-error">{error}</div>

  return (
    <div className="user-view">
      <div className="user-view-header">
        <h3>我的角色</h3>
        <button className="user-create-btn" onClick={handleCreate}>+ 新建角色</button>
      </div>

      {members.length === 0 ? (
        <div className="user-empty">还没有创建任何角色，点「新建角色」开始吧。</div>
      ) : (
        <div className="user-table-wrap">
        <table className="user-table">
          <thead>
            <tr>
              <th>头像</th>
              <th>名称</th>
              <th>流派</th>
              <th>喜好</th>
              <th>操作</th>
            </tr>
          </thead>
          <tbody>
            {members.map((m) => (
              <tr key={m.id}>
                <td>
                  {m.avatar ? (
                    <img src={m.avatar} alt={m.name} className="user-avatar" />
                  ) : (
                    <div className="user-avatar user-avatar-placeholder">
                      {m.name?.charAt(0).toUpperCase()}
                    </div>
                  )}
                </td>
                <td>{m.name}</td>
                <td>{m.genre || '—'}</td>
                <td>{m.preference || '—'}</td>
                <td>
                  <button className="user-action-btn" onClick={() => handleEdit(m)}>编辑</button>
                  <button
                    className="user-action-btn danger"
                    onClick={() => handleDelete(m)}
                  >删除</button>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
        </div>
      )}

      {/* 编辑/新建弹窗 */}
      {(editing || isCreate) && (
        <div className="user-editor-mask" onClick={closeEditor}>
          <div className="user-editor" onClick={(e) => e.stopPropagation()}>
            <div className="user-editor-header">
              <h3>{isCreate ? '新建角色' : '编辑角色'}</h3>
              <button className="user-editor-close" onClick={closeEditor}>×</button>
            </div>
            <div className="user-editor-body">
              {/* 头像 */}
              <div className="user-field">
                <label>头像</label>
                <div className="user-avatar-row">
                  {formAvatar ? (
                    <img src={formAvatar} alt="预览" className="user-avatar preview" />
                  ) : (
                    <div className="user-avatar user-avatar-placeholder preview">?</div>
                  )}
                  <input
                    ref={fileInputRef}
                    type="file"
                    accept="image/*"
                    style={{ display: 'none' }}
                    onChange={(e) => {
                      const f = e.target.files?.[0]
                      if (f) void handleUpload(f)
                      e.target.value = ''
                    }}
                  />
                  <button
                    type="button"
                    className="user-upload-btn"
                    disabled={uploading}
                    onClick={() => fileInputRef.current?.click()}
                  >
                    {uploading ? '上传中…' : '上传图片'}
                  </button>
                  {formAvatar && (
                    <button
                      type="button"
                      className="user-clear-btn"
                      onClick={() => setFormAvatar('')}
                    >清除</button>
                  )}
                </div>
              </div>
              {/* 名称 */}
              <div className="user-field">
                <label>名称</label>
                <input
                  type="text"
                  value={formName}
                  onChange={(e) => setFormName(e.target.value)}
                  placeholder="必填"
                />
              </div>
              {/* 流派 */}
              <div className="user-field">
                <label>流派</label>
                <input
                  type="text"
                  value={formGenre}
                  onChange={(e) => setFormGenre(e.target.value)}
                  placeholder="如：九剑/九剑/无名"
                />
              </div>
              {/* 喜好 */}
              <div className="user-field">
                <label>喜好</label>
                <input
                  type="text"
                  value={formPreference}
                  onChange={(e) => setFormPreference(e.target.value)}
                  placeholder="如：💰/💰/💰"
                />
              </div>
              {/* 详情介绍 */}
              <div className="user-field">
                <label>详情介绍</label>
                <textarea
                  value={formDetail}
                  onChange={(e) => setFormDetail(e.target.value)}
                  rows={6}
                  placeholder="角色的背景故事、性格、能力等长文本介绍…"
                />
              </div>
            </div>
            <div className="user-editor-footer">
              <button className="user-cancel-btn" onClick={closeEditor}>取消</button>
              <button className="user-save-btn" disabled={saving} onClick={handleSave}>
                {saving ? '保存中…' : '保存'}
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  )
}
