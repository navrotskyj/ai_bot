package utils

import "github.com/pkg/errors"

var (
	ErrQueueEmpty = errors.New("queue empty")
	ErrQueueFull  = errors.New("queue full")
)

type Queue[T any] interface {
	Enqueue(T)
	Dequeue() (T, error)
	Len() int
}

type SliceQueue[T any] []T

func NewSliceQueue[T any]() Queue[T] {
	return &SliceQueue[T]{}
}

func (q *SliceQueue[T]) Len() int {
	return len(*q)
}

func (q *SliceQueue[T]) Enqueue(value T) {
	*q = append(*q, value)
}

func (q *SliceQueue[T]) Dequeue() (T, error) {
	queue := *q
	if len(*q) > 0 {
		card := queue[0]
		*q = queue[1:]
		return card, nil
	}

	var empty T
	return empty, ErrQueueEmpty
}
