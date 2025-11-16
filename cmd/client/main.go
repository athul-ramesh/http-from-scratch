package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
)

func main() {
	conn, err := net.Dial("tcp", ":8080")
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	reader := bufio.NewReader(os.Stdin)
	serverReader := bufio.NewReader(conn)

	for {
		fmt.Print("> ")
		text, _ := reader.ReadString('\n')

		_, err := conn.Write([]byte(text))
		if err != nil {
			log.Println("Write error:", err)
		}

		resp, err := serverReader.ReadString('\n')
		if err != nil {
			log.Println("Read from server error:", err)
		}
		fmt.Println("Server: ", resp)
	}
}
