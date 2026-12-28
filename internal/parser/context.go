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
	MarkParsed(endOfInput bool)
	MarkFailed(endOfInput bool) bool
	GetIsParsed() bool
	RollBack() bool
	ShouldStopParsing() bool
}

type mdGrammarRuleParsingContext struct {
	Parent            MDGrammarRuleParsingContext
	StartTokenIndex   int
	CurrentTokenIndex int
	IsParsed          bool // maybe use this instead of Visited
}

type mdProductRuleParsingContext struct {
	mdGrammarRuleParsingContext
	Rule        *grammar.MDProductRule
	ParsedTerms []MDGrammarRuleParsingContext
	// LastTermParsed int
	TermToParse int // TODO: do we need this?
}

func (ctx *mdProductRuleParsingContext) GetTokenIndex() int {
	return ctx.CurrentTokenIndex
}

func (ctx *mdProductRuleParsingContext) GetParent() MDGrammarRuleParsingContext {
	return ctx.Parent
}

func (ctx *mdProductRuleParsingContext) GetRule() grammar.MDGrammarRule {
	return ctx.Rule
}

func (ctx *mdProductRuleParsingContext) MarkParsed(endOfInput bool) {
	ctx.TermToParse += 1
	if ctx.TermToParse > len(ctx.Rule.Terms)-1 {
		ctx.IsParsed = true
		if ctx.Parent != nil {
			ctx.Parent.MarkParsed(endOfInput)
		}
	}
}

func (ctx *mdProductRuleParsingContext) MarkFailed(endOfInput bool) bool {
	// TODO: Truncate parsed terms here?
	ctx.IsParsed = false
	if ctx.Parent != nil {
		return ctx.Parent.MarkFailed(endOfInput)
	}
	return false
}

func (ctx *mdProductRuleParsingContext) GetIsParsed() bool {
	return ctx.IsParsed
}

func (ctx *mdProductRuleParsingContext) RollBack() bool {
	panic("should never call RollBack() on a product rule parsing context")
}

func (ctx *mdProductRuleParsingContext) ShouldStopParsing() bool {
	panic("should never call ShouldParseempty() on a product rule parsing context")
}

type mdUnionRuleParsingContext struct {
	mdGrammarRuleParsingContext
	Rule       *grammar.MDUnionRule
	ParsedTerm MDGrammarRuleParsingContext
	// LastTermParsed int
	TermToParse int
}

func (ctx *mdUnionRuleParsingContext) GetTokenIndex() int {
	return ctx.CurrentTokenIndex
}

func (ctx *mdUnionRuleParsingContext) GetParent() MDGrammarRuleParsingContext {
	return ctx.Parent
}

func (ctx *mdUnionRuleParsingContext) GetRule() grammar.MDGrammarRule {
	return ctx.Rule
}

func (ctx *mdUnionRuleParsingContext) MarkParsed(endOfInput bool) {
	ctx.IsParsed = true
	if ctx.Parent != nil {
		ctx.Parent.MarkParsed(endOfInput)
	}
}

func (ctx *mdUnionRuleParsingContext) MarkFailed(endOfInput bool) bool {
	// We do not advance the context here - we do that via RollBack()
	ctx.IsParsed = false
	ctx.ParsedTerm = nil
	if ctx.Parent != nil {
		return ctx.Parent.MarkFailed(endOfInput)
	}
	return false
}

func (ctx *mdUnionRuleParsingContext) GetIsParsed() bool {
	return ctx.IsParsed
}

func (ctx *mdUnionRuleParsingContext) RollBack() bool {
	ctx.IsParsed = false
	ctx.ParsedTerm = nil
	ctx.TermToParse += 1
	more := ctx.TermToParse <= len(ctx.Rule.Terms)-1
	return more
}

func (ctx *mdUnionRuleParsingContext) ShouldStopParsing() bool {
	panic("should never call ShouldStopParsing() on a union rule parsing context")
}

type mdRepeatRuleParsingContext struct {
	mdGrammarRuleParsingContext
	Rule        grammar.MDGrammarRule
	ParsedTerms []MDGrammarRuleParsingContext
	TermToParse int
	Ceiling     int
}

func getRepeatRange(ctx *mdRepeatRuleParsingContext) (int, int) {
	var min, max int
	switch ctx.Rule.GetType() {
	case grammar.RULE_ATMOSTONE:
		min = 0
		max = 1
	case grammar.RULE_ZEROPLUS:
		min = 0
		max = -1
	case grammar.RULE_ONEPLUS:
		min = 1
		max = -1
	case grammar.RULE_CUSTOMREPEAT:
		customRepeatRule := ctx.Rule.(*grammar.MDCustomRepeatRule)
		min = customRepeatRule.From
		max = customRepeatRule.To
	default:
		panic(fmt.Sprintf("%v rule should not be in a repeat rule context", ctx.Rule.GetType()))
	}

	if ctx.Ceiling >= 0 {
		max = ctx.Ceiling
	}
	return min, max
}

func (ctx *mdRepeatRuleParsingContext) GetTokenIndex() int {
	return ctx.CurrentTokenIndex
}

func (ctx *mdRepeatRuleParsingContext) GetParent() MDGrammarRuleParsingContext {
	return ctx.mdGrammarRuleParsingContext.Parent
}

func (ctx *mdRepeatRuleParsingContext) GetRule() grammar.MDGrammarRule {
	return ctx.Rule
}

func (ctx *mdRepeatRuleParsingContext) MarkParsed(endOfInput bool) {
	ctx.TermToParse += 1
	min, max := getRepeatRange(ctx)
	if (max >= 0 && ctx.TermToParse > max-1) || (endOfInput && ctx.TermToParse > min-1) {
		ctx.IsParsed = true
		if ctx.Parent != nil {
			ctx.Parent.MarkParsed(endOfInput)
		}
	}
}

func (ctx *mdRepeatRuleParsingContext) MarkFailed(endOfInput bool) bool {
	// Different from other cases - if we fail to parse a child term
	// but we are at or above the minimum number of terms to parse for
	// the parent repeat rule, then it has been successfully parsed.

	min, _ := getRepeatRange(ctx)
	if ctx.TermToParse > min-1 {
		// Need to truncate failed parse
		ctx.ParsedTerms = ctx.ParsedTerms[:ctx.TermToParse]
		ctx.IsParsed = true
		if ctx.Parent != nil {
			ctx.Parent.MarkParsed(endOfInput)
		}
		return true
	} else {
		ctx.IsParsed = false
		if ctx.Parent != nil {
			return ctx.Parent.MarkFailed(endOfInput)
		}
		return false
	}
}

func (ctx *mdRepeatRuleParsingContext) GetIsParsed() bool {
	return ctx.IsParsed
}

func (ctx *mdRepeatRuleParsingContext) RollBack() bool {
	min, _ := getRepeatRange(ctx)
	if ctx.TermToParse <= min {
		return false
	}
	ctx.IsParsed = false
	ctx.TermToParse -= 1
	ctx.Ceiling = ctx.TermToParse
	ctx.ParsedTerms = ctx.ParsedTerms[:ctx.TermToParse]
	return true
}

func (ctx *mdRepeatRuleParsingContext) ShouldStopParsing() bool {
	return ctx.Ceiling >= 0 && ctx.Ceiling <= ctx.TermToParse
}

type mdRefRuleParsingContext struct {
	mdGrammarRuleParsingContext
	Rule           *grammar.MDRefRule
	ReferencedRule grammar.MDGrammarRule
	ParsedRule     MDGrammarRuleParsingContext
}

func (ctx *mdRefRuleParsingContext) GetTokenIndex() int {
	return ctx.CurrentTokenIndex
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

func (ctx *mdRefRuleParsingContext) MarkParsed(endOfInput bool) {
	ctx.IsParsed = true
}

func (ctx *mdRefRuleParsingContext) MarkFailed(endOfInput bool) bool {
	ctx.ParsedRule = nil
	ctx.IsParsed = false
	if ctx.Parent != nil {
		return ctx.Parent.MarkFailed(endOfInput)
	}
	return false
}

func (ctx *mdRefRuleParsingContext) RollBack() bool {
	panic("should never call RollBack() on a ref rule parsing context")
}

func (ctx *mdRefRuleParsingContext) ShouldStopParsing() bool {
	panic("should never call ShouldStopParsing() on a ref rule parsing context")
}

type mdLeafRuleParsingContext struct {
	mdGrammarRuleParsingContext
	Rule grammar.MDGrammarRule
}

func (ctx *mdLeafRuleParsingContext) GetTokenIndex() int {
	return ctx.CurrentTokenIndex
}

func (ctx *mdLeafRuleParsingContext) GetParent() MDGrammarRuleParsingContext {
	return ctx.mdGrammarRuleParsingContext.Parent
}

func (ctx *mdLeafRuleParsingContext) GetRule() grammar.MDGrammarRule {
	return ctx.Rule
}

func (ctx *mdLeafRuleParsingContext) MarkParsed(endOfInput bool) {
	ctx.IsParsed = true
	if ctx.Parent != nil {
		ctx.Parent.MarkParsed(endOfInput)
	}
}

func (ctx *mdLeafRuleParsingContext) MarkFailed(endOfInput bool) bool {
	ctx.IsParsed = false
	if ctx.Parent != nil {
		return ctx.Parent.MarkFailed(endOfInput)
	}
	return false
}

func (ctx *mdLeafRuleParsingContext) GetIsParsed() bool {
	return ctx.IsParsed
}

func (ctx *mdLeafRuleParsingContext) RollBack() bool {
	panic("should never call RollBack() on a leaf rule parsing context")
}

func (ctx *mdLeafRuleParsingContext) ShouldStopParsing() bool {
	panic("should never call ShouldStopParsing() on a leaf rule parsing context")
}

func defaultParsingContext(parent MDGrammarRuleParsingContext, tokenIndex int) mdGrammarRuleParsingContext {
	return mdGrammarRuleParsingContext{
		Parent:            parent,
		StartTokenIndex:   tokenIndex,
		CurrentTokenIndex: tokenIndex,
		IsParsed:          false,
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
		}
	case grammar.RULE_UNION:
		return &mdUnionRuleParsingContext{
			mdGrammarRuleParsingContext: defaultParsingContext(parent, tokenIndex),
			Rule:                        rule.(*grammar.MDUnionRule),
			ParsedTerm:                  nil,
			TermToParse:                 0,
		}
	case grammar.RULE_ONEPLUS,
		grammar.RULE_ZEROPLUS,
		grammar.RULE_ATMOSTONE,
		grammar.RULE_CUSTOMREPEAT:
		return &mdRepeatRuleParsingContext{
			mdGrammarRuleParsingContext: defaultParsingContext(parent, tokenIndex),
			Rule:                        rule,
			ParsedTerms:                 []MDGrammarRuleParsingContext{},
			TermToParse:                 0,
			Ceiling:                     -1,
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
				refRuleCtx.CurrentTokenIndex = tokenIndex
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
				prodRuleCtx.CurrentTokenIndex = tokenIndex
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
				unionRuleCtx.CurrentTokenIndex = tokenIndex
				c.stack.Push(unionRuleCtx) //
				c.current = newCtx
				return true, nil
			}
		case grammar.RULE_ATMOSTONE,
			grammar.RULE_ZEROPLUS,
			grammar.RULE_ONEPLUS,
			grammar.RULE_CUSTOMREPEAT:
			repeatRuleCtx := cur.(*mdRepeatRuleParsingContext)
			if repeatRuleCtx.IsParsed {
				if repeatRuleCtx.Parent == nil {
					return false, nil
				}
				cur = repeatRuleCtx.Parent
				c.current = cur
			} else {
				_, max := getRepeatRange(repeatRuleCtx)
				if max >= 0 && repeatRuleCtx.TermToParse > max {
					return false, nil
				}
				// TODO: Move this out or make it a bit clearer
				var childRule grammar.MDGrammarRule
				switch repeatRuleCtx.Rule.GetType() {
				case grammar.RULE_ATMOSTONE:
					childRule = repeatRuleCtx.Rule.(*grammar.MDAtMostOneRule).Term
				case grammar.RULE_ZEROPLUS:
					childRule = repeatRuleCtx.Rule.(*grammar.MDZeroPlusRule).Term
				case grammar.RULE_ONEPLUS:
					childRule = repeatRuleCtx.Rule.(*grammar.MDOnePlusRule).Term
				case grammar.RULE_CUSTOMREPEAT:
					childRule = repeatRuleCtx.Rule.(*grammar.MDCustomRepeatRule).Term
				default:
					panic(fmt.Sprintf("unexpected rule type in repeat rule context: %v", repeatRuleCtx.Rule.GetType()))
				}
				newCtx := newParsingContext(childRule, repeatRuleCtx, tokenIndex)
				repeatRuleCtx.ParsedTerms = append(repeatRuleCtx.ParsedTerms, newCtx)
				repeatRuleCtx.CurrentTokenIndex = tokenIndex
				c.stack.Push(repeatRuleCtx)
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
				// TODO: Is this correct? Should we just return true? Or condition it on the
				// parent further?
				return unionRuleCtx.TermToParse <= len(unionRuleCtx.Rule.Terms)-1
			}
		case grammar.RULE_ATMOSTONE,
			grammar.RULE_ZEROPLUS,
			grammar.RULE_ONEPLUS,
			grammar.RULE_CUSTOMREPEAT:
			repeatRuleCtx := cur.(*mdRepeatRuleParsingContext)
			if repeatRuleCtx.IsParsed {
				if repeatRuleCtx.Parent == nil {
					return false
				}
				cur = repeatRuleCtx.Parent
			} else {
				_, max := getRepeatRange(repeatRuleCtx)
				if max >= 0 && repeatRuleCtx.TermToParse > max-1 {
					return false
				}
				return true
			}
		default:
			panic(fmt.Sprintf("unsupported type: %v", cur.GetRule().GetType()))
		}
	}
	return false
}

// Reset the parse context tree to the given context. The context itself should
// be in the correct state (i.e. already have RollBack() called), so this should
// just walk up the tree & reset ancestor state to be as if we were just
// starting to parse ctx at its given position.
func (cursor *mdGrammarRuleContextCursor) ResetTo(ctx MDGrammarRuleParsingContext) {
	cur := ctx.GetParent()
	tokenIndex := ctx.GetTokenIndex()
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
			prodRuleCtx.CurrentTokenIndex = tokenIndex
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
				if t == ctx {
					foundIdx = i
					break
				}
			}
			if foundIdx < 0 {
				panic("invalid parsing context")
			}
			repeatRuleCtx.IsParsed = false
			repeatRuleCtx.ParsedTerms = repeatRuleCtx.ParsedTerms[:foundIdx+1]
			repeatRuleCtx.TermToParse = foundIdx
			repeatRuleCtx.CurrentTokenIndex = tokenIndex
		case grammar.RULE_REF:
			refRuleCtx := cur.(*mdRefRuleParsingContext)
			refRuleCtx.IsParsed = false
			refRuleCtx.CurrentTokenIndex = tokenIndex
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
			TokenIndex: atMostOneCtx.StartTokenIndex,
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
		zeroPlusInst := &MDZeroPlusRuleInstance{
			Rule:       zeroPlusCtx.Rule.(*grammar.MDZeroPlusRule),
			Terms:      terms,
			TokenIndex: zeroPlusCtx.StartTokenIndex,
		}
		return zeroPlusInst
	case grammar.RULE_ONEPLUS:
		onePlusCtx := ctx.(*mdRepeatRuleParsingContext)
		terms := make([]MDGrammarRuleInstance, len(onePlusCtx.ParsedTerms))
		for i, t := range onePlusCtx.ParsedTerms {
			if !t.GetIsParsed() {
				panic(fmt.Sprintf("invalid state - child of + not parsed: %v", t))
			}
			terms[i] = convertContextToInstanceR(t)
		}
		atMostOneInst := &MDOnePlusRuleInstance{
			Rule:       onePlusCtx.Rule.(*grammar.MDOnePlusRule),
			Terms:      terms,
			TokenIndex: onePlusCtx.StartTokenIndex,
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
			TokenIndex: prodCtx.StartTokenIndex,
		}
		return prodInst
	case grammar.RULE_UNION:
		unionCtx := ctx.(*mdUnionRuleParsingContext)
		term := convertContextToInstanceR(unionCtx.ParsedTerm)
		unionInst := &MDUnionRuleInstance{
			Rule:              unionCtx.Rule,
			MatchingTermIndex: unionCtx.TermToParse, // unionCtx.LastTermParsed,
			MatchingTerm:      term,
			TokenIndex:        unionCtx.StartTokenIndex,
		}
		return unionInst
	case grammar.RULE_REF:
		refCtx := ctx.(*mdRefRuleParsingContext)
		term := convertContextToInstanceR(refCtx.ParsedRule)
		refInst := &MDRuleRefInstance{
			Rule:       refCtx.Rule,
			Name:       refCtx.Rule.Name,
			Term:       term,
			TokenIndex: refCtx.StartTokenIndex,
		}
		return refInst
	case grammar.RULE_TOKEN:
		tokenCtx := ctx.(*mdLeafRuleParsingContext)
		tokenRule := tokenCtx.Rule.(*grammar.MDTokenRule)
		tokenInst := &MDTokenRuleInstance{
			Rule:       tokenRule,
			TokenType:  tokenRule.TokenType,
			TokenIndex: tokenCtx.StartTokenIndex,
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
