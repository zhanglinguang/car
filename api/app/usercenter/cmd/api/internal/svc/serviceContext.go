package svc

import (
	"car/app/usercenter/cmd/api/internal/config"
	"car/app/usercenter/cmd/api/internal/middleware"
	"car/app/usercenter/cmd/rpc/usercenter"
	"github.com/zeromicro/go-zero/core/limit"
	"github.com/zeromicro/go-zero/core/stores/redis"
	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/zrpc"
)

type ServiceContext struct {
	Config config.Config

	UserCenterRpc usercenter.Usercenter

	RedisClient *redis.Redis

	IdempotencyMiddleware rest.Middleware
	IpLimitMiddleware     rest.Middleware
}

func NewServiceContext(c config.Config) *ServiceContext {
	RedisClient := redis.MustNewRedis(c.Redis)
	limiter := limit.NewPeriodLimit(c.IpLimitConfig.PeriodSeconds, c.IpLimitConfig.MaxRequests, RedisClient, c.IpLimitConfig.KeyPrefix)
	return &ServiceContext{
		Config:                c,
		RedisClient:           RedisClient, // 推荐方式
		IdempotencyMiddleware: middleware.NewIdempotencyMiddleware(RedisClient, c.IdempotencyConfig).Handle,
		IpLimitMiddleware:     middleware.NewIpLimitMiddleware(limiter, c.IpLimitConfig).Handle,
		UserCenterRpc:         usercenter.NewUsercenter(zrpc.MustNewClient(c.UsercenterRpcConf)),
	}
}
