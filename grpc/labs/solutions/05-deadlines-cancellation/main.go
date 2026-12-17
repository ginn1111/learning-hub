package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"net"
	"time"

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
	if req.GetDelayMs() > 0 {
		if err := wait(ctx, req.GetDelayMs(), "get"); err != nil {
			return nil, err
		}
	}
	return &pb.Job{Id: req.GetId()}, nil
}

func (lab) WatchJob(req *pb.WatchJobRequest, s grpc.ServerStreamingServer[pb.Progress]) error {
	if req.GetId() == "" {
		return status.Error(codes.InvalidArgument, "job ID is required")
	}
	for i, p := range []uint32{0, 25, 50, 75, 100} {
		if i > 0 && req.GetIntervalMs() > 0 {
			if err := wait(s.Context(), req.GetIntervalMs(), "watch"); err != nil {
				return err
			}
		}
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
		if err := s.Send(&pb.ChatMessage{Text: "echo: " + msg.GetText()}); err != nil {
			return err
		}
	}
}

func wait(ctx context.Context, ms uint32, name string) error {
	timer := time.NewTimer(time.Duration(ms) * time.Millisecond)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		fmt.Println("STOP", name)
		return status.FromContextError(ctx.Err()).Err()
	case <-timer.C:
		return nil
	}
}
