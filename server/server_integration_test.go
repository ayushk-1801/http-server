package server

import (
	"bufio"
	"net"
	"strings"
	"testing"

	"http-server/http"
	"http-server/router"
)

func TestServerRequest(t *testing.T) {

	clientConn, serverConn := net.Pipe()

	r := router.New()

	r.Register("GET", "/hello", func(req *http.Request) *http.Response {
		return &http.Response{
			StatusCode: 200,
			StatusText: "OK",
			Headers: map[string]string{
				"Content-Type": "text/plain",
			},
			Body: []byte("Hello world"),
		}
	})

	s := &Server{
		address: ":8080",
		router:  r,
	}

	go s.handleConnection(serverConn)

	request := "GET /hello HTTP/1.1\r\nHost: localhost\r\n\r\n"

	_, err := clientConn.Write([]byte(request))
	if err != nil {
		t.Fatalf("failed to write request: %v", err)
	}

	reader := bufio.NewReader(clientConn)

	response, err := reader.ReadString('\n')
	if err != nil {
		t.Fatalf("failed to read response: %v", err)
	}

	if !strings.Contains(response, "200 OK") {
		t.Errorf("expected 200 OK got %s", response)
	}

	clientConn.Close()
}