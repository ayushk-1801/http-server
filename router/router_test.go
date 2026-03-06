package router

import (
	"http-server/http"
	"testing"
)

func TestRouter(t *testing.T) {

	r := New()

	r.Register("GET", "/hello", func(req *http.Request) *http.Response {
		return &http.Response{
			StatusCode: 200,
			StatusText: "OK",
		}
	})

	req := &http.Request{
		Method: "GET",
		Path:   "/hello",
	}

	res := r.Handle(req)

	if res.StatusCode != 200 {
		t.Errorf("expected 200 got %d", res.StatusCode)
	}
}