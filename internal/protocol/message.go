package protocol

type Request struct {
	Operation string `json:"operation"`
	A         int64  `json:"a"`
	B         int64  `json:"b"`
}

type Response struct {
	Result int64  `json:"result,omitempty"`
	Error  string `json:"error,omitempty"`
}
