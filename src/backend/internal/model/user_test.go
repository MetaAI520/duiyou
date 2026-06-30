package model

import (
	"testing"
	"time"
)

func TestNewUser_AssignsIDAndDefaults(t *testing.T) {
	birth := time.Now().AddDate(-25, 0, 0) // 25岁
	u := NewUser("hashed-phone", "小明", birth)

	if u.ID == "" {
		t.Error("id should be assigned")
	}
	if u.Nickname != "小明" {
		t.Errorf("nickname=%s", u.Nickname)
	}
	if !u.AvatarEnabled {
		t.Error("avatar should default on")
	}
	if u.PortraitVisible {
		t.Error("portrait should default off")
	}
	if u.DataCollectionOK {
		t.Error("data collection should default off")
	}
}

func TestUser_IsMinor_True(t *testing.T) {
	// 16岁 → 未成年
	birth := time.Now().AddDate(-16, 0, 0)
	u := NewUser("p", "n", birth)
	if !u.IsMinor {
		t.Error("16-year-old should be minor")
	}
}

func TestUser_IsMinor_False(t *testing.T) {
	// 20岁 → 成年
	birth := time.Now().AddDate(-20, 0, 0)
	u := NewUser("p", "n", birth)
	if u.IsMinor {
		t.Error("20-year-old should not be minor")
	}
}

func TestUser_IsMinor_Boundary18(t *testing.T) {
	// 刚好18岁生日 → 成年
	birth := time.Now().AddDate(-18, 0, -1) // 18岁差1天
	u := NewUser("p", "n", birth)
	if u.IsMinor {
		t.Error("18-year-old should not be minor")
	}
}
