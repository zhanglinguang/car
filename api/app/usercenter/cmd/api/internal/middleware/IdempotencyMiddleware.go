package middleware

import (
	"bytes"
	"car/app/usercenter/cmd/api/internal/config"
	"encoding/json"
	"fmt"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/redis"
	"net/http"
	"net/url"
)

// 缓存结构体：状态码 + headers + body
type CachedResponse struct {
	Status  int               `json:"status"`
	Headers map[string]string `json:"headers"`
	Body    string            `json:"body"`
}

type IdempotencyMiddleware struct {
	redis  *redis.Redis
	config config.IdempotencyConfig
}

func NewIdempotencyMiddleware(redisClient *redis.Redis, cfg config.IdempotencyConfig) *IdempotencyMiddleware {
	return &IdempotencyMiddleware{
		redis:  redisClient,
		config: cfg,
	}
}

func (m *IdempotencyMiddleware) Handle(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		key := r.Header.Get("Idempotency-Key")
		if key == "" {
			logx.WithContext(r.Context()).Errorf("未提供 Idempotency-Key，跳过幂等处理")
			next(w, r)
			return
		}

		escapedPath := url.PathEscape(r.URL.Path)
		hashKey := fmt.Sprintf("%s:%s", escapedPath, key)
		cacheKey := fmt.Sprintf("%s:{%s}", m.config.KeyPrefix, hashKey)
		lockKey := fmt.Sprintf("lock:{%s}", hashKey)

		// 读取缓存
		val, err := m.redis.Get(cacheKey)
		if err == nil && val != "" {
			var cached CachedResponse
			if err := json.Unmarshal([]byte(val), &cached); err == nil {
				// 设置 headers
				for k, v := range cached.Headers {
					w.Header().Set(k, v)
				}
				w.Header().Set("X-Cache-Idempotent", "HIT")
				w.WriteHeader(cached.Status)
				w.Write([]byte(cached.Body))
				return
			}
		}

		// 获取分布式锁
		lock := redis.NewRedisLock(m.redis, lockKey)
		lock.SetExpire(10)
		acquire, err := lock.Acquire()
		if err != nil {
			logx.WithContext(r.Context()).Errorf("【API-IDMDW-ERR】 %+v", err)
			return
		}
		if !acquire {
			logx.WithContext(r.Context()).Errorf("【API-IDMDW-ERR】 %+v", err)
			return
		}

		defer func() {
			released, err := lock.Release()
			if err != nil || !released {
				logx.WithContext(r.Context()).Errorf("【API-IDMDW-ERR】 %+v", err)
			}
		}()

		// 捕获响应
		rec := &responseRecorder{ResponseWriter: w, buf: bytes.NewBuffer(nil)}
		next(rec, r)

		// 判断是否需要缓存
		if m.shouldCache(rec.statusCode) {
			headers := make(map[string]string)
			for k, vals := range rec.Header() {
				if len(vals) > 0 {
					headers[k] = vals[0] // 多个值只取第一个，也可以拼接
				}
			}
			cached := CachedResponse{
				Status:  rec.statusCode,
				Headers: headers,
				Body:    rec.buf.String(),
			}
			data, err := json.Marshal(cached)
			if err != nil {
				logx.WithContext(r.Context()).Errorf("【API-IDMDW-ERR】 %+v", err)
				return
			}
			if err := m.redis.Setex(cacheKey, string(data), m.config.CacheSeconds); err != nil {
				logx.WithContext(r.Context()).Errorf("【API-IDMDW-ERR】 %+v", err)
			}
		}
	}
}

func (m *IdempotencyMiddleware) shouldCache(code int) bool {
	for _, status := range m.config.AllowStatuses {
		if code == status {
			return true
		}
	}
	return false
}

// 捕获响应体内容
type responseRecorder struct {
	http.ResponseWriter
	buf        *bytes.Buffer
	statusCode int
}

func (r *responseRecorder) WriteHeader(code int) {
	r.statusCode = code
	r.ResponseWriter.WriteHeader(code)
}

func (r *responseRecorder) Write(b []byte) (int, error) {
	if r.statusCode == 0 {
		r.statusCode = http.StatusOK
	}
	r.buf.Write(b)
	return r.ResponseWriter.Write(b)
}
