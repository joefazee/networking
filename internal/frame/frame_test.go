package frame

import (
	"bytes"
	"encoding/binary"
	"testing"
	"testing/iotest"
)

func TestRoundTripFragmentedReads(t *testing.T) {

	var wire bytes.Buffer
	want := []byte(`{"operation":"ADD","a":"10","b":"20"}`)
	if err := Write(&wire, want); err != nil {
		t.Fatal(err)
	}

	got, err := Read(iotest.OneByteReader(&wire))
	if err != nil {
		t.Fatal(err)
	}

	if !bytes.Equal(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestRejectsLargeFrame(t *testing.T) {
	header := binary.BigEndian.AppendUint32(nil, MaxSize+1)
	if _, err := Read(bytes.NewReader(header)); err == nil {
		t.Fatal("expected an error to be shown")
	}
}
