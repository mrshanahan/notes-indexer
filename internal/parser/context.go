package parser

import (
	"errors"
	"fmt"
	"slices"

	"mrshanahan.com/notes-indexer/internal/grammar"
)

// Rule context - tracker for "decision points" in a parse tree

type MDGrammarRuleContext interface {
	GetRule() grammar.MDGrammarRule
	GetTokenIndex() int
	Unwind() MDGrammarRuleContext
	// GetType() grammar.MDGrammarRuleType
}

type mdUnionRuleContext struct {
	Rule       *grammar.MDUnionRule
	TokenIndex int
	TermIndex  int
}

func (c *mdUnionRuleContext) GetRule() grammar.MDGrammarRule { return c.Rule }

func (c *mdUnionRuleContext) GetTokenIndex() int { return c.TokenIndex }

func (c *mdUnionRuleContext) Unwind() MDGrammarRuleContext {
	if c.TermIndex < len(c.Rule.Terms)-1 {
		return &mdUnionRuleContext{
			Rule:       c.Rule,
			TokenIndex: c.TokenIndex,
			TermIndex:  c.TermIndex + 1,
		}
	}
	return nil
}

type mdOnePlusRuleContext struct {
	Rule         *grammar.MDOnePlusRule
	TokenIndex   int
	LastConsumed int
}

func (c *mdOnePlusRuleContext) GetRule() grammar.MDGrammarRule { return c.Rule }

func (c *mdOnePlusRuleContext) GetTokenIndex() int { return c.TokenIndex }

func (c *mdOnePlusRuleContext) Unwind() MDGrammarRuleContext {
	if c.LastConsumed > 1 {
		return &mdOnePlusRuleContext{
			Rule:         c.Rule,
			TokenIndex:   c.TokenIndex,
			LastConsumed: c.LastConsumed - 1,
		}
	}
	return nil
}

type mdZeroPlusRuleContext struct {
	Rule         *grammar.MDZeroPlusRule
	TokenIndex   int
	LastConsumed int
}

func (c *mdZeroPlusRuleContext) GetRule() grammar.MDGrammarRule { return c.Rule }

func (c *mdZeroPlusRuleContext) GetTokenIndex() int { return c.TokenIndex }

func (c *mdZeroPlusRuleContext) Unwind() MDGrammarRuleContext {
	if c.LastConsumed > 0 {
		return &mdZeroPlusRuleContext{
			Rule:         c.Rule,
			TokenIndex:   c.TokenIndex,
			LastConsumed: c.LastConsumed - 1,
		}
	}
	return nil
}

type mdAtMostOneRuleContext struct {
	Rule         *grammar.MDAtMostOneRule
	TokenIndex   int
	LastConsumed int
}

func (c *mdAtMostOneRuleContext) GetRule() grammar.MDGrammarRule { return c.Rule }

func (c *mdAtMostOneRuleContext) GetTokenIndex() int { return c.TokenIndex }

func (c *mdAtMostOneRuleContext) Unwind() MDGrammarRuleContext {
	if c.LastConsumed > 0 {
		return &mdAtMostOneRuleContext{
			Rule:         c.Rule,
			TokenIndex:   c.TokenIndex,
			LastConsumed: c.LastConsumed - 1,
		}
	}
	return nil
}

type mdCustomRepeatRuleContext struct {
	Rule         *grammar.MDCustomRepeatRule
	TokenIndex   int
	LastConsumed int
}

func (c *mdCustomRepeatRuleContext) GetRule() grammar.MDGrammarRule { return c.Rule }

func (c *mdCustomRepeatRuleContext) GetTokenIndex() int { return c.TokenIndex }

func (c *mdCustomRepeatRuleContext) Unwind() MDGrammarRuleContext {
	if c.LastConsumed > c.Rule.From {
		return &mdCustomRepeatRuleContext{
			Rule:         c.Rule,
			TokenIndex:   c.TokenIndex,
			LastConsumed: c.LastConsumed - 1,
		}
	}
	return nil
}

type mdProductRuleContext struct {
	Rule       *grammar.MDProductRule
	TokenIndex int
	TermIndex  int
}

func (c *mdProductRuleContext) GetRule() grammar.MDGrammarRule { return c.Rule }

func (c *mdProductRuleContext) GetTokenIndex() int { return c.TokenIndex }

func (c *mdProductRuleContext) Unwind() MDGrammarRuleContext {
	// TODO: Something more correct here
	return nil
}

type mdRuleRefRuleContext struct {
	Rule           *grammar.MDRefRule
	ReferencedRule grammar.MDGrammarRule
	TokenIndex     int
	Visited        bool
}

func (c *mdRuleRefRuleContext) GetRule() grammar.MDGrammarRule { return c.Rule }

func (c *mdRuleRefRuleContext) GetTokenIndex() int { return c.TokenIndex }

func (c *mdRuleRefRuleContext) Unwind() MDGrammarRuleContext {
	// TODO: Something more correct here
	return nil
}

type mdGenericRuleContext struct {
	Rule       grammar.MDGrammarRule
	TokenIndex int
}

func (c *mdGenericRuleContext) GetRule() grammar.MDGrammarRule { return c.Rule }

func (c *mdGenericRuleContext) GetTokenIndex() int { return c.TokenIndex }

func (c *mdGenericRuleContext) Unwind() MDGrammarRuleContext {
	return c // TODO: Get rid of this? panic?
}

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
	case grammar.RULE_PRODUCT:
		return &mdProductRuleContext{
			Rule:       rule.(*grammar.MDProductRule),
			TokenIndex: tokenIndex,
			TermIndex:  -1,
		}
	case grammar.RULE_REF:
		return &mdRuleRefRuleContext{
			Rule:       rule.(*grammar.MDRefRule),
			TokenIndex: tokenIndex,
			Visited:    false,
		}
	default:
		return &mdGenericRuleContext{
			Rule:       rule,
			TokenIndex: tokenIndex,
		}
	}
}

type MDGrammarRuleContextCursor interface {
	Current() MDGrammarRuleContext
	Next(curTokenIndex int) (MDGrammarRuleContext, error)
	HasNext() bool
	Reset(node *MDGrammarRuleContextCursorNode)
}

type mdGrammarRuleContextCursor struct {
	current *MDGrammarRuleContextCursorNode
	rules   map[string]grammar.MDGrammarRuleDef
}

type MDGrammarRuleContextCursorNode struct {
	context  MDGrammarRuleContext
	children []*MDGrammarRuleContextCursorNode
	parent   *MDGrammarRuleContextCursorNode
}

func (c *mdGrammarRuleContextCursor) Current() MDGrammarRuleContext {
	if c.current == nil {
		return nil
	}
	return c.current.context
}

func (c *mdGrammarRuleContextCursor) Next(curTokenIndex int) (MDGrammarRuleContext, error) {
	cur := c.current
	switch cur.context.GetRule().GetType() {
	case grammar.RULE_TOKEN,
		grammar.RULE_UNION,
		grammar.RULE_ATMOSTONE,
		grammar.RULE_CUSTOMREPEAT,
		grammar.RULE_ONEPLUS,
		grammar.RULE_ZEROPLUS,
		grammar.RULE_LITERAL,
		grammar.RULE_FUNC_REF:
		if cur.parent != nil {
			c.current = cur.parent
			return c.Next(curTokenIndex)
		}
		return nil, nil
	case grammar.RULE_REF:
		refRule := cur.context.(*mdRuleRefRuleContext)
		if refRule.Visited {
			if cur.parent != nil {
				c.current = cur.parent
				return c.Next(curTokenIndex)
			}
			return nil, nil
		}
		if refRule.ReferencedRule == nil {
			if refDef, prs := c.rules[refRule.Rule.Name]; prs {
				refRule.ReferencedRule = refDef.Rule
			} else {
				return nil, fmt.Errorf("rule referenced but not defined: %s", refRule.Rule.Name)
			}
		}
		refRule.Visited = true
		newCtx := newContextFromRule(refRule.ReferencedRule, curTokenIndex)
		c.current = &MDGrammarRuleContextCursorNode{
			context:  newCtx,
			children: []*MDGrammarRuleContextCursorNode{},
			parent:   c.current,
		}
		return newCtx, nil
	case grammar.RULE_PRODUCT:
		prodRule := cur.context.(*mdProductRuleContext)
		if prodRule.TermIndex >= len(prodRule.Rule.Terms)-1 {
			if cur.parent != nil {
				c.current = cur.parent
				return c.Next(curTokenIndex)
			}
			return nil, nil
		}
		prodRule.TermIndex += 1
		newCtx := newContextFromRule(prodRule.Rule.Terms[prodRule.TermIndex], curTokenIndex)
		c.current = &MDGrammarRuleContextCursorNode{
			context:  newCtx,
			children: []*MDGrammarRuleContextCursorNode{},
			parent:   c.current,
		}
		return newCtx, nil
	default:
		panic(fmt.Sprintf("unsupported type: %v", cur.context.GetRule().GetType()))
	}
}

func (c *mdGrammarRuleContextCursor) HasNext() bool {
	cur := c.current
	for cur != nil {
		switch cur.context.GetRule().GetType() {
		case grammar.RULE_TOKEN,
			grammar.RULE_UNION,
			grammar.RULE_ATMOSTONE,
			grammar.RULE_CUSTOMREPEAT,
			grammar.RULE_ONEPLUS,
			grammar.RULE_ZEROPLUS,
			grammar.RULE_LITERAL,
			grammar.RULE_FUNC_REF:
			if cur.parent == nil {
				return false
			}
			cur = cur.parent
		case grammar.RULE_REF:
			refRule := cur.context.(*mdRuleRefRuleContext)
			if refRule.Visited {
				if cur.parent == nil {
					return false
				}
				cur = cur.parent
			} else {
				return true
			}
		case grammar.RULE_PRODUCT:
			prodRule := cur.context.(*mdProductRuleContext)
			if prodRule.TermIndex >= len(prodRule.Rule.Terms)-1 {
				if cur.parent == nil {
					return false
				}
				cur = cur.parent
			} else {
				return true
			}
		default:
			panic(fmt.Sprintf("unsupported type: %v", cur.context.GetRule().GetType()))
		}
	}
	return false
}

func (c *mdGrammarRuleContextCursor) Reset(node *MDGrammarRuleContextCursorNode) {
	c.current = node
}

func NewContextCursor(root grammar.MDGrammarRule, rules map[string]grammar.MDGrammarRuleDef) MDGrammarRuleContextCursor {
	return &mdGrammarRuleContextCursor{
		current: &MDGrammarRuleContextCursorNode{
			context:  newContextFromRule(root, 0),
			children: []*MDGrammarRuleContextCursorNode{},
			parent:   nil,
		},
		rules: rules,
	}
}

// Parser context - context for how a parse tree is being built, including
// the stack of rule contexts

type parserContext struct {
	TokenIndex  int
	RootRule    string
	Rules       map[string]grammar.MDGrammarRuleDef
	Errors      []error
	Stack       *Stack[*MDGrammarRuleContextCursorNode]
	ParseTree   *parseTree
	ParentIndex int

	RuleContext MDGrammarRuleContext
	// TODO: Function arg context
	// TODO: Group context
}

func (c *parserContext) GetRootRuleDef() grammar.MDGrammarRuleDef {
	return c.Rules[c.RootRule]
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

func initParserContext(rules map[string]grammar.MDGrammarRuleDef) (*parserContext, error) {
	roots := []string{}
	for name, rule := range rules {
		if rule.IsRoot {
			roots = append(roots, name)
		}
	}
	if len(roots) == 0 {
		return nil, fmt.Errorf("invalid grammar rules - no root rule found")
	} else if len(roots) > 1 {
		slices.Sort(roots)
		return nil, fmt.Errorf("invalid grammar rules - multiple root rules found: %v", roots)
	}

	root := roots[0]
	ctx := newParserContext(root, rules)
	return ctx, nil
}

func newParserContext(rootRule string, rules map[string]grammar.MDGrammarRuleDef) *parserContext {
	return &parserContext{
		TokenIndex:  0,
		RootRule:    rootRule,
		Rules:       rules,
		Errors:      nil,
		Stack:       newRuleContextNodeStack(),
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

func ResetParseTree(tree *parseTree, toRuleCtx MDGrammarRuleContext) (int, error) {
	return resetParseTree(tree, 0, toRuleCtx)
}

func resetParseTree(tree *parseTree, i int, toRuleCtx MDGrammarRuleContext) (int, error) {
	// Recursively examine the parse tree's nodes until we match. We want to
	// pass up the node that should replace the given node - if we exactly match,
	// then we want to clear it, so we pass nil. Otherwise we either pass the
	// node back unchanged (if there's no match at the node or descendants) or
	// reconstructed (if we needed to clear a descendant node).

	cur, err := tree.Get(i)
	if err != nil {
		return -1, err
	}

	// If we match the given node, clear all children & return the
	// current index as the matching one.
	if parseNodeMatchesRuleContext(cur, toRuleCtx) {
		for _, cidx := range cur.children {
			if err := tree.RemoveChild(i, cidx); err != nil {
				return -1, err
			}
		}
		return i, nil
	}
	// If no match at this node, check children. Stop & return matching index
	// if non-negative.
	j := 0
	var matchcidx int = -1
	var matchj int = -1
	for j < len(cur.children) && matchcidx < 0 {
		cidx := cur.children[j]
		matchcidx, err := resetParseTree(tree, cur.children[cidx], toRuleCtx)
		if err != nil {
			return matchcidx, err
		}
		if matchcidx >= 0 {
			matchj = j
		}
	}

	// Cases:
	// - Union: single child - don't clear
	// - Product: potentially multiple children - clear all after parsed
	// - *,+,?,{}: potentially multiple children - clear all after parsed

	// If a descendant matched, we have to make sure that we clear any siblings after the relevant ancestor.
	if matchcidx >= 0 {
		// NB: matchj+1 here will clear all children after the matching node (e.g. for product or + rules)
		// but will also skip clearing the single child of a union node
		for j := matchj + 1; j < len(cur.children); j++ {
			if err := tree.RemoveChild(i, cur.children[j]); err != nil {
				return -1, err
			}
		}
		return matchcidx, nil
	}

	// No matching node on this branch - not an issue
	return -1, nil
}

var (
	ErrEmptyRuleStack           error = errors.New("end of rule stack")
	ErrNoMatchingNodeForContext error = errors.New("rule context had no matching node in parse tree")
)

func (p *parserContext) ResetTo(ruleContext MDGrammarRuleContext) error {
	p.RuleContext = ruleContext
	p.TokenIndex = ruleContext.GetTokenIndex()
	parentIndex, err := ResetParseTree(p.ParseTree, ruleContext)
	if err != nil {
		return err
	}
	if parentIndex < 0 {
		return ErrNoMatchingNodeForContext
	}
	p.ParentIndex = parentIndex
	return nil
}
