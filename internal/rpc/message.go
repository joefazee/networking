package rpc

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/joefazee/networking/internal/frame"
)

type Request struct {
	ID     uint64          `json:"id"`
	Method string          `json:"method"`
	Params json.RawMessage `json:"params,omitempty"`
}

type Response struct {
	ID     uint64          `json:"id"`
	Result json.RawMessage `json:"result,omitempty"`
	Error  *Error          `json:"error,omitempty"`
}

type Error struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (e *Error) Error() string {
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

func Write(w io.Writer, message any) error {
	payload, err := json.Marshal(message)
	if err != nil {
		return err
	}

	return frame.Write(w, payload)
}

func Read(r io.Reader, message any) error {
	payload, err := frame.Read(r)
	if err != nil {
		return err
	}

	return json.Unmarshal(payload, message)
}
