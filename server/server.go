package server

import (
	"http-server/router"
	"net"
)

type Server struct {
	address string
	router *router.Router
}

func New(addr string, r *router.Router) *Server {
	return &Server{
		address: addr,
		router: r,
	}
}

func (s *Server) Start() error {

	listener, err := net.Listen("tcp", s.address)
	if err != nil {
		return err
	}

	defer listener.Close()

	for {
		conn, err := listener.Accept()
		if err != nil {
			continue
		}

		go s.handleConnection(conn)
	}
}