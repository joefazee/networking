package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"time"

	"github.com/joefazee/networking/internal/frame"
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

	requests := []protocol.Request{
		{Operation: "ADD", A: 10, B: 20},
		{Operation: "MUL", A: 10, B: 20},
		{Operation: "DIV", A: 20, B: 2},
		{Operation: "POW", A: 10, B: 20},
	}

	for _, request := range requests {

		payload, _ := json.Marshal(request)
		if err := frame.Write(conn, payload); err != nil {
			return err
		}

		payload, err := frame.Read(conn)
		if err != nil {
			return err
		}

		var response protocol.Response
		if err := json.Unmarshal(payload, &response); err != nil {
			return err
		}

		fmt.Printf("received: %+v\n", response)
	}

	return nil
}
