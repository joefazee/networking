package main

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"time"

	"github.com/joefazee/networking/internal/binarymsg"
	"github.com/joefazee/networking/internal/mathsvc"
)

func main() {

	listener, err := net.Listen("tcp", "127.0.0.1:9000")
	if err != nil {
		panic(err)
	}
	defer listener.Close()

	fmt.Println("server is listening on port 9000")

	for {
		conn, err := listener.Accept()
		if err != nil {
			panic(err)
		}

		go handleClient(conn)
	}
}

func handleClient(conn net.Conn) {
	defer conn.Close()

	for {

		if err := conn.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
			log.Printf("%s: set deadline: %v", conn.RemoteAddr(), err)
			return
		}

		var request binarymsg.Request
		if err := binary.Read(conn, binary.BigEndian, &request); err != nil {
			if !errors.Is(err, io.EOF) {
				log.Printf("%s: %v", conn.RemoteAddr(), err)
			}
			return
		}

		result, err := mathsvc.Calculate(binarymsg.OperationName(request.Operation), request.A, request.B)
		response := binarymsg.Response{Result: result}
		if err != nil {
			response.Failed = 1
		}

		if err := binary.Write(conn, binary.BigEndian, response); err != nil {
			return
		}

	}
}
