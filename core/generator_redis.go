package core

import (
	"context"
	"sync"

	"github.com/redis/go-redis/v9"
	"go.uber.org/atomic"
)

type RedisGenerator struct {
	current atomic.Int64 // 当前分配到哪，热路径原子操作
	end     atomic.Int64 // 当前号段的结束位置

	mu   sync.Mutex // 只保护"号段切换"，热路径不碰它
	step int64

	rdb *redis.Client
}

func NewRedisGenerator(rdb *redis.Client) *RedisGenerator {
	return &RedisGenerator{
		step: 1000,
		rdb:  rdb,
	}
}

func (g *RedisGenerator) nextID(ctx context.Context, st ServiceType) (int64, error) {

	for {
		cur := g.current.Load()
		end := g.end.Load()

		// 热路径：号段有剩余，CAS 抢占一个 ID
		if cur < end {
			if g.current.CompareAndSwap(cur, cur+1) {
				return cur, nil
			}
			// CAS 失败 = 其他 goroutine 抢先了，重试
			continue
		}

		// 慢路径：号段用完，切换新号段
		if err := g.refill(ctx); err != nil {
			return 0, err
		}
	}
}

func (g *RedisGenerator) refill(ctx context.Context) error {
	g.mu.Lock()
	defer g.mu.Unlock()

	// 双重检查：等锁期间，其他 goroutine 可能已经 refill 了
	if g.current.Load() < g.end.Load() {
		return nil
	}

	newMax, err := g.rdb.IncrBy(ctx, reservedIdKey, g.step).Result()
	if err != nil {
		return ErrRedisSegmentError
	}
	g.current.Store(newMax - g.step)
	g.end.Store(newMax)
	return nil
}
