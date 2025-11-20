package main

import (
	"bufio"
	"fmt"
	"http-from-scratch/internal/httpserver"
	"log"
	"net"
	"strings"
)

func readHTTPRequest(r *bufio.Reader) (string, error) {
	var sb strings.Builder

	for {
		line, err := r.ReadString('\n')
		if err != nil {
			return "", err
		}
		sb.WriteString(line)
		if line == "\r\n" {
			break
		}
	}
	return sb.String(), nil
}

func handleConnection(conn net.Conn) {
	defer conn.Close()
	reader := bufio.NewReader(conn)

	for {
		req, err := httpserver.ParseRequest(reader)
		if err != nil {
			log.Println("Read error:", err)
			return
		}
		fmt.Printf("Method: %s\n", req.Method)
		fmt.Printf("Path: %s\n", req.Path)
		fmt.Printf("Proto: %s\n", req.Proto)
		fmt.Printf("Headers: %#v\n", req.Headers)
		fmt.Printf("Body: %s\n", string(req.Body))

		// response := "HTTP/1.1 200 OK\r\n" +
		// 	"Content-Type: text/plain\r\n" +
		// 	"Content-Length: 12\r\n" +
		// 	"\r\n" +
		// 	"Hello World!\n"
		//
		// _, err = conn.Write([]byte(response))
		response := httpserver.NewResponse(200, []byte("Hello from my response writer"))
		response.SetHeader("Custom-Header", "Athul")
		err = httpserver.WriteResponse(conn, response)
		if err != nil {
			log.Println("Write error:", err)
			return
		}
	}
}

func main() {
	ln, err := net.Listen("tcp", ":8080")
	if err != nil {
		log.Fatal(err)
	}

	log.Println("Listening on port 8080")

	for {
		conn, err := ln.Accept()
		if err != nil {
			log.Println("Accept error:", err)
		}
		go handleConnection(conn)
	}
}
