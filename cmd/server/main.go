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
	"github.com/joefazee/networking/internal/rpc"
)

func main() {

	listener, err := net.Listen("tcp", "127.0.0.1:9000")
	if err != nil {
		panic(err)
	}
	defer listener.Close()

	rpcServer := rpc.NewServer()
	rpcServer.Register("math.add", mathHandler("ADD"))
	rpcServer.Register("math.multiply", mathHandler("MUL"))

	fmt.Println("server is listening on port 9000")

	for {
		conn, err := listener.Accept()
		if err != nil {
			panic(err)
		}

		go serveRPConn(rpcServer, conn)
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

func serveRPConn(server *rpc.Server, conn net.Conn) {
	defer conn.Close()

	if err := server.ServeConn(conn); err != nil && !errors.Is(err, io.EOF) {
		log.Printf("%s: %v", conn.RemoteAddr(), err)
	}
}

func mathHandler(operation string) func(mathsvc.Operands) (int64, *rpc.Error) {

	return func(operands mathsvc.Operands) (int64, *rpc.Error) {
		result, err := mathsvc.Calculate(operation, operands.A, operands.B)
		if err != nil {
			return 0, &rpc.Error{Code: rpc.InvalidParams, Message: err.Error()}
		}

		return result, nil
	}

}
