package main

import (
	"fmt"
	pb "grpc-client-stream-example/pkg/proto"
	"io"
	"log"
	"net"

	"google.golang.org/grpc"
)

type server struct {
	pb.UnimplementedTotalServiceServer
}

func (s *server) CalculateTotal(stream pb.TotalService_CalculateTotalServer) error {
	var sum int32
	var count int32

	for {
		req, err := stream.Recv()
		if err == io.EOF {
			return stream.SendAndClose(&pb.TotalResponse{
				Total: sum,
			})
		}

		sum += req.GetNumber()
		count++

		fmt.Println("Received : ", req.GetNumber())
	}
}

func main() {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("fail to listen %v", err)
	}

	grpcServer := grpc.NewServer()

	pb.RegisterTotalServiceServer(grpcServer, &server{})

	fmt.Println("server is running...")

	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("fail to serve %v", err)
	}
}
