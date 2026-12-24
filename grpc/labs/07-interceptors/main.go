package main

import (
	"context"
	"fmt"
	"log"
	"net"

	pb "example.com/grpc-labs/gen/media/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type lab struct{ pb.UnimplementedMediaLabServer }

func main() {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		log.Fatal(err)
	}
	srv := grpc.NewServer(grpc.UnaryInterceptor(authorize))
	pb.RegisterMediaLabServer(srv, lab{})
	fmt.Println("LISTEN", listener.Addr())
	if err := srv.Serve(listener); err != nil {
		log.Fatal(err)
	}
}

func (lab) GetJob(ctx context.Context, req *pb.GetJobRequest) (*pb.Job, error) {
	fmt.Println("HANDLER", req.GetId())
	if req.GetId() == "" {
		return nil, status.Error(codes.InvalidArgument, "missing id")
	}
	return &pb.Job{Id: req.GetId()}, nil
}

// A fixed, public demo token for loopback exercises only.
func authorize(ctx context.Context, req any, info *grpc.UnaryServerInfo, next grpc.UnaryHandler) (any, error) {
	values := metadata.ValueFromIncomingContext(ctx, "authorization")
	// TODO: enforce the demo credential before dispatch.
	if len(values) == 0 {
		return nil, status.Error(codes.Unauthenticated, "credentials required")
	}
	return next(ctx, req)
}
