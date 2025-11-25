package main

import (
	"fmt"
	"net"
	"os"
	"os/signal"
	"syscall"

	"github.com/tsingroo/grpc_json_bench/protos/grpcv1"
	"google.golang.org/grpc"
)

func main() {
	// 获取端口号，优先使用环境变量，否则使用默认值 8080
	port := os.Getenv("GRPC_PORT")
	if port == "" {
		port = "8080"
	}

	// 创建监听器
	lis, err := net.Listen("tcp", fmt.Sprintf(":%s", port))
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to listen: %v\n", err)
		os.Exit(1)
	}

	// 创建 gRPC 服务器
	s := grpc.NewServer()

	// 注册 BenchService
	grpcv1.RegisterBenchServiceServer(s, &server{})

	// 启动服务器（在 goroutine 中）
	go func() {
		fmt.Printf("gRPC server listening on port %s\n", port)
		if err := s.Serve(lis); err != nil {
			fmt.Fprintf(os.Stderr, "failed to serve: %v\n", err)
			os.Exit(1)
		}
	}()

	// 等待中断信号以优雅关闭服务器
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	fmt.Println("Shutting down gRPC server...")
	s.GracefulStop()
	fmt.Println("gRPC server stopped")
}
