package svc

import (
	"car/app/upload/cmd/api/internal/config"
	"car/app/upload/cmd/api/internal/middleware"
	"github.com/zeromicro/go-zero/rest"
)

type ServiceContext struct {
	Config                config.Config
	IdempotencyMiddleware rest.Middleware
	IpLimitMiddleware     rest.Middleware
}

func NewServiceContext(c config.Config) *ServiceContext {
	return &ServiceContext{
		Config:                c,
		IdempotencyMiddleware: middleware.NewIdempotencyMiddleware().Handle,
		IpLimitMiddleware:     middleware.NewIpLimitMiddleware().Handle,
	}
}
