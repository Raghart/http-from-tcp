package main

import (
	"fmt"
	"log"
	"net"
)

func main() {
	netListener, err := net.Listen("tcp", ":42069")
	if err != nil {
		log.Fatalf("there was a problem while trying to create the listener: %v", err)
	}
	defer netListener.Close()

	for {
		conn, err := netListener.Accept()
		if err != nil {
			log.Fatalf("error while trying to accept the connection: %v", err)
		}
		fmt.Println("A message has been accepted!")

		strChannel := getLinesChannel(conn)
		for line := range strChannel {
			fmt.Println(line)
		}
		fmt.Println("The connection has been closed!")
	}
}
