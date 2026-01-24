package response

import (
	"errors"
	"fmt"
	"http-from-tcp/internal/headers"
	"io"
	"log"
	"net"
)

type Writer struct {
	conn io.Writer
}

func NewWriter(conn net.Conn) *Writer {
	return &Writer{conn: conn}
}

func (w *Writer) WriteStatusLine(statusCode StatusCode) error {
	switch statusCode {
	case OK:
		w.conn.Write([]byte("HTTP/1.1 200 OK\r\n"))
		return nil
	case BadRequest:
		w.conn.Write([]byte("HTTP/1.1 400 Bad Request\r\n"))
		return nil
	case ServerError:
		w.conn.Write([]byte("HTTP/1.1 500 Internal Server Error\r\n"))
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
		"Content-Type: text/plain\r\n", "Trailer: X-Content-Sha256\r\n",
		"Trailer: X-Content-Length\r\n"}

	for _, header := range httpHeaderSlice {
		_, _, err := newHeaders.Parse([]byte(header))
		if err != nil {
			log.Fatalf("error while trying to parse the chunked headers: %v", err)
		}
	}
	return newHeaders
}

func GetTrailers(hash [32]byte, contentLength int) headers.Headers {
	newHeaders := headers.NewHeaders()

	newHeaders.AddTrailer("X-Content-Sha256", fmt.Sprintf("%x", hash))
	newHeaders.AddTrailer("X-Content-Length", fmt.Sprintf("%d", contentLength))

	return newHeaders
}

func (w *Writer) WriteHeaders(headers headers.Headers) error {
	for key, val := range headers {
		headerStr := fmt.Sprintf("%s: %s\r\n", key, val)
		w.conn.Write([]byte(headerStr))
	}

	w.conn.Write([]byte("\r\n"))
	return nil
}

func (w *Writer) WriteBody(p []byte) (int, error) {
	return w.conn.Write(p)
}

func (w *Writer) WriteChunkedBody(p []byte) (int, error) {
	hexSize := fmt.Sprintf("%x\r\n", len(p))
	body := fmt.Sprintf("%s%s\r\n", hexSize, string(p))
	return w.WriteBody([]byte(body))
}

func (w *Writer) WriteChunkedBodyDone() (int, error) {
	return w.conn.Write([]byte("0\r\n"))
}

func (w *Writer) WriteTrailers(h headers.Headers) error {
	for key, val := range h {
		trailer := fmt.Sprintf("%s: %s\r\n", key, val)
		_, err := w.conn.Write([]byte(trailer))
		if err != nil {
			return err
		}
	}
	_, err := w.conn.Write([]byte("\r\n"))
	if err != nil {
		return err
	}
	return nil
}
