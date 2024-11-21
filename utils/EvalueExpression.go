package utils

import (
	"github.com/maja42/goval"
)

func EvaluateExpression(expression string) (bool, error) {
	if expression == "" {
		return true, nil
	}

	eval := goval.NewEvaluator()
	result, err := eval.Evaluate(expression, nil, nil)
	if err != nil {
		return false, err
	}

	return result.(bool), nil
}
