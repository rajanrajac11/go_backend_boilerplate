package common

type Request[T any] struct {
	Body T
}
