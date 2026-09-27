package parser

import (
	"errors"

	"mrshanahan.com/notes-indexer/internal/grammar"
)

type Stack[T any] struct {
	items []T
	head  int
}

func (s *Stack[T]) Push(i T) {
	s.items = append(s.items, i)
	s.head += 1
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

func newRuleContextNodeStack() *Stack[*MDGrammarRuleContextCursorNode] {
	return &Stack[*MDGrammarRuleContextCursorNode]{
		items: []*MDGrammarRuleContextCursorNode{},
		head:  -1,
	}
}

func newRuleStack() *Stack[grammar.MDGrammarRule] {
	return &Stack[grammar.MDGrammarRule]{
		items: []grammar.MDGrammarRule{},
		head:  -1,
	}
}
