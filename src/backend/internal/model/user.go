// Package model 定义数据模型（对应 specs/20-design.md 四、数据模型）。
package model

import (
	"time"

	"github.com/google/uuid"
)

// User 用户实体（对应 specs/20-design.md 4.1 User）
// 多租户隔离：所有查询强制带 user_id 条件（硬规则#12）
type User struct {
	ID        string    `json:"id"`
	Phone     string    `json:"-"`          // hashed，不返回客户端
	Nickname  string    `json:"nickname"`
	AvatarURL string    `json:"avatar_url"`
	BirthDate time.Time `json:"birth_date"`
	IsMinor   bool      `json:"is_minor"`
	CreatedAt time.Time `json:"created_at"`

	// 隐私设置（REQ-0503）
	AvatarEnabled    bool `json:"avatar_enabled"`     // AI替身开关
	PortraitVisible  bool `json:"portrait_visible"`   // 画像开关
	DataCollectionOK bool `json:"data_collection_ok"` // 数据收集许可
}

// NewUser 创建新用户。phone 由调用方负责hash。
func NewUser(phone, nickname string, birthDate time.Time) *User {
	u := &User{
		ID:        "u_" + uuid.NewString(),
		Phone:     phone,
		Nickname:  nickname,
		BirthDate: birthDate,
		CreatedAt: time.Now(),
		// 默认隐私设置：AI替身开（核心功能），画像默认不公开，数据收集需用户同意
		AvatarEnabled:    true,
		PortraitVisible:  false,
		DataCollectionOK: false,
	}
	u.IsMinor = u.computeIsMinor()
	return u
}

// computeIsMinor 根据出生日期计算是否未成年（<18岁，REQ-0502 未成年人保护）
func (u *User) computeIsMinor() bool {
	eighteenYearsAgo := time.Now().AddDate(-18, 0, 0)
	return u.BirthDate.After(eighteenYearsAgo)
}
