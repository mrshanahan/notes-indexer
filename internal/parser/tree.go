package parser

import (
	"errors"
	"fmt"

	"mrshanahan.com/notes-indexer/internal/grammar"
	"mrshanahan.com/notes-indexer/internal/util"
)

type parseTreeNode struct {
	rule       grammar.MDGrammarRule
	tokenIndex int
	children   []int
}

type parseTree struct {
	nodes []*parseTreeNode
	head  int
}

var ErrOutOfBounds error = errors.New("index is out of bounds")

var ErrCannotReaddRoot error = errors.New("attempted to add root node when root node already exists")

func (t *parseTree) Get(idx int) (*parseTreeNode, error) {
	if t.head <= idx {
		return nil, ErrOutOfBounds
	}

	return t.nodes[idx], nil
}

// Add node as a child to the given parent. If parent < 0, attempt to add node as root.
func (t *parseTree) AddChild(parentIdx int, tokenIndex int, rule grammar.MDGrammarRule) (int, error) {
	if parentIdx < 0 {
		if t.head > 0 {
			return -1, ErrCannotReaddRoot
		}
		t.nodes = append(t.nodes, &parseTreeNode{rule, tokenIndex, []int{}})
		t.head += 1
		return 0, nil
	}

	node, err := t.Get(parentIdx)
	if err != nil {
		return -1, err
	}
	t.nodes = append(t.nodes, &parseTreeNode{rule, tokenIndex, []int{}})
	node.children = append(node.children, t.head)
	t.head += 1
	return t.head - 1, nil
}

func (t *parseTree) RemoveChild(parentIdx, childIdx int) error {
	child, err := t.Get(childIdx)
	if err != nil {
		return err
	}

	for _, cidx := range child.children {
		if err := t.RemoveChild(childIdx, cidx); err != nil {
			return err
		}
	}

	if parentIdx >= 0 {
		parent, err := t.Get(parentIdx)
		if err != nil {
			return err
		}

		parent.children = util.Except(parent.children, childIdx)

	}

	t.nodes[childIdx] = nil
	return nil
}

func (t *parseTree) ToRuleInstanceTree() (MDGrammarRuleInstance, error) {
	root, err := t.Get(0)
	if err != nil {
		return nil, err
	}

	return toRuleInstanceTreeR(t, root)
}

func toRuleInstanceTreeR(t *parseTree, n *parseTreeNode) (MDGrammarRuleInstance, error) {
	switch n.rule.GetType() {
	case grammar.RULE_TOKEN:
		tokenRule := n.rule.(*grammar.MDTokenRule)
		return &MDTokenRuleInstance{
			Rule:       tokenRule,
			TokenType:  tokenRule.TokenType,
			TokenIndex: n.tokenIndex,
		}, nil
	case grammar.RULE_REF:
		refRule := n.rule.(*grammar.MDRefRule)
		childNode, err := t.Get(n.children[0])
		if err != nil {
			return nil, err
		}
		childInst, err := toRuleInstanceTreeR(t, childNode)
		if err != nil {
			return nil, err
		}
		return &MDRuleRefInstance{
			Rule:       refRule,
			Name:       refRule.Name,
			Term:       childInst,
			TokenIndex: n.tokenIndex,
		}, nil
	case grammar.RULE_PRODUCT:
		prodRule := n.rule.(*grammar.MDProductRule)
		terms := []MDGrammarRuleInstance{}
		for _, cidx := range n.children {
			childNode, err := t.Get(cidx)
			if err != nil {
				return nil, err
			}
			childInst, err := toRuleInstanceTreeR(t, childNode)
			if err != nil {
				return nil, err
			}
			terms = append(terms, childInst)
		}
		return &MDProductRuleInstance{
			Rule:       prodRule,
			Terms:      terms,
			TokenIndex: n.tokenIndex,
		}, nil
	case grammar.RULE_ATMOSTONE:
		atMostOneRule := n.rule.(*grammar.MDAtMostOneRule)
		terms := []MDGrammarRuleInstance{}
		if len(n.children) > 0 {
			childNode, err := t.Get(n.children[0])
			if err != nil {
				return nil, err
			}
			childInst, err := toRuleInstanceTreeR(t, childNode)
			if err != nil {
				return nil, err
			}
			terms = append(terms, childInst)
		}
		return &MDAtMostOneRuleInstance{
			Rule:       atMostOneRule,
			Terms:      terms,
			TokenIndex: n.tokenIndex,
		}, nil
	default:
		return nil, fmt.Errorf("unsupported rule type: %v", n.rule.GetType())
	}
}

func newParseTree() *parseTree {
	return &parseTree{
		nodes: []*parseTreeNode{},
		head:  0,
	}
}
