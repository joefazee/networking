package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"time"

	"github.com/joefazee/networking/internal/protocol"
)

func main() {

	if err := run(); err != nil {
		log.Fatal(err)
	}

}

func run() error {
	connectTimeout := 2 * time.Second
	conversationTimeout := 2 * time.Second

	ctx, cancel := context.WithTimeout(context.Background(), connectTimeout)
	defer cancel()

	conn, err := (&net.Dialer{}).DialContext(ctx, "tcp", "127.0.0.1:9000")
	if err != nil {
		return fmt.Errorf("connection failed or timeout: %w", err)
	}
	defer conn.Close()

	// after the connection, we can set conversation deadline
	if err := conn.SetDeadline(time.Now().Add(conversationTimeout)); err != nil {
		return fmt.Errorf("conversation deadline reached: %w", err)
	}

	encoder := json.NewEncoder(conn)
	decoder := json.NewDecoder(conn)
	requests := []protocol.Request{
		{Operation: "ADD", A: 10, B: 20},
		{Operation: "POW", A: 2, B: 8},
		{Operation: "MUL", A: 2, B: 8},
		{Operation: "DIV", A: 12, B: 2},
		{Operation: "DIV", A: 12, B: 0},
	}

	for _, request := range requests {

		data, err := json.Marshal(request)
		if err != nil {
			return err
		}
		fmt.Printf("sending %s\n", data)

		if err := encoder.Encode(request); err != nil {
			return err
		}

		var response protocol.Response
		if err := decoder.Decode(&response); err != nil {
			return err
		}

		fmt.Printf("receive: %+v\n", response)

	}

	return nil
}
