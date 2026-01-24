package response

import (
	"errors"
	"fmt"
	"http-from-tcp/internal/headers"
	"log"
	"net"
)

type Writer struct {
	Conn net.Conn
}

func (w *Writer) WriteStatusLine(statusCode StatusCode) error {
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
		"Connection: close\r\n", "Content-Type: text/plain\r\n"}

	for _, header := range httpHeaderSlice {
		_, _, err := newHeaders.Parse([]byte(header))
		if err != nil {
			log.Fatalf("error while creating the headers: %v", err)
		}
	}

	return newHeaders
}

func GetChunkHeaders() headers.Headers {
	newHeaders := headers.NewHeaders()
	httpHeaderSlice := []string{"Transfer-Encoding: chunked\r\n", "Connection: close\r\n",
		"Content-Type: text/plain\r\n"}

	for _, header := range httpHeaderSlice {
		_, _, err := newHeaders.Parse([]byte(header))
		if err != nil {
			log.Fatalf("error while trying to parse the chunked headers: %v", err)
		}
	}
	return newHeaders
}

func (w *Writer) WriteHeaders(headers headers.Headers) error {
	for key, val := range headers {
		headerStr := fmt.Sprintf("%s: %s\r\n", key, val)
		w.Conn.Write([]byte(headerStr))
	}

	w.Conn.Write([]byte("\r\n"))
	return nil
}

func (w *Writer) WriteBody(p []byte) (int, error) {
	return w.Conn.Write(p)
}

func (w *Writer) WriteChunkedBody(p []byte) (int, error) {
	hexSize := fmt.Sprintf("%x\r\n", len(p))
	body := fmt.Sprintf("%s%s\r\n", hexSize, string(p))
	return w.Conn.Write([]byte(body))
}

func (w *Writer) WriteChunkedBodyDone() (int, error) {
	return w.Conn.Write([]byte("0\r\n\r\n"))
}
