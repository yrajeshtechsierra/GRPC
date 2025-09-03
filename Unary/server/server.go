package main

import (
	"fmt"
	"io"
	"net"

	proto "grpc/protoc"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

type server struct {
	proto.UnimplementedExampleServer
}

func main() {

	listener, tcpErr := net.Listen("tcp", ":9000")
	if tcpErr != nil {
		panic(tcpErr)
	}
	srv := grpc.NewServer() //engine
	proto.RegisterExampleServer(srv, &server{})
	reflection.Register(srv)

	if e := srv.Serve(listener); e != nil {
		panic(e)
	}
}

// func (s *server) ServerReply(ctx context.Context, req *proto.HelloRequest) (*proto.HelloResponse, error) {
// 	fmt.Println("receive request from client", req.SomeString)
// 	fmt.Println("Hello from server")
// 	return &proto.HelloResponse{}, nil
// }

func (s *server) ServerReply(stream proto.Example_ServerReplyServer) error {
	total := 0

	for {
		req, err := stream.Recv()

		if err == io.EOF {
			return stream.SendAndClose(&proto.HelloResponse{
				Reply: fmt.Sprintf("Total requests: %d", total),
			})
		}

		if err != nil {
			return err
		}

		total++
		fmt.Println(req)
	}
}
