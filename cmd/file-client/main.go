package main

import (
	"fmt"
	"io"
	"net"
	"os"
)

func main() {

	file, err := os.Open("go-logo.png")
	if err != nil {
		panic(err)
	}
	defer file.Close()

	conn, err := net.Dial("tcp", "127.0.0.1:9000")
	if err != nil {
		panic(err)
	}
	defer conn.Close()

	n, err := io.Copy(conn, file)
	if err != nil {
		panic(err)
	}

	fmt.Printf("bytes written into the network: %d\n", n)

}
