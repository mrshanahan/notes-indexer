package parser

import (
	"errors"
	"fmt"
	"strings"

	"mrshanahan.com/notes-indexer/internal/grammar"
	"mrshanahan.com/notes-indexer/internal/util"
)

type MDGrammarRuleInstance interface {
	GetType() grammar.MDGrammarRuleType
	GetRule() grammar.MDGrammarRule
	GetTokenIndex() int
	// CanUnwind() bool
	// Unwind(index int) (int, error)
}

type MDTokenRuleInstance struct {
	Rule       *grammar.MDTokenRule
	TokenType  string
	TokenIndex int
}

func (i *MDTokenRuleInstance) GetType() grammar.MDGrammarRuleType { return grammar.RULE_TOKEN }

func (i *MDTokenRuleInstance) GetRule() grammar.MDGrammarRule { return i.Rule }

func (i *MDTokenRuleInstance) GetTokenIndex() int { return i.TokenIndex }

func (i *MDTokenRuleInstance) String() string { return i.TokenType }

type MDAtMostOneRuleInstance struct {
	Rule       *grammar.MDAtMostOneRule
	Terms      []MDGrammarRuleInstance
	TokenIndex int
}

func (i *MDAtMostOneRuleInstance) GetType() grammar.MDGrammarRuleType { return grammar.RULE_ATMOSTONE }

func (i *MDAtMostOneRuleInstance) GetRule() grammar.MDGrammarRule { return i.Rule }

func (i *MDAtMostOneRuleInstance) GetTokenIndex() int { return i.TokenIndex }

func (i *MDAtMostOneRuleInstance) String() string {
	terms := util.Map(i.Terms, func(j MDGrammarRuleInstance) string { return fmt.Sprintf("%v", j) })
	return fmt.Sprintf("?:(%s)", strings.Join(terms, " "))
}

type MDZeroPlusRuleInstance struct {
	Rule       *grammar.MDZeroPlusRule
	Terms      []MDGrammarRuleInstance
	TokenIndex int
}

func (i *MDZeroPlusRuleInstance) GetType() grammar.MDGrammarRuleType { return grammar.RULE_ZEROPLUS }

func (i *MDZeroPlusRuleInstance) GetRule() grammar.MDGrammarRule { return i.Rule }

func (i *MDZeroPlusRuleInstance) GetTokenIndex() int { return i.TokenIndex }

func (i *MDZeroPlusRuleInstance) String() string {
	terms := util.Map(i.Terms, func(j MDGrammarRuleInstance) string { return fmt.Sprintf("%v", j) })
	return fmt.Sprintf("*:(%s)", strings.Join(terms, " "))
}

type MDRuleRefInstance struct {
	Rule       *grammar.MDRefRule
	Name       string
	Term       MDGrammarRuleInstance
	TokenIndex int
}

func (i *MDRuleRefInstance) GetType() grammar.MDGrammarRuleType { return grammar.RULE_REF }

func (i *MDRuleRefInstance) GetRule() grammar.MDGrammarRule { return i.Rule }

func (i *MDRuleRefInstance) GetTokenIndex() int { return i.TokenIndex }

func (i *MDRuleRefInstance) String() string { return fmt.Sprintf("%s:(%v)", i.Name, i.Term) }

type MDProductRuleInstance struct {
	Rule       *grammar.MDProductRule
	Terms      []MDGrammarRuleInstance
	TokenIndex int
}

func (i *MDProductRuleInstance) GetType() grammar.MDGrammarRuleType { return grammar.RULE_PRODUCT }

func (i *MDProductRuleInstance) GetRule() grammar.MDGrammarRule { return i.Rule }

func (i *MDProductRuleInstance) GetTokenIndex() int { return i.TokenIndex }

func (i *MDProductRuleInstance) String() string {
	terms := util.Map(i.Terms, func(j MDGrammarRuleInstance) string { return fmt.Sprintf("%v", j) })
	return strings.Join(terms, " ")
}

type MDUnionRuleInstance struct {
	Rule              *grammar.MDUnionRule
	MatchingTermIndex int
	MatchingTerm      MDGrammarRuleInstance
	TokenIndex        int
}

func (i *MDUnionRuleInstance) GetType() grammar.MDGrammarRuleType { return grammar.RULE_UNION }

func (i *MDUnionRuleInstance) GetRule() grammar.MDGrammarRule { return i.Rule }

func (i *MDUnionRuleInstance) GetTokenIndex() int { return i.TokenIndex }

func (i *MDUnionRuleInstance) String() string {
	return fmt.Sprintf("UNION(%d):(%v)", i.MatchingTermIndex, i.MatchingTerm)
}

type MDToken interface {
	GetGrammarName() string
}

var (
	ErrRuleNotFound error = errors.New("could not resolve rule reference")
)

// func Parse(rules map[string]grammar.MDGrammarRuleDef, tokens []MDToken) (MDGrammarRuleInstance, error) {
// 	ctx, err := initParserContext(rules)
// 	if err != nil {
// 		return nil, err
// 	}

// 	continueParsing := true
// 	for continueParsing {
// 		if tryMatchRuleR(ctx.GetRootRuleDef().Rule, tokens, ctx) {
// 			if ctx.TokenIndex < len(tokens) {
// 				ctx.AddError(fmt.Errorf("parsed partial input; %d tokens remaining after parsing: %v", len(tokens)-ctx.TokenIndex, tokens[ctx.TokenIndex:]))
// 			}

// 			instTree, err := ctx.ParseTree.ToRuleInstanceTree()
// 			if err != nil {
// 				return nil, errors.Join(err, ctx.GetError())
// 			}
// 			return instTree, ctx.GetError()
// 		}

// 		var nextGrammarCtx MDGrammarRuleContext
// 		for nextGrammarCtx == nil && !ctx.Stack.IsEmpty() {
// 			gctx, err := ctx.Stack.Pop()
// 			if err != nil {
// 				return nil, err
// 			}
// 			nextGrammarCtx = (*gctx).Unwind()
// 		}

// 		if nextGrammarCtx == nil {
// 			continueParsing = false
// 		} else {
// 			continueParsing = true
// 			ctx.ResetTo(nextGrammarCtx)
// 		}
// 	}

// 	ctx.AddError(fmt.Errorf("no match"))
// 	return nil, ctx.GetError()
// }

func Parse(rules map[string]grammar.MDGrammarRuleDef, tokens []MDToken) (MDGrammarRuleInstance, error) {
	ctx, err := initParserContext(rules)
	if err != nil {
		return nil, err
	}

	initrc := newContextFromRule(ctx.GetRootRuleDef().Rule, 0)

	cursor := NewContextCursor(initrc.GetRule(), ctx.Rules)
	for {
		matchedIdx, err := tryMatchRule(cursor.Current(), tokens, ctx)
		if err != nil {
			ctx.AddError(err)
			return nil, ctx.GetError()
		}

		if matchedIdx >= 0 && !cursor.HasNext() {
			// Matched and we're done
			return ctx.ParseTree.ToRuleInstanceTree()
		} else if matchedIdx >= 0 {
			// Matched and we're not done yet
			if _, err := cursor.Next(matchedIdx); err != nil {
				ctx.AddError(err)
				return nil, ctx.GetError()
			}
		} else {
			// No match - attempt to advance rule context
			prev, err := ctx.Stack.Pop()
			if err != nil {
				if err != ErrEmptyStack {
					ctx.AddError(err)
				} else {
					ctx.AddError(fmt.Errorf("no match"))
				}
				return nil, ctx.GetError()
			}
			cursor.Reset(*prev)
			if err := ctx.ResetTo(cursor.Current()); err != nil {
				ctx.AddError(err)
				return nil, ctx.GetError()
			}
		}
	}
}

func tryMatchRule(rc MDGrammarRuleContext, tokens []MDToken, ctx *parserContext) (matchedIdx int, err error) {
	rule := rc.GetRule()
	tokenidx := rc.GetTokenIndex()

	if rule.GetType() == grammar.RULE_TOKEN {
		tokenRule := rule.(*grammar.MDTokenRule)
		if len(tokens) > rc.GetTokenIndex() && tokens[ctx.TokenIndex].GetGrammarName() == tokenRule.TokenType {
			ctx.ParseTree.AddChild(ctx.ParentIndex, ctx.TokenIndex, rule)
			ctx.TokenIndex += 1
			return tokenidx, nil
		}
		return -1, nil
	}

	if rule.GetType() == grammar.RULE_REF {
		// NB: the referenced rule should be resolved by Cursor.Next(). Janky but works for now.
		ruleRefIdx, err := ctx.ParseTree.AddChild(ctx.ParentIndex, ctx.TokenIndex, rule)
		if err != nil {
			return -1, err
		}
		ctx.ParentIndex = ruleRefIdx
		return ctx.TokenIndex, nil
	}

	if rule.GetType() == grammar.RULE_PRODUCT {
		prodNodeIdx, err := ctx.ParseTree.AddChild(ctx.ParentIndex, ctx.TokenIndex, rule)
		if err != nil {
			return -1, err
		}
		ctx.ParentIndex = prodNodeIdx
		return ctx.TokenIndex, nil
	}

	// Below: branching rules. Need to ensure that we preserve
	// branch context via the stack in each case. "Local" backtracking
	// doesn't require this but we do need it for "successful" partial
	// parses that require us to backtrack to the beginning.

	// if rule.GetType() == grammar.RULE_UNION {

	// }

	// TODO: Are we doing error handling correctly? Should we be checking
	// for fatal errors, e.g. on a sub-match here?

	// if rule.GetType() == grammar.RULE_ATMOSTONE {
	// 	atMostOneRule := rule.(*grammar.MDAtMostOneRule)
	// 	atMostOneNodeIdx, err := ctx.ParseTree.AddChild(ctx.ParentIndex, ctx.TokenIndex, rule)
	// 	if err != nil {
	// 		ctx.AddError(err)
	// 		return false
	// 	}

	// 	// TODO: modify behavior based on grammar context
	// 	// TODO: update main parse method to respect stack & set grammar context
	// 	origTokenIdx := ctx.TokenIndex
	// 	origParentIdx := ctx.ParentIndex
	// 	ctx.ParentIndex = atMostOneNodeIdx
	// 	matched := tryMatchRuleR(atMostOneRule.Term, tokens, ctx)

	// 	var stackItem *mdAtMostOneRuleContext
	// 	if matched {
	// 		stackItem = &mdAtMostOneRuleContext{
	// 			Rule:         atMostOneRule,
	// 			LastConsumed: 1,
	// 			TokenIndex:   origTokenIdx,
	// 		}
	// 	} else {
	// 		stackItem = &mdAtMostOneRuleContext{
	// 			Rule:         atMostOneRule,
	// 			LastConsumed: 0,
	// 			TokenIndex:   origTokenIdx,
	// 		}
	// 	}
	// 	ctx.Stack.Push(stackItem)
	// 	ctx.ParentIndex = origParentIdx
	// 	return true
	// }

	// if rule.GetType() == grammar.RULE_ZEROPLUS {

	// }

	return -1, nil
}

// func tryMatchRuleR(rule grammar.MDGrammarRule, tokens []MDToken, ctx *parserContext) bool {
// 	// NOTE: ctx.ParentIndex should be the same on exit as it was on entrance.
// 	if rule.GetType() == grammar.RULE_TOKEN {
// 		tokenRule := rule.(*grammar.MDTokenRule)
// 		if len(tokens) > ctx.TokenIndex && tokens[ctx.TokenIndex].GetGrammarName() == tokenRule.TokenType {
// 			ctx.ParseTree.AddChild(ctx.ParentIndex, ctx.TokenIndex, rule)
// 			ctx.TokenIndex += 1
// 			return true
// 		}
// 		return false
// 	}

// 	if rule.GetType() == grammar.RULE_REF {
// 		refRule := rule.(*grammar.MDRefRule)
// 		if r, prs := ctx.Rules[refRule.Name]; prs {
// 			idx, err := ctx.ParseTree.AddChild(ctx.ParentIndex, ctx.TokenIndex, rule)
// 			if err != nil {
// 				ctx.AddError(err)
// 				return false
// 			}
// 			origParentIndex := ctx.ParentIndex
// 			ctx.ParentIndex = idx
// 			success := tryMatchRuleR(r.Rule, tokens, ctx)
// 			if !success {
// 				ctx.ParseTree.RemoveChild(origParentIndex, idx)
// 			}
// 			ctx.ParentIndex = origParentIndex
// 			return success
// 		}
// 		ctx.AddError(fmt.Errorf("%w: %s", ErrRuleNotFound, refRule.Name))
// 		return false
// 	}

// 	if rule.GetType() == grammar.RULE_PRODUCT {
// 		prodRule := rule.(*grammar.MDProductRule)
// 		prodNodeIdx, err := ctx.ParseTree.AddChild(ctx.ParentIndex, ctx.TokenIndex, rule)
// 		if err != nil {
// 			ctx.AddError(err)
// 			return false
// 		}
// 		origParentIdx := ctx.ParentIndex
// 		ctx.ParentIndex = prodNodeIdx
// 		for _, r := range prodRule.Terms {
// 			if !tryMatchRuleR(r, tokens, ctx) {
// 				// TODO: Removing this node + its children on error causes issue on backtracking.
// 				// Is this correct?

// 				// if err := ctx.ParseTree.RemoveChild(origParentIdx, prodNodeIdx); err != nil {
// 				// 	ctx.AddError(err)
// 				// }
// 				// ctx.ParentIndex = origParentIdx
// 				return false
// 			}
// 		}
// 		ctx.ParentIndex = origParentIdx
// 		return true
// 	}

// 	// Below: branching rules. Need to ensure that we preserve
// 	// branch context via the stack in each case. "Local" backtracking
// 	// doesn't require this but we do need it for "successful" partial
// 	// parses that require us to backtrack to the beginning.

// 	// if rule.GetType() == grammar.RULE_UNION {

// 	// }

// 	// TODO: Are we doing error handling correctly? Should we be checking
// 	// for fatal errors, e.g. on a sub-match here?

// 	if rule.GetType() == grammar.RULE_ATMOSTONE {
// 		atMostOneRule := rule.(*grammar.MDAtMostOneRule)
// 		atMostOneNodeIdx, err := ctx.ParseTree.AddChild(ctx.ParentIndex, ctx.TokenIndex, rule)
// 		if err != nil {
// 			ctx.AddError(err)
// 			return false
// 		}

// 		// TODO: modify behavior based on grammar context
// 		// TODO: update main parse method to respect stack & set grammar context
// 		origTokenIdx := ctx.TokenIndex
// 		origParentIdx := ctx.ParentIndex
// 		ctx.ParentIndex = atMostOneNodeIdx
// 		matched := tryMatchRuleR(atMostOneRule.Term, tokens, ctx)

// 		var stackItem *mdAtMostOneRuleContext
// 		if matched {
// 			stackItem = &mdAtMostOneRuleContext{
// 				Rule:         atMostOneRule,
// 				LastConsumed: 1,
// 				TokenIndex:   origTokenIdx,
// 			}
// 		} else {
// 			stackItem = &mdAtMostOneRuleContext{
// 				Rule:         atMostOneRule,
// 				LastConsumed: 0,
// 				TokenIndex:   origTokenIdx,
// 			}
// 		}
// 		ctx.Stack.Push(stackItem)
// 		ctx.ParentIndex = origParentIdx
// 		return true
// 	}

// 	// if rule.GetType() == grammar.RULE_ZEROPLUS {

// 	// }

// 	return false
// }
