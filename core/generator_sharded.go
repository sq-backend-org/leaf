package core

import (
	"context"
	"sync/atomic"

	"github.com/from-cero/csid"
)

type ShardedGenerator struct {
	counter  atomic.Uint64
	workerID int64
	gMap     map[ServiceType][]*csid.Node
}

func NewSharedGenerator(ctx context.Context, workerID int64) (*ShardedGenerator, error) {
	err := shardedGeneratorCheck(workerID)
	if err != nil {
		return nil, err
	}

	g := &ShardedGenerator{
		workerID: workerID,
		gMap:     make(map[ServiceType][]*csid.Node, len(serviceTypeList)),
	}
	for _, st := range serviceTypeList {
		for i := 0; i < maxGeneratorShardedCount; i++ {
			workerId := maxGeneratorShardedCount*workerID + int64(i)
			registry := NewRegistry(workerId, st)
			node, _ := csid.New(ctx, registry,
				csid.WithEpoch(CustomEpoch),
				csid.WithFormat(
					csid.WithTimestampBits(41),
					csid.WithNodeBits(12),
					csid.WithSequenceBits(10),
				),
			)

			g.gMap[st] = append(g.gMap[st], node)
		}
	}
	return g, nil
}

func (g *ShardedGenerator) nextID(_ context.Context, st ServiceType) (int64, error) {
	if g.gMap == nil {
		return -1, ErrLeaseLost
	}
	nodes, ok := g.gMap[st]
	if !ok {
		return -1, ErrLeaseLost
	}
	idx := g.counter.Add(1) % uint64(maxGeneratorShardedCount)
	generate, err := nodes[idx].Generate()
	if err != nil {
		return -1, err
	}

	return generate.Int64(), nil
}
