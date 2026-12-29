package redis

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

func NewClient(ctx context.Context) *redis.Client {
	rdb := redis.NewClient(&redis.Options{
		Addr:         "127.0.0.1:6379",
		PoolSize:     20,              // 按 QPS × 平均命令耗时估算
		MinIdleConns: 10,              // 保持预热连接，避免冷启动延迟
		DialTimeout:  2 * time.Second, // 建连超时
		ReadTimeout:  1 * time.Second, // 读超时，必须设
		WriteTimeout: 1 * time.Second, // 写超时，必须设
		PoolTimeout:  2 * time.Second, // 从池里拿连接的等待超时
		MaxRetries:   2,               // 只对幂等命令重试
	})

	if _, err := rdb.Ping(ctx).Result(); err != nil {
		panic(err)
	}

	return rdb
}
