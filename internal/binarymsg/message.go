package binarymsg

const (
	Add uint8 = iota + 1
	Subtract
	Multiply
	Divide
)

type Request struct {
	Operation uint8
	A         int64
	B         int64
}

type Response struct {
	Failed uint8
	Result int64
}

func OperationName(operation uint8) string {
	switch operation {
	case Add:
		return "ADD"
	case Subtract:
		return "SUB"
	case Multiply:
		return "MUL"
	case Divide:
		return "DIV"
	default:
		return ""
	}
}
