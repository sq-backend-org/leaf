package core

import (
	"context"

	"github.com/from-cero/csid"
)

type Generator struct {
	workerID int64
	gMap     map[ServiceType]*csid.Node
}

func NewGenerator(ctx context.Context, workerID int64) (*Generator, error) {
	err := generatorCheck(workerID)
	if err != nil {
		return nil, err
	}

	g := &Generator{
		workerID: workerID,
		gMap:     make(map[ServiceType]*csid.Node, len(serviceTypeList)),
	}
	for _, st := range serviceTypeList {
		registry := NewRegistry(workerID, st)
		node, _ := csid.New(ctx, registry,
			csid.WithEpoch(CustomEpoch),
			csid.WithFormat(
				csid.WithTimestampBits(41),
				csid.WithNodeBits(12),
				csid.WithSequenceBits(10),
			),
		)

		g.gMap[st] = node
	}

	return g, nil
}

func (g *Generator) nextID(_ context.Context, st ServiceType) (int64, error) {
	if g.gMap == nil { // atomic.Bool.Load，1-2ns 开销
		return -1, ErrLeaseLost
	}
	node, ok := g.gMap[st]
	if !ok {
		return -1, ErrLeaseLost
	}
	generate, err := node.Generate()
	if err != nil {
		return -1, err
	}

	return generate.Int64(), nil
}
