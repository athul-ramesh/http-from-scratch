package httpserver

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
)

func ParseBody(r *bufio.Reader, header map[string]string) ([]byte, error) {
	lengthStr, ok := header["Content-Length"]
	if !ok {
		return nil, nil
	}

	length, err := strconv.Atoi(lengthStr)
	if err != nil {
		return nil, fmt.Errorf("invalid Content-Length")
	}

	body := make([]byte, length)
	_, err = io.ReadFull(r, body)
	if err != nil {
		return nil, err
	}
	return body, nil
}
