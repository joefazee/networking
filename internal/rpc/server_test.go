package rpc

import (
	"errors"
	"io"
	"net"
	"testing"

	"github.com/joefazee/networking/internal/mathsvc"
)

func TestCallOverPipe(t *testing.T) {

	serverConn, clientConn := net.Pipe()
	defer serverConn.Close()
	defer clientConn.Close()

	server := mathServer()

	done := make(chan error, 1)

	go func() {
		done <- server.ServeConn(serverConn)
	}()

	client := NewClient(clientConn)
	result, err := client.Call[int64](
		"math.add", mathsvc.Operands{A: 10, B: 20},
	)

	if err != nil {
		t.Fatal(err)
	}

	if result != 30 {
		t.Fatalf("got %d, want 30", result)
	}

	_, err = client.Call[int64](
		"math.pow", mathsvc.Operands{A: 2, B: 8},
	)

	var remoteErr *Error
	if !errors.As(err, &remoteErr) || remoteErr.Code != MethodNotFound {
		t.Fatalf("got %v, want %s", err, MethodNotFound)
	}

	clientConn.Close()
	if err := <-done; !errors.Is(err, io.EOF) {
		t.Fatal(err)
	}
}

func mathServer() *Server {

	server := NewServer()
	server.Register("math.add", func(operands mathsvc.Operands) (int64, *Error) {
		return operands.A + operands.B, nil
	})

	return server
}
