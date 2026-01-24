package main

import (
	"errors"
	"fmt"
	"http-from-tcp/internal/request"
	"http-from-tcp/internal/response"
	"io"
	"log"
	"net/http"
	"strings"
)

func handle400(res *response.Writer, req *request.Request) {
	res.WriteStatusLine(response.BadRequest)
	headers := response.GetDefaultHeaders(len(badRequestHTML))
	headers.Override("Content-Type", "text/html")
	res.WriteHeaders(headers)
	res.WriteBody([]byte(badRequestHTML))
}

func handle500(res *response.Writer, req *request.Request) {
	res.WriteStatusLine(response.ServerError)
	headers := response.GetDefaultHeaders(len(badServerHTML))
	headers.Override("Content-Type", "text/html")
	res.WriteHeaders(headers)
	res.WriteBody([]byte(badServerHTML))
}

func handle200(res *response.Writer, req *request.Request) {
	res.WriteStatusLine(response.OK)
	headers := response.GetDefaultHeaders(len(goodResponseHTML))
	headers.Override("Content-Type", "text/html")
	res.WriteHeaders(headers)
	res.WriteBody([]byte(goodResponseHTML))
}

func handleChunked(res *response.Writer, req *request.Request) {
	streamPath := strings.TrimPrefix(req.RequestLine.RequestTarget, "/httpbin/")
	httpBinPath := fmt.Sprintf("https://httpbin.org/%s", streamPath)

	streamRes, err := http.Get(httpBinPath)
	if err != nil {
		res.WriteStatusLine(response.BadRequest)
		body := fmt.Sprintf("Error while recieving the streams: %v", err)
		headers := response.GetDefaultHeaders(len(body))
		res.WriteHeaders(headers)
		res.WriteBody([]byte(body))
	}

	res.WriteStatusLine(response.OK)
	headers := response.GetChunkHeaders()
	res.WriteHeaders(headers)

	buffer := make([]byte, 1024)
	for {
		n, err := streamRes.Body.Read(buffer)
		if err != nil {
			if errors.Is(err, io.EOF) {
				res.WriteChunkedBody(buffer[:n])
				break
			}
			log.Fatal(err)
		}
		fmt.Println(string(buffer[:n]))
		if n > 0 {
			res.WriteChunkedBody(buffer[:n])
		}
	}
	res.WriteChunkedBodyDone()
}
