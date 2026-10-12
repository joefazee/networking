package rpc

import (
	"bytes"
	"encoding/json"
	"testing"
)

func TestMessageRoundTrip(t *testing.T) {

	want := Request{
		ID:     1,
		Method: "math.add",
		Params: json.RawMessage(`{"a":10,"b":20}`),
	}

	var wire bytes.Buffer
	if err := Write(&wire, want); err != nil {
		t.Fatal(err)
	}

	var got Request
	if err := Read(&wire, &got); err != nil {
		t.Fatal(err)
	}

	if got.ID != want.ID || got.Method != want.Method || !bytes.Equal(got.Params, want.Params) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}
