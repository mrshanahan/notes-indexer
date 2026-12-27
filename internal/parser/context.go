package parser

import (
	"errors"
	"fmt"
	"slices"

	"mrshanahan.com/notes-indexer/internal/grammar"
)

// Parsing rule context - v2 of this shit

type MDGrammarRuleParsingContext interface {
	GetTokenIndex() int
	GetParent() MDGrammarRuleParsingContext
	GetRule() grammar.MDGrammarRule
	MarkParsed()
	MarkFailed()
	GetIsParsed() bool
	Advance() bool
	AddChild(child MDGrammarRuleParsingContext)
}

type mdGrammarRuleParsingContext struct {
	Parent     MDGrammarRuleParsingContext
	TokenIndex int
	IsParsed   bool // maybe use this instead of Visited
}

type mdProductRuleParsingContext struct {
	mdGrammarRuleParsingContext
	Rule        *grammar.MDProductRule
	ParsedTerms []MDGrammarRuleParsingContext
	// LastTermParsed int
	TermToParse int // TODO: do we need this?
}

func (ctx *mdProductRuleParsingContext) GetTokenIndex() int {
	return ctx.TokenIndex
}

func (ctx *mdProductRuleParsingContext) GetParent() MDGrammarRuleParsingContext {
	return ctx.Parent
}

func (ctx *mdProductRuleParsingContext) GetRule() grammar.MDGrammarRule {
	return ctx.Rule
}

func (ctx *mdProductRuleParsingContext) MarkParsed() {
	ctx.TermToParse += 1
	if ctx.TermToParse > len(ctx.Rule.Terms)-1 {
		ctx.IsParsed = true
		if ctx.Parent != nil {
			ctx.Parent.MarkParsed()
		}
	}
}

func (ctx *mdProductRuleParsingContext) MarkFailed() {
	// TODO: Truncate parsed terms here?
	ctx.IsParsed = false
	if ctx.Parent != nil {
		ctx.Parent.MarkFailed()
	}
}

func (ctx *mdProductRuleParsingContext) GetIsParsed() bool {
	return ctx.IsParsed
}

func (ctx *mdProductRuleParsingContext) Advance() bool {
	panic("should never call Advance() on a product rule parsing context")
}

func (ctx *mdProductRuleParsingContext) AddChild(child MDGrammarRuleParsingContext) {
	ctx.ParsedTerms = append(ctx.ParsedTerms, child)
	ctx.TermToParse += 1
}

type mdUnionRuleParsingContext struct {
	mdGrammarRuleParsingContext
	Rule       *grammar.MDUnionRule
	ParsedTerm MDGrammarRuleParsingContext
	// LastTermParsed int
	TermToParse int
}

func (ctx *mdUnionRuleParsingContext) GetTokenIndex() int {
	return ctx.TokenIndex
}

func (ctx *mdUnionRuleParsingContext) GetParent() MDGrammarRuleParsingContext {
	return ctx.Parent
}

func (ctx *mdUnionRuleParsingContext) GetRule() grammar.MDGrammarRule {
	return ctx.Rule
}

func (ctx *mdUnionRuleParsingContext) MarkParsed() {
	ctx.IsParsed = true
	if ctx.Parent != nil {
		ctx.Parent.MarkParsed()
	}
}

func (ctx *mdUnionRuleParsingContext) MarkFailed() {
	// We do not advance the context here - we do that via Advance()
	ctx.IsParsed = false
	ctx.ParsedTerm = nil
	if ctx.Parent != nil {
		ctx.Parent.MarkFailed()
	}
}

func (ctx *mdUnionRuleParsingContext) GetIsParsed() bool {
	return ctx.IsParsed
}

func (ctx *mdUnionRuleParsingContext) Advance() bool {
	ctx.IsParsed = false
	ctx.ParsedTerm = nil
	ctx.TermToParse += 1
	more := ctx.TermToParse <= len(ctx.Rule.Terms)-1
	return more
}

func (ctx *mdUnionRuleParsingContext) AddChild(child MDGrammarRuleParsingContext) {
	ctx.ParsedTerm = child
}

type mdRepeatRuleParsingContext struct {
	mdGrammarRuleParsingContext
	Rule           grammar.MDGrammarRule
	ParsedTerms    []MDGrammarRuleParsingContext
	LastTermParsed int
}

func (ctx *mdRepeatRuleParsingContext) GetTokenIndex() int {
	return ctx.TokenIndex
}

func (ctx *mdRepeatRuleParsingContext) GetParent() MDGrammarRuleParsingContext {
	return ctx.mdGrammarRuleParsingContext.Parent
}

func (ctx *mdRepeatRuleParsingContext) GetRule() grammar.MDGrammarRule {
	return ctx.Rule
}

func (ctx *mdRepeatRuleParsingContext) MarkParsed() {
	ctx.LastTermParsed += 1
	switch ctx.Rule.GetType() {
	case grammar.RULE_ATMOSTONE, grammar.RULE_ZEROPLUS, grammar.RULE_ONEPLUS:
		// TODO: Should we append a new child here?
		// ctx.ParsedTerms = append(ctx.ParsedTerms, newParsingContext())
	case grammar.RULE_CUSTOMREPEAT:
		rule := ctx.Rule.(*grammar.MDCustomRepeatRule)
		if ctx.LastTermParsed >= rule.To {
			ctx.IsParsed = true
			ctx.Parent.MarkParsed()
		}
	default:
		panic(fmt.Sprintf("%v rule should not be in a repeat rule context", ctx.Rule.GetType()))
	}
}

func (ctx *mdRepeatRuleParsingContext) MarkFailed() {
	switch ctx.Rule.GetType() {
	case grammar.RULE_ATMOSTONE, grammar.RULE_ZEROPLUS:
		ctx.ParsedTerms = ctx.ParsedTerms[:ctx.LastTermParsed+1]
		ctx.IsParsed = true
	case grammar.RULE_ONEPLUS:
		if ctx.LastTermParsed < 0 {
			ctx.ParsedTerms = []MDGrammarRuleParsingContext{}
			ctx.IsParsed = false
			if ctx.Parent != nil {
				ctx.Parent.MarkFailed()
			}
		} else {
			ctx.ParsedTerms = ctx.ParsedTerms[:ctx.LastTermParsed+1]
			ctx.IsParsed = true
			if ctx.Parent != nil {
				ctx.Parent.MarkParsed()
			}
		}
	case grammar.RULE_CUSTOMREPEAT:
		rule := ctx.Rule.(*grammar.MDCustomRepeatRule)
		if ctx.LastTermParsed < rule.From-1 {
			ctx.ParsedTerms = []MDGrammarRuleParsingContext{}
			ctx.IsParsed = false
			if ctx.Parent != nil {
				ctx.Parent.MarkFailed()
			}
		} else {
			ctx.ParsedTerms = ctx.ParsedTerms[:ctx.LastTermParsed+1]
			ctx.IsParsed = true
			if ctx.Parent != nil {
				ctx.Parent.MarkParsed()
			}
		}
	default:
		panic(fmt.Sprintf("%v rule should not be in a repeat rule context", ctx.Rule.GetType()))
	}
}

func (ctx *mdRepeatRuleParsingContext) GetIsParsed() bool {
	return ctx.IsParsed
}

func (ctx *mdRepeatRuleParsingContext) Advance() bool {
	var min int
	switch ctx.Rule.GetType() {
	case grammar.RULE_ATMOSTONE, grammar.RULE_ZEROPLUS:
		min = 0
	case grammar.RULE_ONEPLUS:
		min = 1
	case grammar.RULE_CUSTOMREPEAT:
		customRepeatRule := ctx.Rule.(*grammar.MDCustomRepeatRule)
		min = customRepeatRule.From
	default:
		panic(fmt.Sprintf("invalid rule for repeat parsing context: %v", ctx.Rule.GetType()))
	}
	if ctx.LastTermParsed <= min {
		return false
	}
	// TODO: Are these correct?
	ctx.LastTermParsed -= 1
	ctx.ParsedTerms = ctx.ParsedTerms[:ctx.LastTermParsed+1]
	return true
}

func (ctx *mdRepeatRuleParsingContext) AddChild(child MDGrammarRuleParsingContext) {
	ctx.ParsedTerms = append(ctx.ParsedTerms, child)
	ctx.LastTermParsed += 1
}

type mdRefRuleParsingContext struct {
	mdGrammarRuleParsingContext
	Rule           *grammar.MDRefRule
	ReferencedRule grammar.MDGrammarRule
	ParsedRule     MDGrammarRuleParsingContext
}

func (ctx *mdRefRuleParsingContext) GetTokenIndex() int {
	return ctx.TokenIndex
}

func (ctx *mdRefRuleParsingContext) GetParent() MDGrammarRuleParsingContext {
	return ctx.mdGrammarRuleParsingContext.Parent
}

func (ctx *mdRefRuleParsingContext) GetRule() grammar.MDGrammarRule {
	return ctx.Rule
}

func (ctx *mdRefRuleParsingContext) GetIsParsed() bool {
	return ctx.IsParsed
}

func (ctx *mdRefRuleParsingContext) MarkParsed() {
	ctx.IsParsed = true
}

func (ctx *mdRefRuleParsingContext) MarkFailed() {
	ctx.ParsedRule = nil
	ctx.IsParsed = false
	if ctx.Parent != nil {
		ctx.Parent.MarkFailed()
	}
}

func (ctx *mdRefRuleParsingContext) Advance() bool {
	panic("should never call Advance() on a ref rule parsing context")
}

func (ctx *mdRefRuleParsingContext) AddChild(child MDGrammarRuleParsingContext) {
	// TODO: panic if non-nil?
	ctx.ParsedRule = child
}

type mdLeafRuleParsingContext struct {
	mdGrammarRuleParsingContext
	Rule grammar.MDGrammarRule
}

func (ctx *mdLeafRuleParsingContext) GetTokenIndex() int {
	return ctx.TokenIndex
}

func (ctx *mdLeafRuleParsingContext) GetParent() MDGrammarRuleParsingContext {
	return ctx.mdGrammarRuleParsingContext.Parent
}

func (ctx *mdLeafRuleParsingContext) GetRule() grammar.MDGrammarRule {
	return ctx.Rule
}

func (ctx *mdLeafRuleParsingContext) MarkParsed() {
	ctx.IsParsed = true
	if ctx.Parent != nil {
		ctx.Parent.MarkParsed()
	}
}

func (ctx *mdLeafRuleParsingContext) MarkFailed() {
	ctx.IsParsed = false
	if ctx.Parent != nil {
		ctx.Parent.MarkFailed()
	}
}

func (ctx *mdLeafRuleParsingContext) GetIsParsed() bool {
	return ctx.IsParsed
}

func (ctx *mdLeafRuleParsingContext) Advance() bool {
	panic("should never call Advance() on a leaf rule parsing context")
}

func (ctx *mdLeafRuleParsingContext) AddChild(child MDGrammarRuleParsingContext) {
	panic("cannot add child to leaf rule")
}

func defaultParsingContext(parent MDGrammarRuleParsingContext, tokenIndex int) mdGrammarRuleParsingContext {
	return mdGrammarRuleParsingContext{
		Parent:     parent,
		TokenIndex: tokenIndex,
		IsParsed:   false,
	}
}

func newParsingContext(rule grammar.MDGrammarRule, parent MDGrammarRuleParsingContext, tokenIndex int) MDGrammarRuleParsingContext {
	switch rule.GetType() {
	case grammar.RULE_PRODUCT:
		return &mdProductRuleParsingContext{
			mdGrammarRuleParsingContext: defaultParsingContext(parent, tokenIndex),
			Rule:                        rule.(*grammar.MDProductRule),
			ParsedTerms:                 []MDGrammarRuleParsingContext{},
			TermToParse:                 0,
			// LastTermParsed:              -1,
		}
	case grammar.RULE_UNION:
		return &mdUnionRuleParsingContext{
			mdGrammarRuleParsingContext: defaultParsingContext(parent, tokenIndex),
			Rule:                        rule.(*grammar.MDUnionRule),
			ParsedTerm:                  nil,
			TermToParse:                 0,
			// LastTermParsed:              -1,
		}
	case grammar.RULE_ONEPLUS,
		grammar.RULE_ZEROPLUS,
		grammar.RULE_ATMOSTONE,
		grammar.RULE_CUSTOMREPEAT:
		return &mdRepeatRuleParsingContext{
			mdGrammarRuleParsingContext: defaultParsingContext(parent, tokenIndex),
			Rule:                        rule,
			ParsedTerms:                 []MDGrammarRuleParsingContext{},
			LastTermParsed:              -1,
		}
	case grammar.RULE_REF:
		return &mdRefRuleParsingContext{
			mdGrammarRuleParsingContext: defaultParsingContext(parent, tokenIndex),
			Rule:                        rule.(*grammar.MDRefRule),
			ReferencedRule:              nil,
		}
	default:
		return &mdLeafRuleParsingContext{
			mdGrammarRuleParsingContext: defaultParsingContext(parent, tokenIndex),
			Rule:                        rule,
		}
	}
}

type MDGrammarRuleContextCursor interface {
	Current() MDGrammarRuleParsingContext
	Next(tokenIndex int) (bool, error)
	HasNext() bool
	ResetTo(node MDGrammarRuleParsingContext)
	GetRuleInstanceTree() MDGrammarRuleInstance
	PopRuleStack() MDGrammarRuleParsingContext
}

type mdGrammarRuleContextCursor struct {
	root    MDGrammarRuleParsingContext
	current MDGrammarRuleParsingContext
	rules   map[string]grammar.MDGrammarRuleDef
	stack   *Stack[MDGrammarRuleParsingContext]
}

func (c *mdGrammarRuleContextCursor) Current() MDGrammarRuleParsingContext {
	return c.current
}

func (c *mdGrammarRuleContextCursor) Next(tokenIndex int) (bool, error) {
	cur := c.current
	for cur != nil {
		switch cur.GetRule().GetType() {
		case grammar.RULE_TOKEN,
			grammar.RULE_ATMOSTONE,
			grammar.RULE_CUSTOMREPEAT,
			grammar.RULE_ONEPLUS,
			grammar.RULE_ZEROPLUS,
			grammar.RULE_LITERAL,
			grammar.RULE_FUNC_REF:
			p := cur.GetParent()
			if p != nil {
				cur = p
				c.current = cur
			} else {
				return false, nil
			}
		case grammar.RULE_REF:
			refRuleCtx := cur.(*mdRefRuleParsingContext)
			if refRuleCtx.IsParsed {
				if refRuleCtx.Parent != nil {
					cur = refRuleCtx.Parent
					c.current = cur
				} else {
					return false, nil
				}
			} else {
				newCtx := newParsingContext(refRuleCtx.ReferencedRule, refRuleCtx, tokenIndex)
				refRuleCtx.ParsedRule = newCtx
				c.current = newCtx
				return true, nil
			}
		case grammar.RULE_PRODUCT:
			prodRuleCtx := cur.(*mdProductRuleParsingContext)
			if prodRuleCtx.IsParsed {
				if prodRuleCtx.Parent != nil {
					cur = prodRuleCtx.Parent
					c.current = cur
				} else {
					return false, nil
				}
			} else {
				newCtx := newParsingContext(prodRuleCtx.Rule.Terms[prodRuleCtx.TermToParse], prodRuleCtx, tokenIndex)
				prodRuleCtx.ParsedTerms = append(prodRuleCtx.ParsedTerms, newCtx)
				c.current = newCtx
				return true, nil
			}
		case grammar.RULE_UNION:
			unionRuleCtx := cur.(*mdUnionRuleParsingContext)
			if unionRuleCtx.IsParsed {
				if unionRuleCtx.Parent == nil {
					return false, nil
				}
				cur = unionRuleCtx.Parent
				c.current = cur
			} else {
				if unionRuleCtx.TermToParse > len(unionRuleCtx.Rule.Terms)-1 {
					return false, nil
				}
				newCtx := newParsingContext(unionRuleCtx.Rule.Terms[unionRuleCtx.TermToParse], unionRuleCtx, tokenIndex)
				unionRuleCtx.ParsedTerm = newCtx
				c.stack.Push(unionRuleCtx) //
				c.current = newCtx
				return true, nil
			}
		default:
			panic(fmt.Sprintf("unsupported type: %v", cur.GetRule().GetType()))
		}
	}
	return false, nil
}

func (c *mdGrammarRuleContextCursor) HasNext() bool {
	cur := c.current
	for cur != nil {
		switch cur.GetRule().GetType() {
		case grammar.RULE_TOKEN,
			grammar.RULE_ATMOSTONE,
			grammar.RULE_CUSTOMREPEAT,
			grammar.RULE_ONEPLUS,
			grammar.RULE_ZEROPLUS,
			grammar.RULE_LITERAL,
			grammar.RULE_FUNC_REF:
			if cur.GetParent() == nil {
				return false
			}
			cur = cur.GetParent()
		case grammar.RULE_REF:
			refRuleCtx := cur.(*mdRefRuleParsingContext)
			if refRuleCtx.IsParsed {
				if refRuleCtx.Parent == nil {
					return false
				}
				cur = refRuleCtx.Parent
			} else {
				return true
			}
		case grammar.RULE_PRODUCT:
			prodRuleCtx := cur.(*mdProductRuleParsingContext)
			if prodRuleCtx.IsParsed {
				if prodRuleCtx.Parent == nil {
					return false
				}
				cur = prodRuleCtx.Parent
			} else {
				return true
			}
		case grammar.RULE_UNION:
			unionRuleCtx := cur.(*mdUnionRuleParsingContext)
			if unionRuleCtx.IsParsed {
				if unionRuleCtx.Parent == nil {
					return false
				}
				cur = unionRuleCtx.Parent
			} else {
				return unionRuleCtx.TermToParse <= len(unionRuleCtx.Rule.Terms)-1
			}
		default:
			panic(fmt.Sprintf("unsupported type: %v", cur.GetRule().GetType()))
		}
	}
	return false
}

// Reset the parse context tree to the given context. The context itself should
// be in the correct state (i.e. already have Advance() called), so this should
// just walk up the tree & reset ancestor state to be as if we were just
// starting to parse ctx at its given position.
func (cursor *mdGrammarRuleContextCursor) ResetTo(ctx MDGrammarRuleParsingContext) {
	cur := ctx.GetParent()
	for cur != nil {
		switch cur.GetRule().GetType() {
		case grammar.RULE_PRODUCT:
			prodRuleCtx := cur.(*mdProductRuleParsingContext)
			foundIdx := -1
			for i, t := range prodRuleCtx.ParsedTerms {
				if t == ctx {
					foundIdx = i
					break
				}
			}
			if foundIdx < 0 {
				panic("invalid parsing context")
			}
			prodRuleCtx.IsParsed = false
			prodRuleCtx.ParsedTerms = prodRuleCtx.ParsedTerms[:foundIdx+1]
			prodRuleCtx.TermToParse = foundIdx
		case grammar.RULE_UNION:
			// TODO: Nothing to do here? Union is a bit different in
			// that we break the parent-child relationship.
		case grammar.RULE_ZEROPLUS,
			grammar.RULE_ONEPLUS,
			grammar.RULE_ATMOSTONE,
			grammar.RULE_CUSTOMREPEAT:
			repeatRuleCtx := cur.(*mdRepeatRuleParsingContext)
			foundIdx := -1
			for i, t := range repeatRuleCtx.ParsedTerms {
				// NB: Have to compare t & ctx rather than t.Rule & ctx.Rule b/c
				// the rule will be the same across all parsed terms
				if t == ctx {
					foundIdx = i
					break
				}
			}
			if foundIdx < 0 {
				panic("invalid parsing context")
			}
			repeatRuleCtx.IsParsed = false // TODO: Is this correct?
			repeatRuleCtx.ParsedTerms = repeatRuleCtx.ParsedTerms[:foundIdx+1]
		case grammar.RULE_REF:
			refRuleCtx := cur.(*mdRefRuleParsingContext)
			refRuleCtx.IsParsed = false
		default:
			leafRuleCtx := cur.(*mdLeafRuleParsingContext)
			leafRuleCtx.IsParsed = false // Shouldn't matter but do it anyway
		}
		cur = cur.GetParent()
	}
	cursor.current = ctx
}

func (cursor *mdGrammarRuleContextCursor) GetRuleInstanceTree() MDGrammarRuleInstance {
	return convertContextToInstanceR(cursor.root)
}

func convertContextToInstanceR(ctx MDGrammarRuleParsingContext) MDGrammarRuleInstance {
	switch ctx.GetRule().GetType() {
	case grammar.RULE_ATMOSTONE:
		atMostOneCtx := ctx.(*mdRepeatRuleParsingContext)
		terms := make([]MDGrammarRuleInstance, len(atMostOneCtx.ParsedTerms))
		for i, t := range atMostOneCtx.ParsedTerms {
			if !t.GetIsParsed() {
				panic(fmt.Sprintf("invalid state - child of ? not parsed: %v", t))
			}
			terms[i] = convertContextToInstanceR(t)
		}
		atMostOneInst := &MDAtMostOneRuleInstance{
			Rule:       atMostOneCtx.Rule.(*grammar.MDAtMostOneRule),
			Terms:      terms,
			TokenIndex: atMostOneCtx.TokenIndex,
		}
		return atMostOneInst
	case grammar.RULE_ZEROPLUS:
		zeroPlusCtx := ctx.(*mdRepeatRuleParsingContext)
		terms := make([]MDGrammarRuleInstance, len(zeroPlusCtx.ParsedTerms))
		for i, t := range zeroPlusCtx.ParsedTerms {
			if !t.GetIsParsed() {
				panic(fmt.Sprintf("invalid state - child of * not parsed: %v", t))
			}
			terms[i] = convertContextToInstanceR(t)
		}
		atMostOneInst := &MDZeroPlusRuleInstance{
			Rule:       zeroPlusCtx.Rule.(*grammar.MDZeroPlusRule),
			Terms:      terms,
			TokenIndex: zeroPlusCtx.TokenIndex,
		}
		return atMostOneInst
	// case grammar.RULE_CUSTOMREPEAT:
	// case grammar.RULE_ONEPLUS:
	case grammar.RULE_PRODUCT:
		prodCtx := ctx.(*mdProductRuleParsingContext)
		if len(prodCtx.ParsedTerms) != len(prodCtx.Rule.Terms) {
			panic(fmt.Sprintf("term mismatch after parsing - parsed %d, expected %d",
				len(prodCtx.ParsedTerms), len(prodCtx.Rule.Terms)))
		}
		terms := make([]MDGrammarRuleInstance, len(prodCtx.ParsedTerms))
		for i, t := range prodCtx.ParsedTerms {
			if !t.GetIsParsed() {
				panic(fmt.Sprintf("invalid state - child of product rule not parsed: %v", t))
			}
			terms[i] = convertContextToInstanceR(t)
		}
		prodInst := &MDProductRuleInstance{
			Rule:       prodCtx.Rule,
			Terms:      terms,
			TokenIndex: prodCtx.TokenIndex,
		}
		return prodInst
	case grammar.RULE_UNION:
		unionCtx := ctx.(*mdUnionRuleParsingContext)
		term := convertContextToInstanceR(unionCtx.ParsedTerm)
		unionInst := &MDUnionRuleInstance{
			Rule:              unionCtx.Rule,
			MatchingTermIndex: unionCtx.TermToParse, // unionCtx.LastTermParsed,
			MatchingTerm:      term,
			TokenIndex:        unionCtx.TokenIndex,
		}
		return unionInst
	case grammar.RULE_REF:
		refCtx := ctx.(*mdRefRuleParsingContext)
		term := convertContextToInstanceR(refCtx.ParsedRule)
		refInst := &MDRuleRefInstance{
			Rule:       refCtx.Rule,
			Name:       refCtx.Rule.Name,
			Term:       term,
			TokenIndex: refCtx.TokenIndex,
		}
		return refInst
	case grammar.RULE_TOKEN:
		tokenCtx := ctx.(*mdLeafRuleParsingContext)
		tokenRule := tokenCtx.Rule.(*grammar.MDTokenRule)
		tokenInst := &MDTokenRuleInstance{
			Rule:       tokenRule,
			TokenType:  tokenRule.TokenType,
			TokenIndex: tokenCtx.TokenIndex,
		}
		return tokenInst
	// case grammar.RULE_LITERAL:
	default:
		panic(fmt.Sprintf("unsupported rule type: %v", ctx.GetRule().GetType()))
	}
}

func (c *mdGrammarRuleContextCursor) PopRuleStack() MDGrammarRuleParsingContext {
	x, err := c.stack.Pop()
	if err != nil {
		if err == ErrEmptyStack {
			return nil
		} else {
			panic(fmt.Sprintf("fatal error occurred while popping rule stack: %v", err))
		}
	}
	return *x
}

func NewContextCursor(root grammar.MDGrammarRule, rules map[string]grammar.MDGrammarRuleDef) MDGrammarRuleContextCursor {
	rootCtx := newParsingContext(root, nil, 0)
	return &mdGrammarRuleContextCursor{
		root:    rootCtx,
		current: rootCtx,
		rules:   rules,
		stack:   NewStack[MDGrammarRuleParsingContext](),
	}
}

// Parser context - context for how a parse tree is being built, including
// the stack of rule contexts

type parserContext struct {
	RootRule string
	Rules    map[string]grammar.MDGrammarRuleDef
	Errors   []error
	// Stack    *Stack[MDGrammarRuleParsingContext]
	// ParentIndex int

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
		RootRule: rootRule,
		Rules:    rules,
		Errors:   nil,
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

// func parseNodeMatchesRuleContext(node *parseTreeNode, ruleCtx MDGrammarRuleContext) bool {
// 	return node.tokenIndex == ruleCtx.GetTokenIndex() && node.rule == ruleCtx.GetRule()
// }

var (
	ErrEmptyRuleStack error = errors.New("end of rule stack")
)
