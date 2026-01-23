package server

import (
	"bytes"
	"fmt"
	"http-from-tcp/internal/request"
	"http-from-tcp/internal/response"
	"io"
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
	if err != nil {
		writeError(conn, &response.HandlerError{Status: response.BadRequest, Message: err.Error()})
		return
	}

	buffer := &bytes.Buffer{}
	handlerErr := s.handler(buffer, req)

	if handlerErr != nil {
		writeError(conn, handlerErr)
		conn.Write([]byte(handlerErr.Message))
	}

	if handlerErr == nil {
		headers := response.GetDefaultHeaders(buffer.Len())
		if err := response.WriteStatusLine(conn, response.OK); err != nil {
			log.Fatal(err)
		}

		if err := response.WriteHeaders(conn, headers); err != nil {
			log.Fatal(err)
		}

		conn.Write(buffer.Bytes())
	}
}

func writeError(w io.Writer, errorHandler *response.HandlerError) {
	if err := response.WriteStatusLine(w, errorHandler.Status); err != nil {
		log.Fatal(err)
	}

	headers := response.GetDefaultHeaders(len(errorHandler.Message))
	if err := response.WriteHeaders(w, headers); err != nil {
		log.Fatal(err)
	}
}
