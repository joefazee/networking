package main

import (
	"context"
	"encoding/binary"
	"fmt"
	"log"
	"net"
	"time"

	"github.com/joefazee/networking/internal/binarymsg"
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

	requests := []binarymsg.Request{
		{Operation: binarymsg.Add, A: 10, B: 20},
		{Operation: binarymsg.Multiply, A: 10, B: 20},
		{Operation: 99, A: 2, B: 8},
	}

	for _, request := range requests {

		if err := binary.Write(conn, binary.BigEndian, request); err != nil {
			return err
		}

		var response binarymsg.Response
		if err := binary.Read(conn, binary.BigEndian, &response); err != nil {
			return err
		}

		fmt.Printf("receive: %+v\n", response)

	}

	return nil
}
