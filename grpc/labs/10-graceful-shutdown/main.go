package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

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
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, syscall.SIGTERM, os.Interrupt)
	defer signal.Stop(signals)
	go func() {
		if err := srv.Serve(listener); err != nil && err != grpc.ErrServerStopped {
			log.Fatal(err)
		}
	}()
	fmt.Println("LISTEN", listener.Addr())
	<-signals
	fmt.Println("DRAINING")
	drain(srv, 1500*time.Millisecond)
}

func (lab) GetJob(ctx context.Context, req *pb.GetJobRequest) (*pb.Job, error) {
	fmt.Println("ACTIVE", req.GetId())
	select {
	case <-time.After(time.Duration(req.GetDelayMs()) * time.Millisecond):
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	return &pb.Job{Id: req.GetId()}, nil
}

func drain(srv *grpc.Server, budget time.Duration) {
	done := make(chan struct{})
	go func() {
		srv.Stop() // TODO: allow active requests to finish
		close(done)
	}()
	timer := time.NewTimer(30 * time.Second) // TODO: respect the budget
	defer timer.Stop()
	select {
	case <-done:
		fmt.Println("DRAINED")
	case <-timer.C:
		fmt.Println("FORCED")
		srv.Stop()
	}
}
