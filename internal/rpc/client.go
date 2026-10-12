package rpc

import (
	"encoding/json"
	"fmt"
	"io"
)

type Client struct {
	conn   io.ReadWriter
	nextID uint64
}

func NewClient(conn io.ReadWriter) *Client {
	return &Client{conn: conn}
}

func (c *Client) Call[Result, Params any](method string, params Params) (Result, error) {
	var zero Result

	c.nextID++
	requestID := c.nextID

	rawParams, err := json.Marshal(params)
	if err != nil {
		return zero, err
	}

	request := Request{ID: requestID, Method: method, Params: rawParams}
	if err := Write(c.conn, request); err != nil {
		return zero, err
	}

	var response Response
	if err := Read(c.conn, &response); err != nil {
		return zero, err
	}

	if response.ID != requestID {
		return zero, fmt.Errorf("unexpected response ID %d", response.ID)
	}

	if response.Error != nil {
		return zero, response.Error
	}

	var result Result
	if err := json.Unmarshal(response.Result, &result); err != nil {
		return zero, err
	}

	return result, nil

}
