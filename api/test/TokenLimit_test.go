package test

import (
	"context"
	"fmt"
	"github.com/zeromicro/go-zero/core/limit"
	"github.com/zeromicro/go-zero/core/stores/redis"
	"testing"
	"time"
)

func TestTokenLimit(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	store, _ := redis.NewRedis(redis.RedisConf{
		Host: "127.0.0.1:6379",
		Type: redis.NodeType,
	})

	limiter := limit.NewTokenLimiter(2, 4, store, "example-key")

	if limiter.AllowNCtx(ctx, time.Now(), 3) {
		fmt.Println("Request allowed")
	} else {
		fmt.Println("Request not allowed")
	}

	fmt.Println("1111111111111111111111111")

	for i := 0; i < 5; i++ {
		if limiter.AllowCtx(ctx) {
			fmt.Println("Request allowed")
		} else {
			fmt.Println("Request not allowed")
		}
	}

}
