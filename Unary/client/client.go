package main

import (
	"context"
	"fmt"
	proto "grpc/protoc"
	"net/http"

	"github.com/gin-gonic/gin"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// func main() {
// 	conn, err := grpc.Dial("localhost:9000", grpc.WithTransportCredentials(insecure.NewCredentials()))
// 	if err != nil {
// 		panic(err)
// 	}
// 	client := proto.NewExampleClient(conn)
// 	req := &proto.HelloRequest{SomeString: "Hello from client"}
// 	client.ServerReply(context.TODO(), req)

// }

var client proto.ExampleClient

func main() {
	// connections ti internal grpc server
	conn, err := grpc.Dial("localhost:9000", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		panic(err)
	}

	client = proto.NewExampleClient(conn)
	// implement rest API
	r := gin.Default() // engine
	r.GET("/sent-message-to-server/:message", clientConnectionServer)
	r.Run(":8000") // default:8080
}

// func clientConnectionServer(c *gin.Context) {
// 	message := c.Param("message")

// 	req := &proto.HelloRequest{SomeString: message}
// 	client.ServerReply(context.TODO(), req)

// 	c.JSON(http.StatusOK, gin.H{
// 		"message": "message sent successfully to server" + message,
// 	})
// }

func clientConnectionServer(c *gin.Context) {

	req := []*proto.HelloRequest{
		{SomeString: "Request 1"},
		{SomeString: "Request 2"},
		{SomeString: "Request 3"},
		{SomeString: "Request 4"},
		{SomeString: "Request 5"},
		{SomeString: "Request 6"},
		{SomeString: "Request 7"},
	}
	stream, err := client.ServerReply(context.TODO())

	if err != nil {
		fmt.Println("Someting went wrong")
		return
	}

	for _, re := range req {
		err = stream.Send(re)
		if err != nil {
			fmt.Println("request not fulfil")
		}
	}

	response, err := stream.CloseAndRecv()
	if err != nil {
		fmt.Println("there is some error occure", err)
	}

	c.JSON(http.StatusOK, gin.H{
		"message_count": response,
	})
}
