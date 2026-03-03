package main

import (
	"context"
	"fmt"
	"log"
	"time"

	pb "grpc-client-stream-example/pkg/proto"

	"google.golang.org/grpc"
)

const timeOut = time.Second * 5

func main() {
	conn, err := grpc.Dial("localhost:50051", grpc.WithInsecure())

	if err != nil {
		log.Fatalf("Connectin faild... %v", err)
	}

	defer conn.Close()

	client := pb.NewTotalServiceClient(conn)

	stream, err := client.CalculateTotal(context.TODO())

	if err != nil {
		log.Fatalf("error starting stream %v", err)
	}

	numbers := []int32{23, 4, 5}

	for _, num := range numbers {
		fmt.Println("Sending : ", num)
		stream.Send(&pb.TotalRequest{
			Number: num,
		})
	}

	res, err := stream.CloseAndRecv()

	if err != nil {
		log.Fatalf("error receiving response %v", err)
	}

	fmt.Println("final sum : ", res.GetTotal())
}
