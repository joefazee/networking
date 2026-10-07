package main

import (
	"fmt"
	"io"
	"net"
)

func main() {

	// Streams
	// Understanding TCP streams
	// client -> hello
	//               world

	// TCP gives us a byte stream [1][2][2][][][][][][][]
	// One write does not mean one read

	// A rule for message boundary

	server, client := net.Pipe()
	defer client.Close()

	go func() {
		defer server.Close()

		server.Write([]byte("hello "))
		server.Write([]byte("world"))
	}()

	buf := make([]byte, 11)
	n, _ := client.Read(buf)
	fmt.Printf("first read: %q\n", buf[:n])

	if _, err := io.ReadFull(client, buf[n:]); err != nil {
		panic(err)
	}

	fmt.Printf("complete: %q\n", buf)

}
