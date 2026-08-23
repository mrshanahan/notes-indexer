package parser

import (
	"errors"
	"fmt"

	"mrshanahan.com/notes-indexer/internal/grammar"
)

type grammarStackItemType int

var errEmptyStack error = errors.New("stack is empty")

const (
	STACK_UNION grammarStackItemType = iota
	STACK_ZEROPLUS
	STACK_ONEPLUS
	STACK_ATMOSTONE
	STACK_CUSTOMREPEAT
)

type grammarStackItem interface {
	GetType() grammarStackItemType
	GetRule() grammar.MDGrammarRule
}

type unionRuleStackItem struct {
	LastIndex int
	Rule      *grammar.MDUnionRule
}

func (i unionRuleStackItem) GetType() grammarStackItemType { return STACK_UNION }

func (i unionRuleStackItem) GetRule() grammar.MDGrammarRule { return i.Rule }

type zeroPlusRuleStackItem struct {
	LastConsumed int
	Rule         *grammar.MDZeroPlusRule
}

func (i zeroPlusRuleStackItem) GetType() grammarStackItemType { return STACK_ZEROPLUS }

func (i zeroPlusRuleStackItem) GetRule() grammar.MDGrammarRule { return i.Rule }

type onePlusRuleStackItem struct {
	LastConsumed int
	Rule         *grammar.MDOnePlusRule
}

func (i onePlusRuleStackItem) GetType() grammarStackItemType { return STACK_ONEPLUS }

func (i onePlusRuleStackItem) GetRule() grammar.MDGrammarRule { return i.Rule }

type atMostOneRuleStackItem struct {
	LastConsumed int
	Rule         *grammar.MDAtMostOneRule
}

func (i atMostOneRuleStackItem) GetType() grammarStackItemType { return STACK_ATMOSTONE }

func (i atMostOneRuleStackItem) GetRule() grammar.MDGrammarRule { return i.Rule }

type customRepeatRuleStackItem struct {
	LastConsumed int
	Rule         *grammar.MDCustomRepeatRule
}

func (i customRepeatRuleStackItem) GetType() grammarStackItemType { return STACK_CUSTOMREPEAT }

func (i customRepeatRuleStackItem) GetRule() grammar.MDGrammarRule { return i.Rule }

type grammarStack struct {
	items []grammarStackItem
	head  int
}

func (s *grammarStack) push(i grammarStackItem) {
	s.items = append(s.items, i)
	s.head += 1
}

func (s *grammarStack) isEmpty() bool {
	return s.head >= 0
}

// func (s *grammarStack) popGrammarItem()

func (s *grammarStack) pop() (grammarStackItem, error) {
	if s.head < 0 {
		return nil, errEmptyStack
	}
	cur := s.head
	s.head -= 1
	return s.items[cur], nil
}

func (s *grammarStack) popAndValidate(i grammarStackItem) error {
	j, err := s.pop()
	if err != nil {
		return err
	}

	if j.GetRule() != i.GetRule() {
		return fmt.Errorf("popped item does not match given item - expected %v, got %v", i.GetRule(), j.GetRule())
	}

	return nil
}

func newGrammarStack() *grammarStack {
	return &grammarStack{
		items: []grammarStackItem{},
		head:  -1,
	}
}
