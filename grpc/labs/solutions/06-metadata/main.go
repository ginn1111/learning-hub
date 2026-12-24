package main

import (
	"context"
	"fmt"
	"log"
	"net"

	pb "example.com/grpc-labs/gen/media/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

type lab struct{ pb.UnimplementedMediaLabServer }

func main() {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		log.Fatal(err)
	}
	srv := grpc.NewServer()
	pb.RegisterMediaLabServer(srv, lab{})
	fmt.Println("LISTEN", listener.Addr())
	if err := srv.Serve(listener); err != nil {
		log.Fatal(err)
	}
}

func (lab) GetJob(ctx context.Context, req *pb.GetJobRequest) (*pb.Job, error) {
	values := metadata.ValueFromIncomingContext(ctx, "x-request-id")
	if len(values) > 0 {
		if err := grpc.SetHeader(ctx, metadata.Pairs("x-request-id", values[0])); err != nil {
			return nil, err
		}
	}
	return &pb.Job{Id: req.GetId()}, nil
}
