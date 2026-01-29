package base64Captcha

import "time"

var (
	// GCLimitNumber 默认存储触发垃圾回收的验证码数量阈值
	GCLimitNumber = 10240
	// Expiration 默认存储的验证码过期时间
	Expiration = 10 * time.Minute
	// DefaultMemStore 默认的共享验证码存储实例
	DefaultMemStore = NewMemoryStore(GCLimitNumber, Expiration)
)
