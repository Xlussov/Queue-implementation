package queue

import (
	"testing"
)

func TestQueue_EnqueueDequeue(t *testing.T) {
	q := New[int]()

	if !q.IsEmpty() {
		t.Error("expected queue to be empty")
	}

	q.Enqueue(10)
	q.Enqueue(20)

	if q.Len() != 2 {
		t.Errorf("expected len=2, got %d", q.Len())
	}

	item, err := q.Peek()
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if item != 10 {
		t.Errorf("expected 20, got %d", item)
	}

	item, err = q.Dequeue()
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if item != 10 {
		t.Errorf("expected 10, got %d", item)
	}

	item, err = q.Dequeue()
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if item != 20 {
		t.Errorf("expected 20, got %d", item)
	}

	if !q.IsEmpty() {
		t.Error("expected queue to be empty after dequeues")
	}

	_, err = q.Dequeue()
	if err == nil {
		t.Error("expected error when dequeuing from empty queue")
	}
}
