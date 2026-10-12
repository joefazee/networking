package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"time"

	"github.com/joefazee/networking/internal/frame"
	"github.com/joefazee/networking/internal/mathsvc"
	"github.com/joefazee/networking/internal/protocol"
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

		payload, err := frame.Read(conn)
		if err != nil {
			if !errors.Is(err, io.EOF) {
				log.Printf("%s: %v", conn.RemoteAddr(), err)
			}
			return
		}

		var request protocol.Request
		if err := json.Unmarshal(payload, &request); err != nil {
			log.Println("error decoding json")
			return
		}

		result, err := mathsvc.Calculate(request.Operation, request.A, request.B)
		response := protocol.Response{Result: result}
		if err != nil {
			response.Error = err.Error()
		}

		payload, _ = json.Marshal(response)
		if err := frame.Write(conn, payload); err != nil {
			log.Println("error encoding json")
			return
		}

	}
}
