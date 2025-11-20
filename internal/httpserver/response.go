package httpserver

import (
	"fmt"
	"io"
)

type Response struct {
	Proto      string
	StatusCode int
	Headers    map[string]string
	Body       []byte
}

func NewResponse(status int, body []byte) *Response {
	return &Response{
		Proto:      "HTTP/1.1",
		StatusCode: status,
		Headers:    make(map[string]string),
		Body:       body,
	}
}

func (r *Response) SetHeader(key, value string) {
	if r.Headers == nil {
		r.Headers = make(map[string]string)
	}
	r.Headers[key] = value
}

var statusMap = map[int]string{
	200: "OK",
	400: "Bad Request",
	404: "Not found",
	500: "Internal Server Error",
}

func WriteResponse(w io.Writer, resp *Response) error {
	if resp == nil {
		fmt.Errorf("nil Response")
	}

	statusMessage := statusMap[resp.StatusCode]
	if statusMessage == "" {
		statusMessage = "Unknown"
	}

	_, err := fmt.Fprintf(w, "%s %d %s\r\n", resp.Proto, resp.StatusCode, statusMessage)
	if err != nil {
		return err
	}

	resp.Headers["Content-Length"] = fmt.Sprintf("%d", len(resp.Body))
	if _, ok := resp.Headers["Content-Type"]; !ok {
		resp.Headers["Content-Type"] = "text/plain"
	}

	for k, v := range resp.Headers {
		_, err := fmt.Fprintf(w, "%s: %s\r\n", k, v)
		if err != nil {
			return err
		}
	}

	_, err = fmt.Fprint(w, "\r\n")
	if err != nil {
		return err
	}

	if len(resp.Body) > 0 {
		_, err = w.Write(resp.Body)
	}

	return err
}
