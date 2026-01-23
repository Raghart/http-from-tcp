package main

import (
	"http-from-tcp/internal/request"
	"http-from-tcp/internal/response"
	"http-from-tcp/internal/server"
	"io"
	"log"
	"os"
	"os/signal"
	"syscall"
)

const port = 42069

func main() {
	server, err := server.Serve(port, func(w io.Writer, req *request.Request) *response.HandlerError {
		if req.RequestLine.RequestTarget == "/yourproblem" {
			return &response.HandlerError{Status: 400, Message: "Your problem is not my problem\n"}
		}

		if req.RequestLine.RequestTarget == "/myproblem" {
			return &response.HandlerError{Status: 500, Message: "Woopsie, my bad\n"}
		}

		w.Write([]byte("All good, frfr\n"))
		return nil
	})

	if err != nil {
		log.Fatalf("Error starting server: %v", err)
	}
	defer server.Close()
	log.Println("Server started on port", port)

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan
	log.Println("Server gracefully stopped")
}
