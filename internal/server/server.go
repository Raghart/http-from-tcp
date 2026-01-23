package server

import (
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
	res := &response.Writer{Conn: conn}
	req, err := request.RequestFromReader(conn)
	if err != nil {
		res.WriteStatusLine(response.BadRequest)
		body := fmt.Sprintf("Error while trying to parse the request: %v", err)
		headers := response.GetDefaultHeaders(len(body))
		res.WriteHeaders(headers)
		res.WriteBody([]byte(body))
	}

	s.handler(res, req)
}
