package core

import (
	"context"
	"testing"

	"backend-org.com/leaf/redis"
)

var ctx = context.Background()

func BenchmarkGenerator(b *testing.B) {
	generator, _ := NewGenerator(ctx, 40)
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			_, err := generator.nextID(nil, 3)
			if err != nil {
				b.Fatal(err)
			}
		}
	})
}

func BenchmarkShardedGenerator(b *testing.B) {
	generator, _ := NewSharedGenerator(ctx, 3)

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			_, err := generator.nextID(nil, 3)
			if err != nil {
				b.Fatal(err)
			}
		}
	})
}

func BenchmarkRedisGeneratorParallel(b *testing.B) {
	generator := NewRedisGenerator(redis.NewClient(ctx))
	ctx := context.Background()

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			_, err := generator.nextID(ctx, 3)
			if err != nil {
				b.Fatal(err)
			}
		}
	})
}

func TestUnpack(t *testing.T) {
	UnpackID(3394806055400451)
}
