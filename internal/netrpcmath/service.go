package netrpcmath

import "github.com/joefazee/networking/internal/mathsvc"

type Service struct{}

func (Service) Add(operands mathsvc.Operands, result *int64) error {

	*result, _ = mathsvc.Calculate("ADD", operands.A, operands.B)

	return nil
}
