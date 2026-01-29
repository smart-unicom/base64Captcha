package base64Captcha

import (
	"testing"
	"time"
)

// TestNewStoreRedis 测试创建Redis存储
// 注意: 此测试需要本地运行Redis服务
func TestNewStoreRedis(t *testing.T) {
	store := NewStoreRedis(RedisConfig{
		Addr:       "localhost:6379",
		Password:   "",
		DB:         0,
		KeyPrefix:  "test_captcha:",
		Expiration: 1 * time.Minute,
	})
	defer store.Close()

	// 测试连接
	if err := store.Ping(); err != nil {
		t.Skipf("跳过Redis测试: 无法连接到Redis服务器: %v", err)
		return
	}

	// 测试 Set 和 Get
	testID := "test_id_123"
	testValue := "abc123"

	err := store.Set(testID, testValue)
	if err != nil {
		t.Errorf("Set 失败: %v", err)
	}

	// 不清除获取
	got := store.Get(testID, false)
	if got != testValue {
		t.Errorf("Get(clear=false) = %q, 期望 %q", got, testValue)
	}

	// 再次获取，值应该还在
	got = store.Get(testID, false)
	if got != testValue {
		t.Errorf("第二次 Get(clear=false) = %q, 期望 %q", got, testValue)
	}

	// 获取并清除
	got = store.Get(testID, true)
	if got != testValue {
		t.Errorf("Get(clear=true) = %q, 期望 %q", got, testValue)
	}

	// 再次获取，值应该已被清除
	got = store.Get(testID, false)
	if got != "" {
		t.Errorf("清除后 Get = %q, 期望空字符串", got)
	}
}

// TestStoreRedisVerify 测试验证功能
func TestStoreRedisVerify(t *testing.T) {
	store := NewStoreRedis(RedisConfig{
		Addr:       "localhost:6379",
		Password:   "",
		DB:         0,
		KeyPrefix:  "test_captcha:",
		Expiration: 1 * time.Minute,
	})
	defer store.Close()

	if err := store.Ping(); err != nil {
		t.Skipf("跳过Redis测试: 无法连接到Redis服务器: %v", err)
		return
	}

	testID := "verify_test_id"
	testAnswer := "ABCD1234"

	err := store.Set(testID, testAnswer)
	if err != nil {
		t.Errorf("Set 失败: %v", err)
	}

	// 测试正确答案(大小写不敏感)
	if !store.Verify(testID, "abcd1234", false) {
		t.Error("Verify 应该返回 true (大小写不敏感匹配)")
	}

	// 测试错误答案
	if store.Verify(testID, "wrong_answer", false) {
		t.Error("Verify 应该返回 false (错误答案)")
	}

	// 测试验证并清除
	if !store.Verify(testID, testAnswer, true) {
		t.Error("Verify(clear=true) 应该返回 true")
	}

	// 验证后应该无法再次验证
	if store.Verify(testID, testAnswer, false) {
		t.Error("清除后 Verify 应该返回 false")
	}

	// 测试空ID和空答案
	if store.Verify("", "answer", false) {
		t.Error("空ID时 Verify 应该返回 false")
	}
	if store.Verify("some_id", "", false) {
		t.Error("空答案时 Verify 应该返回 false")
	}
}

// TestStoreRedisExpiration 测试过期功能
func TestStoreRedisExpiration(t *testing.T) {
	store := NewStoreRedis(RedisConfig{
		Addr:       "localhost:6379",
		Password:   "",
		DB:         0,
		KeyPrefix:  "test_captcha:",
		Expiration: 1 * time.Second, // 1秒过期
	})
	defer store.Close()

	if err := store.Ping(); err != nil {
		t.Skipf("跳过Redis测试: 无法连接到Redis服务器: %v", err)
		return
	}

	testID := "expire_test_id"
	testValue := "test_value"

	err := store.Set(testID, testValue)
	if err != nil {
		t.Errorf("Set 失败: %v", err)
	}

	// 立即获取应该成功
	got := store.Get(testID, false)
	if got != testValue {
		t.Errorf("Get = %q, 期望 %q", got, testValue)
	}

	// 等待过期
	time.Sleep(2 * time.Second)

	// 过期后获取应该返回空
	got = store.Get(testID, false)
	if got != "" {
		t.Errorf("过期后 Get = %q, 期望空字符串", got)
	}
}

// TestStoreRedisWithCaptcha 测试与Captcha集成
func TestStoreRedisWithCaptcha(t *testing.T) {
	store := NewStoreRedis(RedisConfig{
		Addr:       "localhost:6379",
		Password:   "",
		DB:         0,
		KeyPrefix:  "captcha:",
		Expiration: 5 * time.Minute,
	})
	defer store.Close()

	if err := store.Ping(); err != nil {
		t.Skipf("跳过Redis测试: 无法连接到Redis服务器: %v", err)
		return
	}

	driver := DefaultDriverDigit
	captcha := NewCaptcha(driver, store)

	// 生成验证码
	id, b64s, answer, err := captcha.Generate()
	if err != nil {
		t.Errorf("Generate 失败: %v", err)
	}

	if id == "" || b64s == "" || answer == "" {
		t.Error("生成的验证码ID、图片或答案为空")
	}

	// 验证正确答案
	if !captcha.Verify(id, answer, true) {
		t.Error("正确答案验证失败")
	}

	// 验证后应该无法再次验证(已清除)
	if captcha.Verify(id, answer, true) {
		t.Error("清除后不应该验证成功")
	}
}
