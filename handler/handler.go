package handler

import (
	"github.com/gin-gonic/gin"
)

func BuildLeafHandler(s *Service, r *gin.Engine) {
	leaf := r.Group("/api/v1/leaf")
	leaf.GET("/inner/:serviceType", s.GenerateNextId)
	leaf.GET("/inner/redis", s.GenerateRedisNextId)
	leaf.GET("/sharded/:serviceType", s.GenerateShardedNextId)
}
