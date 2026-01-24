package main

import (
	"http-from-tcp/internal/request"
	"http-from-tcp/internal/response"
	"http-from-tcp/internal/server"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"
)

const port = 42069

func main() {
	server, err := server.Serve(port, func(w *response.Writer, req *request.Request) {
		if req.RequestLine.RequestTarget == "/yourproblem" {
			handle400(w, req)
			return
		}

		if req.RequestLine.RequestTarget == "/video" {
			handleVideo(w, req)
			return
		}

		if req.RequestLine.RequestTarget == "/myproblem" {
			handle500(w, req)
			return
		}

		if strings.HasPrefix(req.RequestLine.RequestTarget, "/httpbin/") {
			handleChunked(w, req)
			return
		}

		handle200(w, req)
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
