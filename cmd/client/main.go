package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"time"
)

func main() {

	conn, err := net.Dial("tcp", "127.0.0.1:9000")
	if err != nil {
		panic(err)
	}
	defer conn.Close()

	scanner := bufio.NewScanner(conn)
	writer := bufio.NewWriter(conn)
	requests := []string{
		"ADD 10 20",
		"MUL 20 10",
		"DIV 10 2",
	}

	for _, request := range requests {
		fmt.Fprintln(writer, request)
		writer.Flush()

		if !scanner.Scan() {
			log.Fatal("error scanning from connection")
		}

		fmt.Printf("%s = %s\n", request, scanner.Text())
		time.Sleep(1 * time.Second)
	}

}
