package main

import (
	"bufio"
	"context"
	"fmt"
	"log"
	"net"
	"time"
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

	scanner := bufio.NewScanner(conn)
	writer := bufio.NewWriter(conn)
	requests := []string{
		"ADD 10 20",
		"MUL 20 10",
		"DIV 10 2",
	}

	for _, request := range requests {
		if _, err := fmt.Fprintln(writer, request); err != nil {
			return fmt.Errorf("send request failed: %w", err)
		}
		if err := writer.Flush(); err != nil {
			return fmt.Errorf("send request failed during flush: %w", err)
		}

		scanned := scanner.Scan()
		if err := scanner.Err(); err != nil {
			return fmt.Errorf("read response for %q: %w", request, err)
		}
		if !scanned {
			return fmt.Errorf("server closed the connection before responding to %q", request)
		}

		fmt.Printf("%s = %s\n", request, scanner.Text())
	}

	return nil
}
