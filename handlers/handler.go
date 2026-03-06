package handlers

import "http-server/http"

func HelloHandler(req *http.Request) *http.Response {
	return &http.Response{
		StatusCode: 200,
		StatusText: "OK",
		Headers: map[string]string{
			"Content-Type": "text/plain",
		},
		Body: []byte("Hello world"),
	}
}

func NotFound(req http.Request) *http.Response {
	return &http.Response{
		StatusCode: 404,
		StatusText: "Not Found",
		Headers: map[string]string{
			"Content-Type": "text/plain",
		},
		Body: []byte("404 page not found"),
	}
}
