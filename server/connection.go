package server

import (
	"bufio"
	"http-server/http"
	"net"
)

func (s *Server) handleConnection(conn net.Conn) {

	defer conn.Close()

	reader := bufio.NewReader(conn)
	for {
		req, err := http.ParseRequest(reader)
		if err != nil {
			return
		}

		res := s.router.Handle(req)

		data := http.BuildResponse(res)

		_, err = conn.Write(data)
		if err != nil {
			return
		}

		if req.Headers["Connection"] == "close" {
			return
		}
	}
}
