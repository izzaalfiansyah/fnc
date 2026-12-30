package api

import "fnc/core/contract"

func SendSucess[T any](message string, data T) *contract.Response[contract.ResponseSuccess[T]] {
	return &contract.Response[contract.ResponseSuccess[T]]{
		Body: contract.ResponseSuccess[T]{
			Message: message,
			Data:    data,
		},
	}
}
