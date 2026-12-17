package main

import (
	"context"
	"fmt"
	"io"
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
	if req.GetId() == "" {
		return status.Error(codes.InvalidArgument, "job ID is required")
	}
	for _, p := range []uint32{0, 25, 50, 75, 100} {
		if err := s.Send(&pb.Progress{Percent: p}); err != nil {
			return err
		}
	}
	return nil
}

func (lab) Upload(s grpc.ClientStreamingServer[pb.Chunk, pb.UploadSummary]) error {
	out := &pb.UploadSummary{}
	for {
		chunk, err := s.Recv()
		if err == io.EOF {
			return s.SendAndClose(out)
		}
		if err != nil {
			return err
		}
		out.Chunks++
		out.TotalBytes += uint64(len(chunk.GetData()))
	}
}

func (lab) Chat(s grpc.BidiStreamingServer[pb.ChatMessage, pb.ChatMessage]) error {
	for {
		msg, err := s.Recv()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		if err := s.Send(&pb.ChatMessage{Text: /* TODO: use the exact echo prefix */ msg.GetText()}); err != nil {
			return err
		}
	}
}
