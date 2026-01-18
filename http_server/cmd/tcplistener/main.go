package main

import (
	"fmt"
	"log"
	"net"

	"github.com/tolgap/boot.dev/http_server/internal/request"
)

func main() {
	listener, err := net.Listen("tcp", "0.0.0.0:42069")
	if err != nil {
		log.Fatalf("error listening on port 42069: %v", err)
	}

	defer listener.Close()

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Fatalf("error accepting: %v", err)
		}

		fmt.Println("accepted connection")

		req, err := request.RequestFromReader(conn)
		if err != nil {
			fmt.Printf("error parsing request: %v\n", err)
			continue
		}

		fmt.Println("Request line:")
		fmt.Printf("- Method: %s\n", req.RequestLine.Method)
		fmt.Printf("- Target: %s\n", req.RequestLine.RequestTarget)
		fmt.Printf("- Version: %s\n", req.RequestLine.HttpVersion)
	}
}
