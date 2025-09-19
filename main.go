package main

import (
	"fmt"

	"github.com/Xlussov/Queue-implementation/queue"
)


type Queue[T any] interface {
	Enqueue(item T) 
	Dequeue() (T, error)
	Peek() T

	isEmpty() bool
	len() int
}

func main() {
	q := queue.New[int]()
	q.Display()

	q.Enqueue(1)
	q.Enqueue(2)
	q.Enqueue(3)

	q.Display()
	
	item, err := q.Peek(); 
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println(item)

	q.Display()

	item, err = q.Dequeue(); 
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println(item)

	q.Display()
}