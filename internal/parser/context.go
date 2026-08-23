package parser

import (
	"errors"

	"mrshanahan.com/notes-indexer/internal/grammar"
)

// Rule context - tracker for "decision points" in a parse tree

type MDGrammarRuleContext interface {
	GetRule() grammar.MDGrammarRule
	GetTokenIndex() int
	// GetType() grammar.MDGrammarRuleType
}

type mdUnionRuleContext struct {
	Rule       *grammar.MDUnionRule
	TokenIndex int
	TermIndex  int
}

func (c *mdUnionRuleContext) GetRule() grammar.MDGrammarRule { return c.Rule }

func (c *mdUnionRuleContext) GetTokenIndex() int { return c.TokenIndex }

type mdOnePlusRuleContext struct {
	Rule         *grammar.MDOnePlusRule
	TokenIndex   int
	LastConsumed int
}

func (c *mdOnePlusRuleContext) GetRule() grammar.MDGrammarRule { return c.Rule }

func (c *mdOnePlusRuleContext) GetTokenIndex() int { return c.TokenIndex }

type mdZeroPlusRuleContext struct {
	Rule         *grammar.MDZeroPlusRule
	TokenIndex   int
	LastConsumed int
}

func (c *mdZeroPlusRuleContext) GetRule() grammar.MDGrammarRule { return c.Rule }

func (c *mdZeroPlusRuleContext) GetTokenIndex() int { return c.TokenIndex }

type mdAtMostOneRuleContext struct {
	Rule         *grammar.MDAtMostOneRule
	TokenIndex   int
	LastConsumed int
}

func (c *mdAtMostOneRuleContext) GetRule() grammar.MDGrammarRule { return c.Rule }

func (c *mdAtMostOneRuleContext) GetTokenIndex() int { return c.TokenIndex }

type mdCustomRepeatRuleContext struct {
	Rule         *grammar.MDCustomRepeatRule
	TokenIndex   int
	LastConsumed int
}

func (c *mdCustomRepeatRuleContext) GetRule() grammar.MDGrammarRule { return c.Rule }

func (c *mdCustomRepeatRuleContext) GetTokenIndex() int { return c.TokenIndex }

type mdGenericRuleContext struct {
	Rule       grammar.MDGrammarRule
	TokenIndex int
}

func (c *mdGenericRuleContext) GetRule() grammar.MDGrammarRule { return c.Rule }

func (c *mdGenericRuleContext) GetTokenIndex() int { return c.TokenIndex }

func newContextFromRule(rule grammar.MDGrammarRule, tokenIndex int) MDGrammarRuleContext {
	switch rule.GetType() {
	case grammar.RULE_UNION:
		return &mdUnionRuleContext{
			Rule:       rule.(*grammar.MDUnionRule),
			TokenIndex: tokenIndex,
			TermIndex:  0,
		}
	case grammar.RULE_ONEPLUS:
		return &mdOnePlusRuleContext{
			Rule:         rule.(*grammar.MDOnePlusRule),
			TokenIndex:   tokenIndex,
			LastConsumed: -1,
		}
	case grammar.RULE_ZEROPLUS:
		return &mdZeroPlusRuleContext{
			Rule:         rule.(*grammar.MDZeroPlusRule),
			TokenIndex:   tokenIndex,
			LastConsumed: -1,
		}
	case grammar.RULE_ATMOSTONE:
		return &mdAtMostOneRuleContext{
			Rule:         rule.(*grammar.MDAtMostOneRule),
			TokenIndex:   tokenIndex,
			LastConsumed: -1,
		}
	case grammar.RULE_CUSTOMREPEAT:
		return &mdCustomRepeatRuleContext{
			Rule:         rule.(*grammar.MDCustomRepeatRule),
			TokenIndex:   tokenIndex,
			LastConsumed: -1,
		}
	default:
		return &mdGenericRuleContext{
			Rule:       rule,
			TokenIndex: tokenIndex,
		}
	}
}

// Parser context - context for how a parse tree is being built, including
// the stack of rule contexts

type parserContext struct {
	TokenIndex  int
	Rules       map[string]grammar.MDGrammarRuleDef
	Errors      []error
	Stack       *grammarStack
	ParseTree   *parseTree
	ParentIndex int
	RuleContext MDGrammarRuleContext
	// TODO: Function arg context
	// TODO: Group context
}

func (c *parserContext) AddError(err error) {
	c.Errors = append(c.Errors, err)
}

func (c *parserContext) GetError() error {
	return errors.Join(c.Errors...)
}

func (c *parserContext) RestoreFrom(d parserContext) {
	// Rules are readonly, and we want to preserve errors.
	c.TokenIndex = d.TokenIndex
}

func newParserContext(rules map[string]grammar.MDGrammarRuleDef) *parserContext {
	return &parserContext{
		TokenIndex:  0,
		Rules:       rules,
		Errors:      nil,
		Stack:       newGrammarStack(),
		ParseTree:   newParseTree(),
		ParentIndex: -1,
		RuleContext: nil,
	}
}

// Reset functions - functions for jumping back to a "decision point" based
// on the stack of rule contexts. When we fail to parse a valid input on a
// pass, we may be in a position where the offending rule is not in our
// direct ancestry. Consider the following rule (expressed as regex):
//
//   (a*b|a+bb)c
//
// on the following input:
//
//   aaabbc
//
// Our first pass will parse /a*b/, but can't parse /c/. From a rule tree
// perspective our immediate parent when we fail is the product rule, since
// we successfully parsed the union rule; we have to "jump" to the sibling
// union rule in order to try the next term. In order to that we need to
// track such branching rules via a stack, and then reset our context &
// parse tree to enable that jump.

func parseNodeMatchesRuleContext(node *parseTreeNode, ruleCtx MDGrammarRuleContext) bool {
	return node.tokenIndex == ruleCtx.GetTokenIndex() && node.rule == ruleCtx.GetRule()
}

// NOTE TO SELF: This won't work given the way Parse is written. We don't have a complete MDGrammarRuleInstance
// until we've parsed its descendants, so we can't "reset" it. We will need to store the structure in something
// else that can be composed into a tree-like structure but allows us to construct parents before children,
// e.g. an array-based tree. This can then be assembled into an actual reference-based tree.

// Resets the parse tree so that we are prepared to re-attempt parsing the given rule.

/*
func ResetParseTree(tree *parseTree, toRuleCtx MDGrammarRuleContext) error {
	_, err := resetParseTree(tree, 0, toRuleCtx)
	return err
}

func resetParseTree(tree *parseTree, i int, toRuleCtx MDGrammarRuleContext) (bool, error) {
	// Recursively examine the parse tree's nodes until we match. We want to
	// pass up the node that should replace the given node - if we exactly match,
	// then we want to clear it, so we pass nil. Otherwise we either pass the
	// node back unchanged (if there's no match at the node or descendants) or
	// reconstructed (if we needed to clear a descendant node).

	cur, err := tree.Get(i)
	if err != nil {
		return false, err
	}

	// If exact match, pass up nil, indicating we should clear this node
	if parseNodeMatchesRuleContext(cur, toRuleCtx) {
		return true, nil
	}

	// Otherwise we need to descend recursively & reconstruct if necessary
	for cidx, _ := range cur.children {
		submatch, err := resetParseTree(tree, cur.children[cidx], toRuleCtx)
		if err != nil {
			return false, err
		}
		if submatch {
			switch cur.rule.GetType() {
			case grammar.RULE_UNION:
				tree.
			}
			// Found a match for the rule we're rolling back in this branch
		}
	}

}
*/

var ErrEmptyRuleStack error = errors.New("end of rule stack")

func ResetParseContext(p *parserContext, to MDGrammarRuleContext) (*parserContext, error) {
	return nil, nil
}
