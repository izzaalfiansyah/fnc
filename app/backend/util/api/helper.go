package api

func SendSucess[T any](message string, data T) *Response[ResponseSuccess[T]] {
	return &Response[ResponseSuccess[T]]{
		Body: ResponseSuccess[T]{
			Message: message,
			Data:    data,
		},
	}
}
