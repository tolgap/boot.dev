package main

import (
	"fmt"
	"io"
	"log"
	"os"
)

func main() {
	messages, err := os.Open("messages.txt")
	if err != nil {
		log.Fatalf("error opening messages.txt: %v", err)
	}

	for {
		buffer := make([]byte, 8)
		_, err := messages.Read(buffer)

		if err == io.EOF {
			break
		}

		fmt.Printf("read: %s\n", string(buffer))
	}
}
