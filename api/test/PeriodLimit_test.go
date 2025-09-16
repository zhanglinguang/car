package test

import (
	"context"
	"fmt"
	"github.com/zeromicro/go-zero/core/limit"
	"github.com/zeromicro/go-zero/core/stores/redis"
	"testing"
	"time"
)

func TestPeriodLimit(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	store, _ := redis.NewRedis(redis.RedisConf{
		Host: "127.0.0.1:6379",
		Type: redis.NodeType,
	})

	limiter := limit.NewPeriodLimit(60, 60, store, "exampleKey")

	for i := 0; i < 11; i++ {
		result, err := limiter.TakeCtx(ctx, "user1")
		if err != nil {
			fmt.Println("Error:", err)
			return
		}
		switch result {
		case limit.Allowed:
			fmt.Println("Request allowed")
		case limit.HitQuota:
			fmt.Println("Hit the quota")
		case limit.OverQuota:
			fmt.Println("Over the quota")
		default:
			fmt.Println("Unknown status")
		}
	}

}
