package middleware

import (
	"car/app/usercenter/cmd/api/internal/config"
	"fmt"
	"github.com/zeromicro/go-zero/core/limit"
	"github.com/zeromicro/go-zero/core/logx"
	"net"
	"net/http"
	"strings"
)

type IpLimitMiddleware struct {
	limiter *limit.PeriodLimit
	config  config.IpLimitConfig
}

func NewIpLimitMiddleware(limiter *limit.PeriodLimit, cfg config.IpLimitConfig) *IpLimitMiddleware {
	return &IpLimitMiddleware{
		limiter: limiter,
		config:  cfg,
	}
}

func (m *IpLimitMiddleware) Handle(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ip := getIPFromRequest(r)

		if ip == "" {
			logx.WithContext(r.Context()).Error("无法获取 IP，跳过限流")
			next(w, r)
			return
		}

		key := fmt.Sprintf("%s:%s", m.config.KeyPrefix, ip)
		ok, err := m.limiter.TakeCtx(r.Context(), key)
		if err != nil {
			logx.WithContext(r.Context()).Errorf("【API-IPMDW-ERR】限流失败：%+v", err)
			return
		}

		if ok == 0 {
			logx.WithContext(r.Context()).Infof("【API-IPMDW-LIMIT】IP %s 请求被限流", ip)
			return
		}

		next(w, r)
	}
}

// 提取真实 IP 地址
func getIPFromRequest(r *http.Request) string {
	if r == nil {
		return ""
	}

	// 1. X-Real-IP
	if ip := r.Header.Get("X-Real-IP"); ip != "" && ip != "unknown" {
		return ip
	}

	// 2. X-Forwarded-For（可能有多个，用第一个）
	if ip := r.Header.Get("X-Forwarded-For"); ip != "" && ip != "unknown" {
		parts := strings.Split(ip, ",")
		if len(parts) > 0 {
			return strings.TrimSpace(parts[0])
		}
	}

	// 3. RemoteAddr（fallback）
	if r.RemoteAddr != "" {
		ip, _, err := net.SplitHostPort(r.RemoteAddr)
		if err == nil {
			return ip
		}
	}

	// 兜底返回空字符串
	return ""
}
