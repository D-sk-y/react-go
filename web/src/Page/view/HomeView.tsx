import { useEffect, useState } from 'react'
import { Card, Descriptions, Empty, Tag, Progress, Row, Col, Spin } from 'antd'
import { authFetch } from '../../utils/auth'

interface HomeViewProps {
  isGuest?: boolean
  me?: { username: string; email: string } | null
}

interface SystemUsage {
  cpuUsage: number
  memoryUsage: number
  diskUsage: number
}

interface UserCount {
  totalUsers: number
  totalMembers: number
}

export default function HomeView({ isGuest = false, me }: HomeViewProps = {}) {
  const [usage, setUsage] = useState<SystemUsage | null>(null)
  const [userCount, setUserCount] = useState<UserCount | null>(null)
  const [totalMembers, setTotalMembers] = useState<number | null>(null)
  const [loading, setLoading] = useState(true)

  // 进入界面时拉取一次系统用量（后端定时采集，这里只取快照，不轮询）
  useEffect(() => {
    void (async () => {
      try {
        const res = await authFetch('/api/v1/system/usage')
        if (res.ok) {
          const data = await res.json()
          setUsage(data?.data ?? null)
        }
      } catch {
        // 忽略，保持 null 显示占位
      } finally {
        setLoading(false)
      }
    })()
  }, [])

  const fmtPercent = (v?: number) => (v == null ? 0 : Math.round(v))

  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 16 }}>
      <Card title="欢迎">
        <p style={{ margin: 0, fontSize: 16 }}>
          欢迎来到 米奇妙妙屋
          {isGuest && <Tag color="purple" style={{ marginLeft: 8 }}>游客模式</Tag>}
        </p>
      </Card>

      <Card title="系统状态">
        {loading ? (
          <Spin />
        ) : usage ? (
          <Row gutter={[16, 16]}>
            <Col span={24} md={12}>
              <Row align="middle" gutter={8}>
                <Col flex="60px">CPU</Col>
                <Col flex="auto">
                  <Progress percent={fmtPercent(usage.cpuUsage)} status={usage.cpuUsage > 80 ? 'exception' : 'normal'} />
                </Col>
              </Row>
              <Row align="middle" gutter={8}>
                <Col flex="60px">内存</Col>
                <Col flex="auto">
                  <Progress percent={fmtPercent(usage.memoryUsage)} status={usage.memoryUsage > 80 ? 'exception' : 'normal'} />
                </Col>
              </Row>
              <Row align="middle" gutter={8}>
                <Col flex="60px">磁盘</Col>
                <Col flex="auto">
                  <Progress percent={fmtPercent(usage.diskUsage)} status={usage.diskUsage > 80 ? 'exception' : 'normal'} />
                </Col>
              </Row>
            </Col>
          </Row>
        ) : (
          <Empty description="无法获取系统用量" />
        )}
      </Card>

      <Card title="用户数量">
        <Descriptions column={1}>
          <Descriptions.Item label="总注册数">{userCount?.totalUsers}</Descriptions.Item>
          <Descriptions.Item label="总创建成员数">{userCount?.totalMembers}</Descriptions.Item>
        </Descriptions>
      </Card>

      {isGuest ? (
        <Card title="提示">
          <p style={{ margin: 0, color: '#8a8f9c' }}>
            当前为游客模式，仅可浏览公开内容。登录后可管理自己的角色。
          </p>
        </Card>
      ) : me ? (
        <Card title="当前用户">
          <Descriptions column={1}>
            <Descriptions.Item label="用户名">{me.username}</Descriptions.Item>
            <Descriptions.Item label="邮箱">{me.email}</Descriptions.Item>
          </Descriptions>
        </Card>
      ) : (
        <Card title="当前用户">
          <Empty description="加载中…" />
        </Card>
      )}
    </div>
  )
}
