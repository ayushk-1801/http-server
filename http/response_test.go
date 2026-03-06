package http

import (
	"strings"
	"testing"
)

func TestBuildResponse(t *testing.T) {

	res := &Response{
		StatusCode: 200,
		StatusText: "OK",
		Headers: map[string]string{
			"Content-Type": "text/plain",
		},
		Body: []byte("Hello"),
	}

	data := BuildResponse(res)

	response := string(data)

	if !strings.Contains(response, "HTTP/1.1 200 OK") {
		t.Errorf("missing status line")
	}

	if !strings.Contains(response, "Content-Type: text/plain") {
		t.Errorf("missing header")
	}

	if !strings.Contains(response, "Hello") {
		t.Errorf("missing body")
	}
}