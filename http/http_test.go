package http

import (
	"bufio"
	"strings"
	"testing"
)

func TestParseRequest(t *testing.T) {

	raw := "GET /hello HTTP/1.1\r\n" +
		"Host: localhost\r\n" +
		"User-Agent: test\r\n" +
		"\r\n"

	reader := bufio.NewReader(strings.NewReader(raw))

	req, err := ParseRequest(reader)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if req.Method != "GET" {
		t.Errorf("expected GET got %s", req.Method)
	}

	if req.Path != "/hello" {
		t.Errorf("expected /hello got %s", req.Path)
	}

	if req.Headers["Host"] != "localhost" {
		t.Errorf("expected Host header")
	}
}