package main

import (
	"fmt"
	"net"
)

// What is a server?
// a server is a program that responds to a request or
// a server is a program that handles client requests
// ip address => phone
// computer => company
// port => extension office (unit)
// program mysql, mysql MUST listen on an address which is 127.0.0.1:9000
func main() {

	// 1. listen
	// 2. accept (handle client)
	// 3. read/write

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

	buf := make([]byte, 1024)
	n, err := conn.Read(buf)
	if err != nil {
		panic(err)
	}

	fmt.Printf("client: %s\n", buf[:n])

	fmt.Fprintln(conn, "hello from our brand new server")
	// windows netcat
	// mac/linux nc
}
