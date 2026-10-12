package rpc

import (
	"errors"
	"io"
	"net"
	"testing"
	"time"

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

func TestCallOverTCP(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()

	done := make(chan error, 1)
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			done <- err
			return
		}
		defer conn.Close()

		done <- mathServer().ServeConn(conn)

	}()

	conn, err := net.Dial("tcp", listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(time.Second))

	result, err := NewClient(conn).Call[int64](
		"math.add", mathsvc.Operands{A: 20, B: 22},
	)

	if err != nil || result != 42 {
		t.Fatalf("result=%d err=%v", result, err)
	}

	conn.Close()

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
