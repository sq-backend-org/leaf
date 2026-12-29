package server

import (
	"context"
	"errors"
	"log"
	"net/http"
	"runtime"
	"time"

	"backend-org.com/leaf/handler"
	"backend-org.com/leaf/metric"
	"backend-org.com/leaf/redis"
	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	_ "net/http/pprof"
)

type Server struct {
	metricSrv *http.Server
	pprofSrv  *http.Server
}

func New() *Server {

	// ---- metrics server：9090 ----
	// 用独立的 mux，不复用 ginx，避免 metrics 端点被业务中间件拦截
	runtime.SetMutexProfileFraction(1)
	reg := prometheus.NewRegistry()
	reg.MustRegister(metric.NewRuntimeMetricsCollector())
	metricsMux := http.NewServeMux()
	metricsMux.Handle("/metrics", promhttp.HandlerFor(reg, promhttp.HandlerOpts{}))
	metricsSrv := &http.Server{
		Addr:              ":9090",
		Handler:           metricsMux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	// pprof server：独立端口，只绑回环地址
	pprofSrv := &http.Server{
		Addr:              "127.0.0.1:6060", // 只监听本地，不对外
		Handler:           nil,              // nil = DefaultServeMux，pprof 已注册
		ReadHeaderTimeout: 5 * time.Second,
		// 注意：不要设 WriteTimeout，CPU profile 要跑 30 秒
	}

	return &Server{metricSrv: metricsSrv, pprofSrv: pprofSrv}
}

func (s *Server) Run(ctx context.Context) {
	// ---- 启动：metrics 在 goroutine，业务在主 goroutine ----
	go func() {
		log.Println("metrics server listening on :9090")
		if err := s.metricSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("metrics server: %v", err)
		}
	}()

	go func() {
		// pprof 单独端口，只监听本机（或内网 IP）
		log.Println("profile server listening on :6060")
		if err := s.pprofSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("profile server: %v", err)
		}
	}()

	//业务 server
	businessRouter := gin.New()
	businessRouter.Use(gin.Recovery())
	//businessRouter.Use(ginx.Logger())
	businessSrv := &http.Server{
		Addr:              ":8080",
		Handler:           businessRouter,
		ReadHeaderTimeout: 5 * time.Second,
	}
	rdb := redis.NewClient(ctx)
	service := handler.NewService(ctx, rdb)
	handler.BuildLeafHandler(service, businessRouter)

	businessRouter.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		_ = businessSrv.Shutdown(shutdownCtx)
		_ = s.metricSrv.Shutdown(shutdownCtx)
		_ = s.pprofSrv.Shutdown(shutdownCtx)
	}()

	log.Println("business server listening on :8080")
	if err := businessSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("business server: %v", err)
	}
}

func (s *Server) RunTest(ctx context.Context) {
	// ---- 启动：metrics 在 goroutine，业务在主 goroutine ----
	go func() {
		log.Println("metrics server listening on :9090")
		if err := s.metricSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("metrics server: %v", err)
		}
	}()

	go func() {
		// pprof 单独端口，只监听本机（或内网 IP）
		log.Println("profile server listening on :6060")
		if err := s.pprofSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("profile server: %v", err)
		}
	}()

	//业务 server
	businessRouter := gin.New()
	businessRouter.Use(gin.Recovery())
	//businessRouter.Use(ginx.Logger())
	businessSrv := &http.Server{
		Addr:              ":8080",
		Handler:           businessRouter,
		ReadHeaderTimeout: 5 * time.Second,
		//ReadTimeout: 5 * time.Second,
		//WriteTimeout: 10 * time.Second,
		IdleTimeout: 30 * time.Second,
	}
	service := handler.NewServiceTest(ctx)
	handler.BuildLeafHandler(service, businessRouter)

	businessRouter.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		_ = businessSrv.Shutdown(shutdownCtx)
		_ = s.metricSrv.Shutdown(shutdownCtx)
		_ = s.pprofSrv.Shutdown(shutdownCtx)
	}()

	log.Println("business server listening on :8080")
	if err := businessSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("business server: %v", err)
	}
}
