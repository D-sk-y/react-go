package entity

import "time"

// Member 成员实体（对应 member 表）
// 用于成员列表展示：头像 / 名称 / 流派 / 喜好
type Member struct {
	ID          int       `json:"id"`
	Name        string    `json:"name"`
	Avatar      string    `json:"avatar"`
	Genre       string    `json:"genre"`
	Preference  string    `json:"preference"`
	CreatedBy   int       `json:"created_by"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func NewMember(name string) *Member {
	return &Member{ID: -1, Name: name}
}

func (m *Member) GetID() int            { return m.ID }
func (m *Member) GetName() string       { return m.Name }
func (m *Member) GetAvatar() string     { return m.Avatar }
func (m *Member) GetGenre() string      { return m.Genre }
func (m *Member) GetPreference() string { return m.Preference }
func (m *Member) GetCreatedBy() int     { return m.CreatedBy }

// BelongsTo 判断该成员是否由指定用户创建（用于权限校验）
func (m *Member) BelongsTo(userID int) bool {
	return m.CreatedBy == userID
}
