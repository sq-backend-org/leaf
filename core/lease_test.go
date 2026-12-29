package core

import (
	"errors"
	"testing"
)

func TestLeafManagerGenerateDisabled(t *testing.T) {
	m := &LeafManager{}
	m.disabled.Store(true)

	if m.Ready() {
		t.Fatal("disabled 时 Ready 应为 false")
	}
	if _, err := m.Generate(ctx, ServiceOrder, false); !errors.Is(err, ErrLeaseLost) {
		t.Fatalf("应返回 ErrLeaseLost, got %v", err)
	}

	m.disabled.Store(false)
	if !m.Ready() {
		t.Fatal("未 disabled 时 Ready 应为 true")
	}
}

// 主发号器失败时降级到 redis 发号器（预置号段，无需真实 Redis）
func TestLeafManagerGenerateFallback(t *testing.T) {
	rg := NewRedisGenerator(nil)
	rg.current.Store(100)
	rg.end.Store(200)

	m := &LeafManager{
		generator:      &Generator{}, // gMap 为 nil，模拟主发号器不可用
		redisGenerator: rg,
	}

	id, err := m.Generate(ctx, ServiceOrder, false)
	if err != nil {
		t.Fatalf("降级发号失败: %v", err)
	}
	if id != 100 {
		t.Fatalf("id=%d, 期望降级号段首值 100", id)
	}
}

func TestLeafManagerGenerateSharded(t *testing.T) {
	sg, err := NewSharedGenerator(ctx, 2)
	if err != nil {
		t.Fatalf("NewSharedGenerator: %v", err)
	}
	m := &LeafManager{sharedGenerator: sg}

	id, err := m.Generate(ctx, ServiceOrder, true)
	if err != nil {
		t.Fatalf("分片发号失败: %v", err)
	}
	if id <= 0 {
		t.Fatalf("id 非法: %d", id)
	}
}

func TestLeafManagerGenerateRedisTest(t *testing.T) {
	rg := NewRedisGenerator(nil)
	rg.current.Store(5)
	rg.end.Store(10)
	m := &LeafManager{redisGenerator: rg}

	id, err := m.GenerateRedisTest(ctx)
	if err != nil {
		t.Fatalf("GenerateRedisTest: %v", err)
	}
	if id != 5 {
		t.Fatalf("id=%d, 期望 5", id)
	}
}

func TestLeafManagerWatchUntilLostNoLease(t *testing.T) {
	m := &LeafManager{}
	if err := m.watchUntilLost(ctx); err != nil {
		t.Fatalf("未持有 lease 时应立即返回 nil, got %v", err)
	}
	if err := m.leasePreCheck(); err != nil {
		t.Fatalf("leasePreCheck: %v", err)
	}
}

func TestDefaultLeaseManager(t *testing.T) {
	m := DefaultLeaseManager(ctx)
	if m.generator == nil || m.sharedGenerator == nil {
		t.Fatal("DefaultLeaseManager 应初始化两种发号器")
	}
	if !m.Ready() {
		t.Fatal("Ready 应为 true")
	}
	if _, err := m.Generate(ctx, ServiceOrder, false); err != nil {
		t.Fatalf("Generate: %v", err)
	}
}
