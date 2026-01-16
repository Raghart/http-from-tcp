package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
)

func main() {
	udpAdress, err := net.ResolveUDPAddr("udp", "localhost:42069")
	if err != nil {
		log.Fatalf("there was an error while trying to resolve the adress: %v", err)
	}

	udpConn, err := net.DialUDP("udp", nil, udpAdress)
	if err != nil {
		log.Fatalf("error creating the udp connection: %v", err)
	}

	defer udpConn.Close()
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Print("> ")
		line, err := reader.ReadString('\n')
		if err != nil {
			log.Fatalf("error while trying to read the line: %v", err)
		}

		_, err = udpConn.Write([]byte(line))
		if err != nil {
			log.Fatalf("error writing the message: %v", err)
		}

		fmt.Printf("message sent!")
	}
}
