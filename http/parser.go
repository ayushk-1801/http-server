package http

import (
	"bufio"
	"errors"
	"strings"
)

func ParseRequest(reader *bufio.Reader) (*Request, error) {
	line, err := reader.ReadString('\n')
	if err != nil {
		return nil, err
	}

	line = strings.TrimSpace(line)

	parts := strings.Split(line, " ")
	if len(parts) != 3 {
		return nil, errors.New("invalid request line")
	}

	method := parts[0]
	path := parts[1]
	version := parts[2]

	headers := make(map[string]string)

	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			return nil, err
		}

		line = strings.TrimSpace(line)

		if line == "" {
			break
		}

		idx := strings.Index(line, ":")
		if idx == -1 {
			continue
		}

		key := strings.TrimSpace(line[:idx])
		value := strings.TrimSpace(line[idx+1:])

		headers[key] = value
	}

	req := &Request{
		Method:  method,
		Path:    path,
		Version: version,
		Headers: headers,
	}

	return req, nil
}
