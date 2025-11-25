package main

import (
	"context"

	"github.com/tsingroo/grpc_json_bench/protos/grpcv1"
	empty "google.golang.org/protobuf/types/known/emptypb"
)

// server 实现了 BenchService 接口
type server struct {
	grpcv1.UnimplementedBenchServiceServer
}

// Ping 实现 BenchService 的 Ping 方法
func (s *server) Ping(ctx context.Context, req *empty.Empty) (*grpcv1.PongResponse, error) {
	return &grpcv1.PongResponse{
		Pong: "pong",
	}, nil
}
