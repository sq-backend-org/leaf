package main

import (
	"context"
	_ "net/http/pprof" // 空白导入，自动注册到 DefaultServeMux
	"os"
	"os/signal"
	"syscall"

	"backend-org.com/leaf/server"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	//server.New().Run(ctx)
	server.New().RunTest(ctx)
}
