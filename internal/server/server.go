package server

import (
	"bytes"
	"fmt"
	"http-from-tcp/internal/request"
	"http-from-tcp/internal/response"
	"log"
	"net"
	"sync/atomic"
)

type Server struct {
	Listener net.Listener
	Port     int
	isOpen   atomic.Bool
	handler  response.Handler
}

func Serve(port int, handler response.Handler) (*Server, error) {
	l, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		return nil, fmt.Errorf("error while trying to create the server: %v", err)
	}

	server := &Server{Listener: l, Port: port, isOpen: atomic.Bool{}, handler: handler}
	go server.listen()
	return server, nil
}

func (s *Server) Close() error {
	err := s.Listener.Close()
	if err != nil {
		return err
	}
	s.isOpen.Store(false)
	return nil
}

func (s *Server) listen() {
	for {
		conn, err := s.Listener.Accept()
		s.isOpen.Store(true)

		if err != nil {
			if s.isOpen.Load() {
				return
			}
			log.Printf("there was an error while trying to establish a connection: %v", err)
			continue
		}
		go s.handle(conn)
	}
}

func (s *Server) handle(conn net.Conn) {
	defer conn.Close()
	req, err := request.RequestFromReader(conn)
	buffer := &bytes.Buffer{}
	res := &response.Writer{Conn: conn, Body: buffer}

	if err != nil {
		writeError(res, &response.HandlerError{Status: response.BadRequest, Message: err.Error()})
		return
	}

	handlerErr := s.handler(res, req)

	if handlerErr != nil {
		writeError(res, handlerErr)
	}

	if handlerErr == nil {
		headers := response.GetDefaultHeaders(buffer.Len())
		if err := res.WriteStatusLine(response.OK); err != nil {
			log.Fatal(err)
		}

		if err := res.WriteHeaders(headers); err != nil {
			log.Fatal(err)
		}

		res.WriteBody(buffer.Bytes())
	}
}

func writeError(w *response.Writer, errorHandler *response.HandlerError) {
	if err := w.WriteStatusLine(errorHandler.Status); err != nil {
		log.Fatal(err)
	}

	headers := response.GetDefaultHeaders(len(errorHandler.Message))
	if err := w.WriteHeaders(headers); err != nil {
		log.Fatal(err)
	}

	w.WriteBody([]byte(errorHandler.Message))
}
