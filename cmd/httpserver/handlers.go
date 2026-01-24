package main

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"http-from-tcp/internal/request"
	"http-from-tcp/internal/response"
	"io"
	"log"
	"net/http"
	"os"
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
		handle500(res, req)
		return
	}

	defer streamRes.Body.Close()

	res.WriteStatusLine(response.OK)
	headers := response.GetChunkHeaders()
	res.WriteHeaders(headers)

	buffer := make([]byte, 1024)
	totalBuffer := make([]byte, 0)

	for {
		n, err := streamRes.Body.Read(buffer)

		if err != nil {
			if errors.Is(err, io.EOF) {
				if n > 0 {
					res.WriteChunkedBody(buffer[:n])
					totalBuffer = append(totalBuffer, buffer[:n]...)
				}
				break
			}
			log.Fatal(err)
		}

		if n > 0 {
			res.WriteChunkedBody(buffer[:n])
			totalBuffer = append(totalBuffer, buffer[:n]...)
		}
	}

	res.WriteChunkedBodyDone()
	hash := sha256.Sum256(totalBuffer)
	trailers := response.GetTrailers(hash, len(totalBuffer))
	res.WriteTrailers(trailers)
}

func handleVideo(res *response.Writer, req *request.Request) {
	videoData, err := os.ReadFile("assets/vim.mp4")
	if err != nil {
		handle500(res, req)
		return
	}

	res.WriteStatusLine(response.OK)
	headers := response.GetDefaultHeaders(len(videoData))
	if err := headers.Override("Content-Type", "video/mp4"); err != nil {
		handle500(res, req)
		return
	}
	if err := res.WriteHeaders(headers); err != nil {
		handle500(res, req)
		return
	}

	_, err = res.WriteBody(videoData)
	if err != nil {
		log.Fatal(err)
	}
}
