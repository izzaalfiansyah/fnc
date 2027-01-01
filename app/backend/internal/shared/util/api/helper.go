package api

import "fnc/internal/core/contract"

func SendSuccess[T any](message string, data T) *contract.Response[contract.ResponseSuccess[T]] {
	return &contract.Response[contract.ResponseSuccess[T]]{
		Body: contract.ResponseSuccess[T]{
			Message: message,
			Data:    data,
		},
	}
}
