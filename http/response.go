package http

import (
	"strconv"
	"strings"
)

type Response struct {
	StatusCode int
	StatusText string
	Headers    map[string]string
	Body       []byte
}

func BuildResponse(res *Response) []byte {
	var builder strings.Builder

	builder.WriteString("HTTP/1.1 ")
	builder.WriteString(strconv.Itoa(res.StatusCode))
	builder.WriteString(" ")
	builder.WriteString(res.StatusText)
	builder.WriteString("\r\n")

	if res.Headers == nil {
		res.Headers = make(map[string]string)
	}

	res.Headers["Content-Length"] = strconv.Itoa(len(res.Body))

	for key, value := range res.Headers {
		builder.WriteString(key)
		builder.WriteString(": ")
		builder.WriteString(value)
		builder.WriteString("\r\n")
	}

	builder.WriteString("\r\n")

	builder.Write(res.Body)

	return []byte(builder.String())

}
