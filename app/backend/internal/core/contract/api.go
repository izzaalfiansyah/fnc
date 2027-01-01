package contract

type Request[T any] struct {
	Body T
}

type Response[T any] struct {
	Body T
}

type ResponseSuccess[T any] struct {
	Message string `json:"message"`
	Data    T      `json:"data"`
}
