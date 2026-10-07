package main

import (
	"fmt"
	"io"
	"net"
	"os"
)

func main() {

	listener, err := net.Listen("tcp", "127.0.0.1:9000")
	if err != nil {
		panic(err)
	}
	defer listener.Close()

	fmt.Println("server is listening on port 9000")

	conn, err := listener.Accept()
	if err != nil {
		panic(err)
	}
	defer conn.Close()

	file, err := os.Create("go-logo-from-server.png")
	if err != nil {
		panic(err)
	}
	defer file.Close()

	n, err := io.Copy(file, conn)
	if err != nil {
		panic(err)
	}

	fmt.Printf("received %d bytes of data from the client\n", n)
}
