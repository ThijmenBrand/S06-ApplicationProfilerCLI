package utils

import (
	"fmt"

	"github.com/maja42/goval"
)

func EvaluateExpression(expression string) (bool, error) {
	eval := goval.NewEvaluator()
	result, err := eval.Evaluate(expression, nil, nil)
	if err != nil {
		fmt.Println("Error evaluating expression:", err)
		return false, err
	}

	return result.(bool), nil
}
