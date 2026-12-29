package core

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
)

func TestNewRedisGenerator(t *testing.T) {
	g := NewRedisGenerator(nil)
	if g.step != 1000 {
		t.Fatalf("step=%d, 期望 1000", g.step)
	}
	if g.current.Load() != 0 || g.end.Load() != 0 {
		t.Fatalf("初始号段应为空: cur=%d end=%d", g.current.Load(), g.end.Load())
	}
}

func TestRedisGeneratorHotPath(t *testing.T) {
	// 预置号段，避免触发 refill（无需真实 Redis）
	g := NewRedisGenerator(nil)
	g.current.Store(10)
	g.end.Store(20)

	for want := int64(10); want < 20; want++ {
		id, err := g.nextID(ctx, ServiceOrder)
		if err != nil {
			t.Fatalf("nextID: %v", err)
		}
		if id != want {
			t.Fatalf("id=%d, 期望 %d", id, want)
		}
	}
}

func TestRedisGeneratorConcurrentWithinSegment(t *testing.T) {
	g := NewRedisGenerator(nil)
	g.current.Store(0)
	g.end.Store(1000)

	var wg sync.WaitGroup
	ids := make(chan int64, 100)
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			id, err := g.nextID(ctx, ServiceUnknown)
			if err != nil {
				t.Errorf("nextID: %v", err)
				return
			}
			ids <- id
		}()
	}
	wg.Wait()
	close(ids)

	seen := make(map[int64]struct{}, 100)
	for id := range ids {
		if _, ok := seen[id]; ok {
			t.Fatalf("id 重复: %d", id)
		}
		if id < 0 || id >= 1000 {
			t.Fatalf("id 越界: %d", id)
		}
		seen[id] = struct{}{}
	}
	if len(seen) != 100 {
		t.Fatalf("id 数量=%d, 期望 100", len(seen))
	}
}

func TestRedisGeneratorRefillError(t *testing.T) {
	// 指向一个不可用地址，验证 refill 失败时返回 ErrRedisSegmentError
	rdb := redis.NewClient(&redis.Options{
		Addr:        "127.0.0.1:1",
		DialTimeout: 50 * time.Millisecond,
		MaxRetries:  -1,
	})
	defer rdb.Close()

	g := NewRedisGenerator(rdb)
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	if _, err := g.nextID(ctx, ServiceOrder); !errors.Is(err, ErrRedisSegmentError) {
		t.Fatalf("应返回 ErrRedisSegmentError, got %v", err)
	}
}
