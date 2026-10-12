package mathsvc

import (
	"errors"
	"fmt"
	"strings"
)

type Operands struct {
	A int64 `json:"a"`
	B int64 `json:"b"`
}

// Calculate applies the operation to a and b e.g ADD 10 20 = 10 + 20
func Calculate(operation string, a, b int64) (int64, error) {

	switch strings.ToUpper(operation) {
	case "ADD":
		return a + b, nil
	case "SUB":
		return a - b, nil
	case "MUL":
		return a * b, nil
	case "DIV":
		if b == 0 {
			return 0, errors.New("division by zero is not allowed")
		}

		return a / b, nil
	default:
		return 0, fmt.Errorf("unknown operation: %q", operation)
	}
}
