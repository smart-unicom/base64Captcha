package base64Captcha

import (
	"strings"
	"sync"
	"time"
)

// StoreSyncMap 使用 sync.Map 作为存储后端
type StoreSyncMap struct {
	liveTime time.Duration // 验证码存活时间
	m        *sync.Map     // 并发安全的map
}

// NewStoreSyncMap 创建 StoreSyncMap 实例
// liveTime: 验证码存活时间
func NewStoreSyncMap(liveTime time.Duration) *StoreSyncMap {
	return &StoreSyncMap{liveTime: liveTime, m: new(sync.Map)}
}

// smv 存储值类型，包含创建时间和值
type smv struct {
	t     time.Time // 创建时间
	Value string    // 验证码答案
}

// newSmv 创建存储值实例
func newSmv(v string) *smv {
	return &smv{t: time.Now(), Value: v}
}

// rmExpire 移除过期条目
func (s StoreSyncMap) rmExpire() {
	expireTime := time.Now().Add(-s.liveTime)
	s.m.Range(func(key, value interface{}) bool {
		if sv, ok := value.(*smv); ok && sv.t.Before(expireTime) {
			s.m.Delete(key)
		}
		return true
	})
}

// Set 存储验证码ID和答案
func (s StoreSyncMap) Set(id string, value string) error {
	s.rmExpire()
	s.m.Store(id, newSmv(value))
	return nil
}

// Get 获取验证码答案
// id: 验证码ID
// clear: 是否在获取后删除
func (s StoreSyncMap) Get(id string, clear bool) string {
	v, ok := s.m.Load(id)
	if !ok {
		return ""
	}
	if clear {
		s.m.Delete(id)
	}
	if sv, ok := v.(*smv); ok {
		return sv.Value
	}
	return ""
}

// Verify 验证验证码答案
func (s StoreSyncMap) Verify(id, answer string, clear bool) bool {
	vv := s.Get(id, clear)
	return strings.EqualFold(vv, answer)
}
