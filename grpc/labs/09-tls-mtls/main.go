package main

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"log"
	"net"
	"os"

	pb "example.com/grpc-labs/gen/media/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
)

type lab struct{ pb.UnimplementedMediaLabServer }

func main() {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		log.Fatal(err)
	}
	srv := grpc.NewServer(grpc.Creds(credentials.NewTLS(config())))
	pb.RegisterMediaLabServer(srv, lab{})
	fmt.Println("LISTEN", listener.Addr())
	if err := srv.Serve(listener); err != nil {
		log.Fatal(err)
	}
}

func (lab) GetJob(ctx context.Context, req *pb.GetJobRequest) (*pb.Job, error) {

	return &pb.Job{Id: req.GetId()}, nil
}

func config() *tls.Config {
	pair, err := tls.LoadX509KeyPair("server.pem", "server.key")
	if err != nil {
		log.Fatal(err)
	}
	roots := x509.NewCertPool()
	ca, err := os.ReadFile("ca.pem")
	if err != nil || !roots.AppendCertsFromPEM(ca) {
		log.Fatal("invalid client CA")
	}
	cfg := &tls.Config{Certificates: []tls.Certificate{pair}, MinVersion: tls.VersionTLS12}
	if os.Getenv("MODE") == "mtls" {
		cfg.ClientCAs = roots
		cfg.ClientAuth = tls.NoClientCert // TODO: require and verify a client certificate
	}
	return cfg
}
