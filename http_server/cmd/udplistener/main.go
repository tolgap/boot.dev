package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
)

func main() {
	address, err := net.ResolveUDPAddr("udp", "0.0.0.0:42069")
	if err != nil {
		log.Fatalf("error listening to port: %v", err)
	}

	conn, err := net.DialUDP("udp", nil, address)
	if err != nil {
		log.Fatalf("error acquiring UDP connection: %v", err)
	}

	defer conn.Close()

	stdIn := bufio.NewReader(os.Stdin)

	for {
		fmt.Print(">")
		msg, err := stdIn.ReadString('\n')
		if err != nil {
			fmt.Printf("error reading input: %v", err)
			continue
		}

		_, err = conn.Write([]byte(msg))
		if err != nil {
			fmt.Printf("error writing to UDP channel: %v", err)
			continue
		}
	}
}
