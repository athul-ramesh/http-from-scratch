package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
)

func handleConnection(conn net.Conn) {
	defer conn.Close()
	reader := bufio.NewReader(conn)

	for {
		line, err := reader.ReadString('\r\n\r\n')
		if err != nil {
			log.Println("Read error:", err)
			return
		}

		_, err = conn.Write([]byte("Echo:" + line))
		if err != nil {
			log.Println("Write error:", err)
			return
		}

		fmt.Printf("Got: %s", line)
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
