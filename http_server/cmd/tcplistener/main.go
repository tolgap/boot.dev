package main

import (
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"strings"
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

		channel := getLinesChannel(conn)
		for line := range channel {
			fmt.Printf("read: %s\n", line)
		}
	}

}

func getLinesChannel(f io.ReadCloser) <-chan string {
	linesChannel := make(chan string)

	go func() {
		defer close(linesChannel)

		currentLine := ""
		for {
			buffer := make([]byte, 8)
			_, err := f.Read(buffer)
			if errors.Is(err, io.EOF) {
				if currentLine != "" {
					linesChannel <- currentLine
				}

				f.Close()
				break
			}

			parts := strings.Split(string(buffer), "\n")
			currentLine += parts[0]
			if len(parts) > 1 {
				linesChannel <- currentLine
				currentLine = parts[1]
			}
		}
	}()

	return linesChannel
}
