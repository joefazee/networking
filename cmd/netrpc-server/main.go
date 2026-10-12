package main

import (
	"fmt"
	"log"
	"net"
	"net/rpc"

	"github.com/joefazee/networking/internal/netrpcmath"
)

func main() {

	listener, err := net.Listen("tcp", "127.0.0.1:9002")
	if err != nil {
		log.Fatal(err)
	}
	defer listener.Close()

	server := rpc.NewServer() // Go's built-in RPC server

	if err := server.RegisterName("Math", netrpcmath.Service{}); err != nil {
		log.Fatal(err)
	}

	fmt.Println("listening on", listener.Addr())

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Fatal(err)
		}

		go server.ServeConn(conn)
	}
}
