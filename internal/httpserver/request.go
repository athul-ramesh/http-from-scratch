package httpserver

import (
	"bufio"
	"fmt"
	"strings"
)

type Request struct {
	Method  string
	Path    string
	Proto   string
	Headers map[string]string
	Body    []byte
}

func ParseRequestLine(line string) (method, path, proto string, err error) {
	parts := strings.Split(strings.TrimSpace(line), " ")
	if len(parts) != 3 {
		return "", "", "", fmt.Errorf("malformed request line")
	}
	return parts[0], parts[1], parts[2], nil
}

func ParseRequest(r *bufio.Reader) (*Request, error) {
	line, err := r.ReadString('\n')
	if err != nil {
		return nil, err
	}
	method, path, proto, err := ParseRequestLine(line)
	if err != nil {
		return nil, err
	}

	headers, err := ParseHeaders(r)
	if err != nil {
		return nil, err
	}

	body, err := ParseBody(r, headers)
	if err != nil {
		return nil, err
	}

	req := &Request{
		Method:  method,
		Path:    path,
		Proto:   proto,
		Headers: headers,
		Body:    body,
	}
	return req, nil
}
