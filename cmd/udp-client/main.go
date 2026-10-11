package main

import (
	"fmt"
	"log"
	"net"
	"time"
)

func main() {

	conn, err := net.Dial("udp", "127.0.0.1:9001")
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(2 * time.Second))

	buf := make([]byte, 1024)
	for _, request := range []string{"ADD 10 20", "MUL 6 7"} {
		conn.Write([]byte(request))
		n, err := conn.Read(buf)
		if err != nil {
			log.Fatal(err)
		}

		fmt.Printf("%s = %s\n", request, buf[:n])
	}

}
