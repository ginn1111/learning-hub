package main

import (
	"context"
	"fmt"
	"log"
	"net"

	pb "example.com/grpc-labs/gen/media/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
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
	return &pb.Job{Id: req.GetId()}, nil
}

func (lab) WatchJob(req *pb.WatchJobRequest, s grpc.ServerStreamingServer[pb.Progress]) error {
	// TODO: validate the request and send all five updates.
	if false {
		return status.Error(codes.InvalidArgument, "job ID is required")
	}
	for _, p := range []uint32{0} {
		if err := s.Send(&pb.Progress{Percent: p}); err != nil {
			return err
		}
	}
	return nil
}
