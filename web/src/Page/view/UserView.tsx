import { useEffect, useState } from 'react'
import { Table, Button, Modal, Form, Input, Upload, Avatar, Popconfirm, message, Space, Empty } from 'antd'
import type { TableProps } from 'antd'
import { PlusOutlined, UploadOutlined, DeleteOutlined, EditOutlined } from '@ant-design/icons'
import { authFetch } from '../../utils/auth'

interface Member {
  id: number
  name: string
  avatar: string
  genre: string
  preference: string
}

interface UserViewProps {
  isGuest?: boolean
}

export default function UserView({ isGuest = false }: UserViewProps = {}) {
  const [members, setMembers] = useState<Member[]>([])
  const [loading, setLoading] = useState(true)
  const [modalOpen, setModalOpen] = useState(false)
  const [isCreate, setIsCreate] = useState(false)
  const [editing, setEditing] = useState<Member | null>(null)
  const [saving, setSaving] = useState(false)
  const [avatarUrl, setAvatarUrl] = useState('')
  const [form] = Form.useForm()
  const nameValue = Form.useWatch('name', form) as string | undefined

  // 拉取我创建的角色
  const loadMembers = async () => {
    setLoading(true)
    try {
      const res = await authFetch('/api/v1/members/mine')
      if (!res.ok) {
        message.error(`加载失败（${res.status}）`)
        return
      }
      const data = await res.json()
      setMembers(data?.data ?? [])
    } catch {
      message.error('网络错误')
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    // 游客模式无需拉取（接口需鉴权）
    if (isGuest) {
      setLoading(false)
      return
    }
    void loadMembers()
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  // 打开新建弹窗
  const openCreate = () => {
    setIsCreate(true)
    setEditing(null)
    setAvatarUrl('')
    form.resetFields()
    setModalOpen(true)
  }

  // 打开编辑弹窗：先拉详情介绍
  const openEdit = async (m: Member) => {
    setIsCreate(false)
    setEditing(m)
    setAvatarUrl(m.avatar)
    form.setFieldsValue({ name: m.name, genre: m.genre, preference: m.preference, detail: '' })
    setModalOpen(true)
    try {
      const res = await authFetch(`/api/v1/members/${m.id}/detail`)
      if (res.ok) {
        const data = await res.json()
        form.setFieldValue('detail', data?.data?.content ?? '')
      }
    } catch {
      // 忽略，使用空字符串
    }
  }

  // 上传头像：beforeUpload 返回 false 阻止 antd 自动上传，由我们手动处理
  const handleUpload = async (file: File) => {
    const fd = new FormData()
    fd.append('file', file)
    try {
      const res = await authFetch('/api/v1/upload', { method: 'POST', body: fd })
      if (!res.ok) {
        const data = await res.json().catch(() => ({}))
        message.error(data?.message ?? `上传失败（${res.status}）`)
        return false
      }
      const data = await res.json()
      if (data?.url) setAvatarUrl(data.url)
    } catch {
      message.error('上传网络错误')
    }
    return false
  }

  // 保存（新建或更新）
  const handleSave = async () => {
    let values: Record<string, string>
    try {
      values = await form.validateFields()
    } catch {
      return // 校验失败
    }
    setSaving(true)
    try {
      const payload = {
        name: values.name.trim(),
        avatar: avatarUrl,
        genre: values.genre ?? '',
        preference: values.preference ?? '',
      }
      let memberId: number
      if (isCreate) {
        const res = await authFetch('/api/v1/members', {
          method: 'POST',
          body: JSON.stringify(payload),
        })
        if (!res.ok) {
          const data = await res.json().catch(() => ({}))
          message.error(data?.message ?? `创建失败（${res.status}）`)
          return
        }
        const data = await res.json()
        memberId = data?.data?.id
        if (values.detail?.trim() && memberId) {
          await authFetch(`/api/v1/members/${memberId}/detail`, {
            method: 'PUT',
            body: JSON.stringify({ content: values.detail }),
          })
        }
      } else if (editing) {
        const res = await authFetch(`/api/v1/members/${editing.id}`, {
          method: 'PUT',
          body: JSON.stringify(payload),
        })
        if (!res.ok) {
          const data = await res.json().catch(() => ({}))
          message.error(data?.message ?? `更新失败（${res.status}）`)
          return
        }
        memberId = editing.id
        await authFetch(`/api/v1/members/${memberId}/detail`, {
          method: 'PUT',
          body: JSON.stringify({ content: values.detail ?? '' }),
        })
      }
      setModalOpen(false)
      message.success(isCreate ? '创建成功' : '更新成功')
      await loadMembers()
    } catch {
      message.error('保存网络错误')
    } finally {
      setSaving(false)
    }
  }

  const handleDelete = async (m: Member) => {
    try {
      const res = await authFetch(`/api/v1/members/${m.id}`, { method: 'DELETE' })
      if (!res.ok) {
        const data = await res.json().catch(() => ({}))
        message.error(data?.message ?? `删除失败（${res.status}）`)
        return
      }
      message.success('删除成功')
      await loadMembers()
    } catch {
      message.error('删除网络错误')
    }
  }

  if (isGuest) {
    return <Empty description="游客模式仅供浏览，请登录后管理角色。" />
  }

  const columns: TableProps<Member>['columns'] = [
    {
      title: '头像',
      dataIndex: 'avatar',
      key: 'avatar',
      render: (avatar: string, record: Member) =>
        avatar ? (
          <Avatar src={avatar} size={40} />
        ) : (
          <Avatar size={40} style={{ background: '#4453a8' }}>
            {record.name?.charAt(0).toUpperCase()}
          </Avatar>
        ),
    },
    { title: '名称', dataIndex: 'name', key: 'name' },
    { title: '流派', dataIndex: 'genre', key: 'genre', render: (v: string) => v || '—' },
    { title: '喜好', dataIndex: 'preference', key: 'preference', render: (v: string) => v || '—' },
    {
      title: '操作',
      key: 'action',
      render: (_: unknown, record: Member) => (
        <Space>
          <Button type="link" size="small" icon={<EditOutlined />} onClick={() => openEdit(record)}>
            编辑
          </Button>
          <Popconfirm
            title={`确认删除「${record.name}」？`}
            description="详情介绍也会一并删除"
            onConfirm={() => handleDelete(record)}
          >
            <Button type="link" size="small" danger icon={<DeleteOutlined />}>
              删除
            </Button>
          </Popconfirm>
        </Space>
      ),
    },
  ]

  return (
    <div>
      <div
        style={{
          marginBottom: 16,
          display: 'flex',
          justifyContent: 'space-between',
          alignItems: 'center',
        }}
      >
        <h3 style={{ margin: 0 }}>我的角色</h3>
        <Button type="primary" icon={<PlusOutlined />} onClick={openCreate}>
          新建角色
        </Button>
      </div>

      <Table
        rowKey="id"
        columns={columns}
        dataSource={members}
        loading={loading}
        pagination={false}
        scroll={{ x: 480 }}
      />

      <Modal
        title={isCreate ? '新建角色' : '编辑角色'}
        open={modalOpen}
        onOk={handleSave}
        onCancel={() => setModalOpen(false)}
        confirmLoading={saving}
        okText="保存"
        cancelText="取消"
        destroyOnClose
      >
        <Form form={form} layout="vertical" preserve={false}>
          <Form.Item label="头像">
            <Space>
              <Avatar src={avatarUrl} size={48} style={{ background: '#4453a8' }}>
                {nameValue?.charAt(0).toUpperCase()}
              </Avatar>
              <Upload accept="image/*" showUploadList={false} beforeUpload={handleUpload}>
                <Button icon={<UploadOutlined />}>上传图片</Button>
              </Upload>
              {avatarUrl && (
                <Button type="link" onClick={() => setAvatarUrl('')}>
                  清除
                </Button>
              )}
            </Space>
          </Form.Item>
          <Form.Item label="名称" name="name" rules={[{ required: true, message: '名称不能为空' }]}>
            <Input placeholder="必填" />
          </Form.Item>
          <Form.Item label="流派" name="genre">
            <Input placeholder="如：九剑/无名" />
          </Form.Item>
          <Form.Item label="喜好" name="preference">
            <Input placeholder="如：💰" />
          </Form.Item>
          <Form.Item label="详情介绍" name="detail">
            <Input.TextArea rows={4} placeholder="角色的背景故事、性格、能力等长文本介绍…" />
          </Form.Item>
        </Form>
      </Modal>
    </div>
  )
}
