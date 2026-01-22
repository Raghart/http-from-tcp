package main

import (
	"fmt"
	"http-from-tcp/internal/request"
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

		req, err := request.RequestFromReader(conn)
		if err != nil {
			log.Fatalf("error while trying to read the request: %v", err)
		}
		fmt.Println("Request line:")
		fmt.Printf("- Method: %s\n", req.RequestLine.Method)
		fmt.Printf("- Target: %s\n", req.RequestLine.RequestTarget)
		fmt.Printf("- Version: %s\n", req.RequestLine.HttpVersion)

		fmt.Println("Headers:")
		for key, value := range req.Headers {
			fmt.Printf("- %s: %s\n", key, value)
		}

		fmt.Println("Body:")
		fmt.Println(string(req.Body))

		fmt.Println("The connection has been closed!")
	}
}
