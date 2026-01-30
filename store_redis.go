package base64Captcha

import (
	"context"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

// StoreRedis Redis存储后端
// 使用Redis作为验证码的存储介质，支持分布式部署
type StoreRedis struct {
	client     redis.UniversalClient // Redis客户端(支持单机、哨兵、集群模式)
	expiration time.Duration         // 验证码过期时间
	keyPrefix  string                // Redis键前缀
	ctx        context.Context       // 上下文
}

// RedisConfig Redis配置
type RedisConfig struct {
	// Addr Redis地址，单机模式使用，如 "localhost:6379"
	Addr string
	// Addrs Redis集群地址列表，集群模式使用
	Addrs []string
	// Password Redis密码
	Password string
	// DB Redis数据库索引(0-15)，集群模式不支持
	DB int
	// PoolSize 连接池大小
	PoolSize int
	// KeyPrefix Redis键前缀，默认为 "captcha:"
	KeyPrefix string
	// Expiration 验证码过期时间，默认10分钟
	Expiration time.Duration
	// MasterName 哨兵模式的主节点名称
	MasterName string
}

// NewStoreRedis 创建Redis存储实例
// config: Redis配置
func NewStoreRedis(config RedisConfig) *StoreRedis {
	var client redis.UniversalClient

	// 根据配置创建对应的Redis客户端
	if config.MasterName != "" {
		// 哨兵模式
		client = redis.NewFailoverClient(&redis.FailoverOptions{
			MasterName:    config.MasterName,
			SentinelAddrs: config.Addrs,
			Password:      config.Password,
			DB:            config.DB,
			PoolSize:      config.PoolSize,
		})
	} else if len(config.Addrs) > 1 {
		// 集群模式
		client = redis.NewClusterClient(&redis.ClusterOptions{
			Addrs:    config.Addrs,
			Password: config.Password,
			PoolSize: config.PoolSize,
		})
	} else {
		// 单机模式
		addr := config.Addr
		if addr == "" && len(config.Addrs) > 0 {
			addr = config.Addrs[0]
		}
		if addr == "" {
			addr = "localhost:6379"
		}
		client = redis.NewClient(&redis.Options{
			Addr:     addr,
			Password: config.Password,
			DB:       config.DB,
			PoolSize: config.PoolSize,
		})
	}

	keyPrefix := config.KeyPrefix
	if keyPrefix == "" {
		keyPrefix = "captcha:"
	}

	expiration := config.Expiration
	if expiration == 0 {
		expiration = 10 * time.Minute
	}

	return &StoreRedis{
		client:     client,
		expiration: expiration,
		keyPrefix:  keyPrefix,
		ctx:        context.Background(),
	}
}

// NewStoreRedisWithClient 使用现有Redis客户端创建存储实例
// 适用于已有Redis连接的场景
func NewStoreRedisWithClient(client redis.UniversalClient, expiration time.Duration, keyPrefix string) *StoreRedis {
	if keyPrefix == "" {
		keyPrefix = "captcha:"
	}
	if expiration == 0 {
		expiration = 10 * time.Minute
	}
	return &StoreRedis{
		client:     client,
		expiration: expiration,
		keyPrefix:  keyPrefix,
		ctx:        context.Background(),
	}
}

// Set 存储验证码ID和答案
// id: 验证码ID
// value: 验证码答案
func (s *StoreRedis) Set(id string, value string) error {
	return s.client.Set(s.ctx, s.keyPrefix+id, value, s.expiration).Err()
}

// Get 获取验证码答案
// id: 验证码ID
// clear: 是否在获取后删除
func (s *StoreRedis) Get(id string, clear bool) string {
	key := s.keyPrefix + id
	val, err := s.client.Get(s.ctx, key).Result()
	if err != nil {
		return ""
	}
	
	if clear {
		// 使用GetDel原子操作获取并删除
		val, err := s.client.GetDel(s.ctx, key).Result()
		if err != nil {
			return ""
		}
		return val
	}
	
	return val
}

// Verify 验证验证码答案
// id: 验证码ID
// answer: 用户输入的答案
// clear: 验证后是否清除
func (s *StoreRedis) Verify(id, answer string, clear bool) bool {
	if id == "" || answer == "" {
		return false
	}
	v := s.Get(id, clear)
	return strings.EqualFold(v, answer)
}

// Close 关闭Redis连接
func (s *StoreRedis) Close() error {
	return s.client.Close()
}

// Ping 检查Redis连接是否正常
func (s *StoreRedis) Ping() error {
	return s.client.Ping(s.ctx).Err()
}

// SetContext 设置上下文
func (s *StoreRedis) SetContext(ctx context.Context) {
	s.ctx = ctx
}

// GetClient 获取Redis客户端
// 可用于执行其他Redis操作
func (s *StoreRedis) GetClient() redis.UniversalClient {
	return s.client
}
