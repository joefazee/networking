package rpc

import (
	"encoding/json"
	"net"
	"time"
)

const (
	MethodNotFound = "METHOD_NOT_FOUND"
	InvalidParams  = "INVALID_PARAMS"
	InternalError  = "INTERNAL_ERROR"
)

type handler func(json.RawMessage) (any, *Error)

type Server struct {
	handlers map[string]handler
}

func NewServer() *Server {
	return &Server{
		handlers: make(map[string]handler),
	}
}

func (s *Server) Register[Params, Result any](method string, call func(Params) (Result, *Error)) {
	s.handlers[method] = func(raw json.RawMessage) (any, *Error) {
		var params Params
		if err := json.Unmarshal(raw, &params); err != nil {
			return nil, &Error{Code: InvalidParams, Message: err.Error()}
		}
		return call(params)
	}

}

func (s *Server) ServeConn(conn net.Conn) error {
	for {

		conn.SetDeadline(time.Now().Add(5 * time.Second))

		var request Request
		if err := Read(conn, &request); err != nil {
			return err
		}

		response := Response{ID: request.ID}

		handler, ok := s.handlers[request.Method]
		if !ok {
			response.Error = &Error{Code: MethodNotFound, Message: request.Method}
		} else {
			result, rpcErr := handler(request.Params)
			response.Error = rpcErr
			if rpcErr == nil {
				encoded, err := json.Marshal(result)
				if err != nil {
					response.Error = &Error{Code: InternalError, Message: "could not encode result"}
				} else {
					response.Result = encoded
				}
			}
		}

		if err := Write(conn, response); err != nil {
			return err
		}

	}
}
