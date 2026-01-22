package server

import (
	"fmt"
	"log"
	"net"
	"sync/atomic"
)

type Server struct {
	Listener net.Listener
	Port     int
	isOpen   atomic.Bool
}

func Serve(port int) (*Server, error) {
	l, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		return nil, fmt.Errorf("error while trying to create the server: %v", err)
	}

	server := &Server{Listener: l, Port: port, isOpen: atomic.Bool{}}
	server.isOpen.Store(true)
	go server.listen()
	return server, nil
}

func (s *Server) Close() error {
	s.isOpen.Store(false)
	if s.Listener != nil {
		return s.Listener.Close()
	}
	return nil
}

func (s *Server) listen() {
	for {
		conn, err := s.Listener.Accept()
		if err != nil {
			if !s.isOpen.Load() {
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

	response := "HTTP/1.1 200 OK\r\n" +
		"Content-Type: text/plain\r\n" +
		"Content-Length: 13\r\n" +
		"\r\n" +
		"Hello World!\r\n"

	conn.Write([]byte(response))
}
