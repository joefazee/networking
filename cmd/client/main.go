package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"time"

	"github.com/joefazee/networking/internal/mathsvc"
	"github.com/joefazee/networking/internal/rpc"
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

	calls := []struct {
		method   string
		operands mathsvc.Operands
	}{
		{method: "math.add", operands: mathsvc.Operands{A: 10, B: 20}},
		{method: "math.multiply", operands: mathsvc.Operands{A: 10, B: 20}},
		{method: "math.ssss", operands: mathsvc.Operands{A: 10, B: 20}},
	}

	for id, call := range calls {

		params, _ := json.Marshal(call.operands)

		request := rpc.Request{ID: uint64(id + 1), Method: call.method, Params: params}
		if err := rpc.Write(conn, request); err != nil {
			return err
		}

		var response rpc.Response
		if err := rpc.Read(conn, &response); err != nil {
			return err
		}

		if response.Error != nil {
			return response.Error
		}

		fmt.Printf("%s: %s\n", call.method, response.Result)
	}

	return nil
}
