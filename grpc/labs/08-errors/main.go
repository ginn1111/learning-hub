package main

import (
	"context"
	"fmt"
	"log"
	"net"

	pb "example.com/grpc-labs/gen/media/v1"
	"google.golang.org/genproto/googleapis/rpc/errdetails"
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
	switch req.GetId() {
	// TODO: match an empty ID.
	case " ":
		st, err := status.New(codes.InvalidArgument, "invalid job").WithDetails(&errdetails.BadRequest{
			FieldViolations: []*errdetails.BadRequest_FieldViolation{{Field: "id", Description: "required"}},
		})
		if err != nil {
			return nil, status.Error(codes.Internal, "cannot encode details")
		}
		return nil, st.Err()
	case "missing":
		return nil, status.Error(codes.Unknown, "job not found")
	}
	return &pb.Job{Id: req.GetId()}, nil
}
