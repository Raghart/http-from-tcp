package response

import (
	"errors"
	"fmt"
	"http-from-tcp/internal/headers"
	"http-from-tcp/internal/request"
	"io"
	"log"
	"net"
)

type Writer struct {
	Conn net.Conn
	Body io.Writer
}

func (w Writer) WriteStatusLine(statusCode StatusCode) error {
	switch statusCode {
	case OK:
		w.Conn.Write([]byte("HTTP/1.1 200 OK\r\n"))
		return nil
	case BadRequest:
		w.Conn.Write([]byte("HTTP/1.1 400 Bad Request\r\n"))
		return nil
	case ServerError:
		w.Conn.Write([]byte("HTTP/1.1 500 Internal Server Error\r\n"))
		return nil
	default:
		return errors.New("Invalid status code\r\n")
	}
}

func GetDefaultHeaders(contentLen int) headers.Headers {
	newHeaders := headers.NewHeaders()
	httpHeaderSlice := []string{fmt.Sprintf("Content-Length: %d\r\n", contentLen),
		"Connection: close\r\n", "Content-Type: text/html\r\n"}

	for _, header := range httpHeaderSlice {
		_, _, err := newHeaders.Parse([]byte(header))
		if err != nil {
			log.Fatalf("error while creating the headers: %v", err)
		}
	}

	return newHeaders
}

func (w Writer) WriteHeaders(headers headers.Headers) error {
	for key, val := range headers {
		headerStr := fmt.Sprintf("%s: %s\r\n", key, val)
		w.Conn.Write([]byte(headerStr))
	}

	w.Conn.Write([]byte("\r\n"))
	return nil
}

func (w Writer) WriteBody(p []byte) (int, error) {
	return w.Conn.Write(p)
}

type StatusCode int

type Handler func(w *Writer, req *request.Request) *HandlerError

type HandlerError struct {
	Status  StatusCode
	Message string
}

const (
	OK          StatusCode = 200
	BadRequest  StatusCode = 400
	ServerError StatusCode = 500
)
