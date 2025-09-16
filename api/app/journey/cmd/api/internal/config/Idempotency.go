package config

type IdempotencyConfig struct {
	KeyPrefix     string // Redis 前缀，如 "idempotency"
	CacheSeconds  int    // 缓存有效期，秒
	AllowStatuses []int  // 允许缓存的状态码
}
