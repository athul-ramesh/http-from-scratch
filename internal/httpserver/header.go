package httpserver

import (
	"bufio"
	"fmt"
	"strings"
)

func ParseHeaders(r *bufio.Reader) (map[string]string, error) {
	header := make(map[string]string)
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			return nil, err
		}

		if line == "\r\n" {
			break
		}

		parts := strings.SplitN(strings.TrimSpace(line), ":", 2)
		if len(parts) != 2 {
			return nil, fmt.Errorf("malformed haeder %s", line)
		}

		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])
		header[key] = value

	}
	return header, nil
}
