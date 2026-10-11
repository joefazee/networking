package main

import (
	"fmt"
	"log"
	"net"

	"github.com/joefazee/networking/internal/mathsvc"
)

func main() {
	conn, err := net.ListenPacket("udp", "127.0.0.1:9001")
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()
	fmt.Println("listening on", conn.LocalAddr())

	buf := make([]byte, 1024)
	for {
		n, client, err := conn.ReadFrom(buf)
		if err != nil {
			log.Fatal(err)
		}

		var operation string
		var a, b int64

		_, err = fmt.Sscan(string(buf[:n]), &operation, &a, &b)
		result, calcErr := mathsvc.Calculate(operation, a, b)
		if err != nil || calcErr != nil {
			conn.WriteTo([]byte("ERR"), client)
			continue
		}

		conn.WriteTo(fmt.Appendf(nil, "%d", result), client)
	}

}
