package base64Captcha

// Store 存储接口
// 实现 Store 接口的对象可以用于处理验证码ID和答案的存储与检索，
// 替换默认的内存存储。
//
// 对象有责任在必要时删除过期和已使用的验证码
// (例如，默认内存存储在存储一定数量的验证码后会在 Set 方法中收集它们)
type Store interface {
	// Set 为验证码ID设置答案值
	Set(id string, value string) error

	// Get 返回验证码ID对应的存储值
	// clear 参数指示是否需要从存储中删除该验证码
	Get(id string, clear bool) string

	// Verify 直接验证验证码答案
	Verify(id, answer string, clear bool) bool
}
