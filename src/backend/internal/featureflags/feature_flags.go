// Package featureflags 提供功能开关管理。
// 所有新功能必须 behind feature flag（硬规则#10），默认关闭，通过环境变量启用。
package featureflags

import (
	"os"
	"strings"
	"sync"
)

const envPrefix = "DUYOU_FF_"

// Flags 功能开关集合，线程安全。未知开关默认 false（安全默认）。
type Flags struct {
	mu    sync.RWMutex
	store map[string]bool
}

var global = &Flags{store: map[string]bool{}}

// Default 返回全局开关实例
func Default() *Flags { return global }

// Enabled 检查开关是否启用。
func (f *Flags) Enabled(name string) bool {
	f.mu.RLock()
	defer f.mu.RUnlock()
	return f.store[name]
}

// Set 设置开关状态（测试/灰度切换用）
func (f *Flags) Set(name string, on bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.store == nil {
		f.store = map[string]bool{}
	}
	f.store[name] = on
}

// LoadFromEnv 从环境变量加载开关。约定 DUYOU_FF_<NAME>=true|false
func (f *Flags) LoadFromEnv() {
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(kv, envPrefix) {
			continue
		}
		parts := strings.SplitN(kv, "=", 2)
		if len(parts) != 2 {
			continue
		}
		name := strings.ToLower(strings.TrimPrefix(parts[0], envPrefix))
		f.Set(name, parts[1] == "true" || parts[1] == "1")
	}
}
