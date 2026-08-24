import '../css/About.css'

export default function About() {
  return (
    <div className="about-page">
      <h2 className="about-title">关于本软件</h2>
      <div className="about-card">
        <InfoItem label="版本：" value="V0.0.1" />
        <InfoItem label="更新日期：" value="2026-08-24" />
        <InfoItem label="作者：" value="亓十弍" />
        <InfoItem label="联系方式：" value="你猜😄" />
      </div>
      <div className="info-tip">欢迎提出建议，联系方式：如上</div>
    </div>
  )
}

function InfoItem({ label, value }: { label: string; value: string }) {
  return (
    <div className="info-item">
      <span className="info-item-label">{label}</span>
      <span className="info-item-value">{value}</span>
      {/* <hr className="info-item-br"></hr> */}
    </div>
  )
}
