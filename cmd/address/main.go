package main

import (
	"fmt"
	"net"
)

// address ip address + port
// for example 127.0.0.1:9000
func main() {

	address := net.JoinHostPort("127.0.0.1", "9000")
	host, port, err := net.SplitHostPort(address)
	if err != nil {
		panic(err)
	}

	fmt.Println("address", address)
	fmt.Println("host", host)
	fmt.Println("port", port)

}
