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
	l, err := net.Listen("tcp", fmt.Sprintf(":%v", port))
	if err != nil {
		return nil, fmt.Errorf("error while trying to create the server: %v", err)
	}

	server := &Server{Listener: l, Port: port, isOpen: atomic.Bool{}}
	server.listen()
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
		if err != nil {
			log.Fatalf("there was an error while trying to establish a connection: %v", err)
		}

		s.isOpen.Store(true)
		go func() {
			if s.isOpen.Load() == true {
				s.handle(conn)
			}
		}()
	}
}

func (s *Server) handle(conn net.Conn) {
	defer conn.Close()

	conn.Write([]byte("HTTP/1.1 200 OK\nContent-Type: text/plain\nContent-Length: 13\n\nHello World!\n"))
}
