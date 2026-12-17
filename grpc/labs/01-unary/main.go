package main

import (
	"context"
	"fmt"
	"log"
	"net"

	pb "example.com/grpc-labs/gen/media/v1"
	"google.golang.org/grpc"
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
	// TODO: use the ID from the request.
	return &pb.Job{Id: "starter"}, nil
}
