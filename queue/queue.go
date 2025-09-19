package queue

import (
	"errors"
	"fmt"
)


type Queue[T any] struct {
	items []T
}

func New[T any]() *Queue[T] {
	return &Queue[T]{
		items: []T{},
	}
}

func (q *Queue[T]) Enqueue(item T) {
	q.items = append(q.items, item)
}

func (q *Queue[T]) Dequeue() (T, error){
	if isEmpty := q.IsEmpty(); isEmpty {
		var zero T
		return zero, errors.New("Queue is empty")
	}
	item := q.items[0]
	q.items = q.items[1:]
	return item, nil
}

func (q *Queue[T]) Peek() (T, error) {
	if isEmpty := q.IsEmpty(); isEmpty {
		var zero T
		return zero, errors.New("Queue is empty")
	}
	item := q.items[0]
	return item, nil
}

func (q *Queue[T]) Display() () {
	var out string
	for item := range q.items {
		out = fmt.Sprintf("%s %d", out, item)
	}
	if len(q.items) == 0 {
		fmt.Println("Queue is empty!")
		return
	}
	fmt.Printf("Queue els:%s \n", out)
}

func (q *Queue[T]) Len() int {
	return len(q.items)
}

func (q *Queue[T]) IsEmpty() bool {
	return len(q.items) == 0 
}
