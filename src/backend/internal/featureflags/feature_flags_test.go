package featureflags

import "testing"

func TestFlags_DefaultOff(t *testing.T) {
	// 硬规则#10：新功能默认不可用
	f := &Flags{}
	if f.Enabled("anything") {
		t.Error("unknown flag should default to off")
	}
}

func TestFlags_SetAndGet(t *testing.T) {
	f := &Flags{}
	f.Set("test_flag", true)
	if !f.Enabled("test_flag") {
		t.Error("flag should be on after set")
	}
	f.Set("test_flag", false)
	if f.Enabled("test_flag") {
		t.Error("flag should be off after reset")
	}
}

func TestFlags_LoadFromEnv(t *testing.T) {
	t.Setenv("DUYOU_FF_USER_SYSTEM", "true")
	t.Setenv("DUYOU_FF_CHAT_SYSTEM", "1")
	t.Setenv("DUYOU_FF_INVALID", "maybe") // 非法值应为 false

	f := &Flags{}
	f.LoadFromEnv()

	if !f.Enabled("user_system") {
		t.Error("user_system should be on")
	}
	if !f.Enabled("chat_system") {
		t.Error("chat_system should be on")
	}
	if f.Enabled("invalid") {
		t.Error("invalid value should be off")
	}
}

func TestFlags_ConcurrentSafe(t *testing.T) {
	// 并发读写验证线程安全
	f := &Flags{}
	done := make(chan struct{})
	go func() {
		for i := 0; i < 100; i++ {
			f.Set("concurrent", true)
		}
		close(done)
	}()
	for i := 0; i < 100; i++ {
		_ = f.Enabled("concurrent")
	}
	<-done
}
