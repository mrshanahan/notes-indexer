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

	cursor := NewContextCursor(ctx.GetRootRuleDef().Rule, ctx.Rules)
	for {
		nextTokenIndex, err := tryMatchRule(cursor.Current(), tokens, ctx)
		if err != nil {
			ctx.AddError(err)
			return nil, ctx.GetError()
		}

		parsed := nextTokenIndex >= 0
		allRulesConsumed := !cursor.HasNext()
		allTokensConsumed := parsed && len(tokens[nextTokenIndex:]) == 0

		if allRulesConsumed && allTokensConsumed { // successful, complete parse
			return cursor.GetRuleInstanceTree(), ctx.GetError()
		} else if parsed && !allRulesConsumed && !allTokensConsumed { // in-progress parse
			more, err := cursor.Next(nextTokenIndex)
			if err != nil {
				ctx.AddError(err)
				return nil, ctx.GetError()
			}
			if !more {
				panic("unexpected result - expected more cursor entires if cursor.HasNext() but instead none")
			}
		} else { // unsuccessful parse - either failed or partial
			prev := cursor.PopRuleStack()
			for prev != nil && !prev.Advance() {
				prev = cursor.PopRuleStack()
			}
			if prev == nil {
				if parsed && !allTokensConsumed {
					remainingTokens := tokens[nextTokenIndex:]
					ctx.AddError(fmt.Errorf("parsed partial input; %d tokens remaining after parsing: %v", len(remainingTokens), remainingTokens))
				} else {
					ctx.AddError(fmt.Errorf("no match"))
				}

				return nil, ctx.GetError()
			}
			cursor.ResetTo(prev)
		}
	}
}

func tryMatchRule(rpc MDGrammarRuleParsingContext, tokens []MDToken, ctx *parserContext) (nextTokenIndex int, err error) {
	rule := rpc.GetRule()
	tokenIndex := rpc.GetTokenIndex()

	if rule.GetType() == grammar.RULE_TOKEN {
		tokenRule := rule.(*grammar.MDTokenRule)
		if len(tokens) > tokenIndex && tokens[tokenIndex].GetGrammarName() == tokenRule.TokenType {
			rpc.MarkParsed()
			return tokenIndex + 1, nil
		}
		rpc.MarkFailed()
		return -1, nil
	}

	if rule.GetType() == grammar.RULE_REF {
		ruleRefRpc := rpc.(*mdRefRuleParsingContext)
		if refDef, prs := ctx.Rules[ruleRefRpc.Rule.Name]; prs {
			ruleRefRpc.ReferencedRule = refDef.Rule
			return tokenIndex, nil
		} else {
			return -1, fmt.Errorf("rule referenced but not defined: %s", ruleRefRpc.Rule.Name)
		}
	}

	// Return immediately - we will go to the first child next,
	// and we don't need to do any backtracking management with product
	// rules.
	if rule.GetType() == grammar.RULE_PRODUCT {
		return tokenIndex, nil
	}

	// Below: branching rules. Need to ensure that we preserve
	// branch context via the stack in each case. "Local" backtracking
	// doesn't require this but we do need it for "successful" partial
	// parses that require us to backtrack to the beginning.

	if rule.GetType() == grammar.RULE_UNION {
		return tokenIndex, nil
	}

	// TODO: Are we doing error handling correctly? Should we be checking
	// for fatal errors, e.g. on a sub-match here?

	// if rule.GetType() == grammar.RULE_ATMOSTONE {
	// 	atMostOneNodeIdx, err := ctx.ParseTree.AddChild(ctx.ParentIndex, ctx.TokenIndex, rule)
	// 	if err != nil {
	// 		ctx.AddError(err)
	// 		return -1, err
	// 	}

	// 	ctx.Stack.Push(rpc)

	// 	ctx.ParentIndex = atMostOneNodeIdx
	// 	return ctx.TokenIndex, nil
	// }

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
