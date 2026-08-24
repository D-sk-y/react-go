package entity

import "time"

// MemberDetail 成员详情介绍（对应 member_detail 表，与 member 一对一）
// 单独建表：详情可能为长文本，与基础信息分离便于独立读写与扩展
type MemberDetail struct {
	MemberID  int       `json:"member_id"`
	Content   string    `json:"content"`
	UpdatedAt time.Time `json:"updated_at"`
}

func NewMemberDetail(memberID int, content string) *MemberDetail {
	return &MemberDetail{MemberID: memberID, Content: content}
}

func (d *MemberDetail) GetContent() string { return d.Content }
