package main

import (
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"strings"
)

func main() {
	messages, err := os.Open("messages.txt")
	if err != nil {
		log.Fatalf("error opening messages.txt: %v", err)
	}

	currentLine := ""
	for {
		buffer := make([]byte, 8)
		_, err := messages.Read(buffer)
		if errors.Is(err, io.EOF) {
			break
		}

		parts := strings.Split(string(buffer), "\n")
		currentLine += parts[0]
		if len(parts) > 1 {
			fmt.Printf("read: %s\n", currentLine)
			currentLine = parts[1]
		}
	}
}
