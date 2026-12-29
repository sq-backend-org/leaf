package handler

import (
	"context"
	"net/http"
	"strconv"
	"sync/atomic"

	"backend-org.com/leaf/core"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

type Service struct {
	leaseManager *core.LeafManager
	counter      atomic.Uint64
}

func NewService(ctx context.Context, rdb *redis.Client) *Service {
	return &Service{
		leaseManager: core.NewLeafManager(ctx, rdb),
	}
}

func NewServiceTest(ctx context.Context) *Service {
	return &Service{
		leaseManager: core.DefaultLeaseManager(ctx),
	}
}

func (s *Service) GenerateNextId(c *gin.Context) {
	s.generate(c, false)
}

func (s *Service) GenerateRedisNextId(c *gin.Context) {
	nextId, err := s.leaseManager.GenerateRedisTest(c)
	if err != nil {
		// TODO 号段发号降级

		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
	}
	c.String(http.StatusOK, "%d", nextId)
}

func (s *Service) GenerateShardedNextId(c *gin.Context) {
	s.generate(c, true)
}

func (s *Service) generate(c *gin.Context, sharded bool) {
	idStr := c.Param("serviceType")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "invalid id"})
		return
	}
	nextId, err := s.leaseManager.Generate(c, core.ServiceType(id), sharded)
	if err != nil {
		// TODO 号段发号降级

		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
	}
	c.String(http.StatusOK, "%d", nextId)
}
