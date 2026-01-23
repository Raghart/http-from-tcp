package response

import (
	"errors"
	"fmt"
	"http-from-tcp/internal/headers"
	"http-from-tcp/internal/request"
	"io"
	"log"
)

func WriteStatusLine(w io.Writer, statusCode StatusCode) error {
	switch statusCode {
	case OK:
		w.Write([]byte("HTTP/1.1 200 OK\r\n"))
		return nil
	case BadRequest:
		w.Write([]byte("HTTP/1.1 400 Bad Request\r\n"))
		return nil
	case ServerError:
		w.Write([]byte("HTTP/1.1 500 Internal Server Error\r\n"))
		return nil
	default:
		return errors.New("Invalid status code\r\n")
	}
}

func GetDefaultHeaders(contentLen int) headers.Headers {
	newHeaders := headers.NewHeaders()
	httpHeaderSlice := []string{fmt.Sprintf("Content-Length: %d\r\n", contentLen),
		"Connection: close\r\n", "Content-Type: text/plain\r\n"}

	for _, header := range httpHeaderSlice {
		_, _, err := newHeaders.Parse([]byte(header))
		if err != nil {
			log.Fatalf("error while creating the headers: %v", err)
		}
	}

	return newHeaders
}

func WriteHeaders(w io.Writer, headers headers.Headers) error {
	for key, val := range headers {
		headerStr := fmt.Sprintf("%s: %s\r\n", key, val)
		w.Write([]byte(headerStr))
	}

	w.Write([]byte("\r\n"))
	return nil
}

type StatusCode int

type Handler func(w io.Writer, req *request.Request) *HandlerError

type HandlerError struct {
	Status  StatusCode
	Message string
}

const (
	OK          StatusCode = 200
	BadRequest  StatusCode = 400
	ServerError StatusCode = 500
)
