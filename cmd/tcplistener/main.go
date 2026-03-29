package main

import (
	"fmt"
	"log"
	"net"

	"github.com/sparrowhawk425/httpfromtcp/internal/request"
)

func main() {
	listener, err := net.Listen("tcp", "localhost:42069")
	if err != nil {
		log.Fatalf("Error setting up listener: %v", err)
	}
	defer listener.Close()

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Fatalf("Error getting network connection: %v", err)
		}
		fmt.Println("Successfully connected to listener")
		req, err := request.RequestFromReader(conn)
		if err != nil {
			log.Fatalf("Error getting request from connection: %v", err)
		}
		fmt.Println("Request line:")
		fmt.Printf("- Method: %s\n", req.RequestLine.Method)
		fmt.Printf("- Target: %s\n", req.RequestLine.RequestTarget)
		fmt.Printf("- Version: %s\n", req.RequestLine.HttpVersion)
		fmt.Println("Headers:")
		for k, v := range req.Headers {
			fmt.Printf("- %s: %s\n", k, v)
		}
		fmt.Println("Body:")
		fmt.Printf("%s\n", string(req.Body))
	}
}
