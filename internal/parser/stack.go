package parser

import (
	"errors"
)

type Stack[T any] struct {
	items []T
	head  int
}

func NewStack[T any]() *Stack[T] {
	return &Stack[T]{
		items: []T{},
		head:  -1,
	}
}
func (s *Stack[T]) Push(i T) {
	s.head += 1
	if len(s.items) <= s.head {
		s.items = append(s.items, i)
	} else {
		s.items[s.head] = i
	}
}

func (s *Stack[T]) IsEmpty() bool {
	return s.head < 0
}

var ErrEmptyStack error = errors.New("stack is empty")

func (s *Stack[T]) Pop() (*T, error) {
	if s.head < 0 {
		return nil, ErrEmptyStack
	}
	cur := s.head
	s.head -= 1
	return &s.items[cur], nil
}
