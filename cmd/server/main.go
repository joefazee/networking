package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"time"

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

	scanner := bufio.NewScanner(conn)
	writer := bufio.NewWriter(conn)

	for {

		if err := conn.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
			log.Printf("%s: set deadline: %v", conn.RemoteAddr(), err)
			return
		}

		scanned := scanner.Scan()
		if err := scanner.Err(); err != nil {
			log.Printf("%s: failed during read: %v", conn.RemoteAddr(), err)
			return
		}

		if !scanned {
			return
		}

		var operation string
		var a, b int64
		// ADD 10 20\nMUL 10 20\n

		request := scanner.Text() // ADD 10 20

		if _, err := fmt.Sscan(request, &operation, &a, &b); err != nil {
			fmt.Fprintln(writer, "ERR usage: ADD 10 20")
			writer.Flush()
			continue
		}

		result, err := mathsvc.Calculate(operation, a, b)
		if err != nil {
			fmt.Fprintln(writer, "ERR", err)
		} else {
			fmt.Fprintln(writer, result)
		}

		writer.Flush()

	}
}
