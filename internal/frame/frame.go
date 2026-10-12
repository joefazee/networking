package frame

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
)

const MaxSize = 1 << 20

func Write(w io.Writer, payload []byte) error {
	if len(payload) == 0 || len(payload) > MaxSize {
		return fmt.Errorf("invalid frame size %d", len(payload))
	}

	data := make([]byte, 4+len(payload))

	binary.BigEndian.PutUint32(data[:4], uint32(len(payload)))

	copy(data[4:], payload)

	_, err := io.Copy(w, bytes.NewReader(data))

	return err

}

func Read(r io.Reader) ([]byte, error) {
	var header [4]byte
	if _, err := io.ReadFull(r, header[:]); err != nil {
		return nil, err
	}

	size := binary.BigEndian.Uint32(header[:])
	if size == 0 || size > MaxSize {
		return nil, fmt.Errorf("invalid frame size %d", size)
	}

	payload := make([]byte, size)
	_, err := io.ReadFull(r, payload)

	return payload, err
}
