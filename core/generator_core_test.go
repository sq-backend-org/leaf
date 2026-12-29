package core

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

func TestNewGeneratorInvalidWorkerID(t *testing.T) {
	if _, err := NewGenerator(ctx, minReservedWorkId-1); !errors.Is(err, ErrReservedWorkIdInvalid) {
		t.Fatalf("应返回 ErrReservedWorkIdInvalid, got %v", err)
	}
	if _, err := NewGenerator(ctx, maxReservedWorkId+1); !errors.Is(err, ErrReservedWorkIdInvalid) {
		t.Fatalf("应返回 ErrReservedWorkIdInvalid, got %v", err)
	}
}

func TestGeneratorNextID(t *testing.T) {
	g, err := NewGenerator(ctx, minReservedWorkId)
	if err != nil {
		t.Fatalf("NewGenerator: %v", err)
	}
	if len(g.gMap) != len(serviceTypeList) {
		t.Fatalf("gMap 数量=%d, 期望 %d", len(g.gMap), len(serviceTypeList))
	}

	seen := make(map[int64]struct{}, 256)
	for _, st := range serviceTypeList {
		for i := 0; i < 32; i++ {
			id, err := g.nextID(ctx, st)
			if err != nil {
				t.Fatalf("st=%d nextID: %v", st, err)
			}
			if id <= 0 {
				t.Fatalf("st=%d id 非法: %d", st, id)
			}
			if _, ok := seen[id]; ok {
				t.Fatalf("id 重复: %d", id)
			}
			seen[id] = struct{}{}
		}
	}

	// 未知 serviceType 返回 ErrLeaseLost
	if _, err := g.nextID(ctx, maxServiceType+1); !errors.Is(err, ErrLeaseLost) {
		t.Fatalf("未知 serviceType 应返回 ErrLeaseLost, got %v", err)
	}
}

func TestGeneratorNextIDLeaseLost(t *testing.T) {
	g := &Generator{} // 未初始化 gMap，模拟丢失 lease
	if _, err := g.nextID(ctx, ServiceOrder); !errors.Is(err, ErrLeaseLost) {
		t.Fatalf("应返回 ErrLeaseLost, got %v", err)
	}
}

func TestUnpackGeneratedID(t *testing.T) {
	g, err := NewGenerator(ctx, 41)
	if err != nil {
		t.Fatalf("NewGenerator: %v", err)
	}
	id, err := g.nextID(ctx, ServiceOrder)
	if err != nil {
		t.Fatalf("nextID: %v", err)
	}

	ts, st, wid, seq := UnpackID(id)
	if st != int64(ServiceOrder) {
		t.Fatalf("serviceType=%d, 期望 %d", st, ServiceOrder)
	}
	if wid != 41 {
		t.Fatalf("workerID=%d, 期望 41", wid)
	}
	if seq < 0 || seq > 0x3FF {
		t.Fatalf("seq 超出 10 位范围: %d", seq)
	}
	if d := time.Since(time.UnixMilli(ts)); d < -2*time.Second || d > 10*time.Second {
		t.Fatalf("timestamp 偏差过大: %v", d)
	}
}

func TestUnpackIDFields(t *testing.T) {
	const (
		wantSt  = int64(ServicePayment)
		wantWid = int64(57)
		wantSeq = int64(7)
		offset  = int64(12345)
	)
	id := (offset << 22) | (packNodeID(wantSt, wantWid) << 10) | wantSeq

	ts, st, wid, seq := UnpackID(id)
	if st != wantSt || wid != wantWid || seq != wantSeq {
		t.Fatalf("解包结果错误: ts=%d st=%d wid=%d seq=%d", ts, st, wid, seq)
	}
	if want := CustomEpoch.UnixMilli() + offset; ts != want {
		t.Fatalf("timestamp=%d, 期望 %d", ts, want)
	}
}

func TestNewSharedGeneratorInvalidWorkerID(t *testing.T) {
	if _, err := NewSharedGenerator(ctx, -1); !errors.Is(err, ErrShardedWorkIdInvalid) {
		t.Fatalf("应返回 ErrShardedWorkIdInvalid, got %v", err)
	}
	if _, err := NewSharedGenerator(ctx, maxShardedWorkId+1); !errors.Is(err, ErrShardedWorkIdInvalid) {
		t.Fatalf("应返回 ErrShardedWorkIdInvalid, got %v", err)
	}
}

func TestShardedGeneratorNextID(t *testing.T) {
	g, err := NewSharedGenerator(ctx, 1)
	if err != nil {
		t.Fatalf("NewSharedGenerator: %v", err)
	}
	if len(g.gMap) != len(serviceTypeList) {
		t.Fatalf("gMap 数量=%d, 期望 %d", len(g.gMap), len(serviceTypeList))
	}
	for _, nodes := range g.gMap {
		if len(nodes) != maxGeneratorShardedCount {
			t.Fatalf("分片数=%d, 期望 %d", len(nodes), maxGeneratorShardedCount)
		}
	}

	seen := make(map[int64]struct{}, maxGeneratorShardedCount*2)
	for i := 0; i < maxGeneratorShardedCount*2; i++ {
		id, err := g.nextID(ctx, ServiceOrder)
		if err != nil {
			t.Fatalf("nextID: %v", err)
		}
		if _, ok := seen[id]; ok {
			t.Fatalf("id 重复: %d", id)
		}
		seen[id] = struct{}{}
	}

	if _, err := g.nextID(ctx, maxServiceType+1); !errors.Is(err, ErrLeaseLost) {
		t.Fatalf("未知 serviceType 应返回 ErrLeaseLost, got %v", err)
	}

	empty := &ShardedGenerator{}
	if _, err := empty.nextID(ctx, ServiceOrder); !errors.Is(err, ErrLeaseLost) {
		t.Fatalf("未初始化时应返回 ErrLeaseLost, got %v", err)
	}
}

func TestGeneratorConcurrentUnique(t *testing.T) {
	g, err := NewGenerator(ctx, 42)
	if err != nil {
		t.Fatalf("NewGenerator: %v", err)
	}

	const goroutines, perG = 10, 50
	ids := make(chan int64, goroutines*perG)
	var wg sync.WaitGroup
	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < perG; j++ {
				id, err := g.nextID(context.Background(), ServiceStock)
				if err != nil {
					t.Errorf("nextID: %v", err)
					return
				}
				ids <- id
			}
		}()
	}
	wg.Wait()
	close(ids)

	seen := make(map[int64]struct{}, goroutines*perG)
	for id := range ids {
		if _, ok := seen[id]; ok {
			t.Fatalf("并发下 id 重复: %d", id)
		}
		seen[id] = struct{}{}
	}
	if len(seen) != goroutines*perG {
		t.Fatalf("id 数量=%d, 期望 %d", len(seen), goroutines*perG)
	}
}
