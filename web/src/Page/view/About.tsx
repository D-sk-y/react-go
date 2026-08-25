import { Descriptions } from 'antd'

export default function About() {
  return (
    <Descriptions column={1}>
      <Descriptions.Item label="项目">测试平台</Descriptions.Item>
      <Descriptions.Item label="技术栈">React 19 + Vite + Ant Design + Go + Gin + MySQL</Descriptions.Item>
      <Descriptions.Item label="说明">测试全栈开发</Descriptions.Item>
      <Descriptions.Item label="作者"> 亓十弍</Descriptions.Item>
      <Descriptions.Item label="联系方式"> 1943550176</Descriptions.Item>
    </Descriptions>
  )
}
