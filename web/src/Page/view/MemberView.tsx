import { useEffect, useState } from 'react'
import { Table, Avatar, Button, message, Spin, Empty } from 'antd'
import type { TableProps } from 'antd'
import { authFetch } from '../../utils/auth'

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

  useEffect(() => {
    void (async () => {
      try {
        const res = await authFetch('/api/v1/members')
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
    })()
  }, [])

  // 详情跳转：详情页尚未实现，先用 message 提示并打印 id
  const handleDetail = (m: Member) => {
    // TODO: 接入路由后改为 navigate(`/members/${m.id}`)
    message.info(`查看成员 #${m.id} 详情：${m.name}（详情页待实现）`)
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
      title: '详情',
      key: 'detail',
      render: (_: unknown, record: Member) => (
        <Button type="link" onClick={() => handleDetail(record)}>
          查看详情
        </Button>
      ),
    },
  ]

  if (loading) return <Spin />
  if (members.length === 0) return <Empty description="暂无成员数据" />

  return (
    <Table
      rowKey="id"
      columns={columns}
      dataSource={members}
      pagination={{ pageSize: 10 }}
      scroll={{ x: 480 }}
    />
  )
}
