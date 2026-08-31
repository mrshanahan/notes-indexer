package parser

import (
	"errors"
)

// - Make default size (10?)
// - Use as ring buffer
// - When reached end, eat it & double cap

type Queue[T any] struct {
	items []T
	head  int
	tail  int
}

func (s *Queue[T]) indexMod(i int) int {
	return i % len(s.items)
}

func (s *Queue[T]) checkResize() {
	if s.indexMod(s.tail+1) == s.head {
		// TODO: Make this work even if we're not actually at max
		oldLen := len(s.items)
		newItems := make([]T, oldLen*2)
		headToEnd := oldLen - s.head
		if s.head < s.tail {
			copy(newItems[0:oldLen], s.items[s.head:s.tail])
		} else {
			copy(newItems[0:headToEnd], s.items[s.head:oldLen])
			copy(newItems[headToEnd:], s.items[0:s.tail])
		}
		s.items = newItems
		s.head = 0
		s.tail = oldLen - 1
	}
}

func (s *Queue[T]) Enqueue(i T) {
	s.checkResize()
	s.items[s.tail] = i
	s.tail = s.indexMod(s.tail + 1)
}

func (s *Queue[T]) IsEmpty() bool {
	return s.head == s.tail
}

var ErrEmptyQueue error = errors.New("Queue is empty")

func (s *Queue[T]) Dequeue() (*T, error) {
	if s.IsEmpty() {
		return nil, ErrEmptyQueue
	}
	itemptr := &s.items[s.head]
	s.head = s.indexMod(s.head + 1)
	return itemptr, nil
}

func newQueue[T any]() *Queue[T] {
	return &Queue[T]{
		items: make([]T, 10),
		head:  0,
		tail:  0,
	}
}
