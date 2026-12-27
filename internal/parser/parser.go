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
		nextTokenIndex, consumed, err := tryMatchRule(cursor.Current(), tokens, ctx)
		if err != nil {
			ctx.AddError(err)
			return nil, ctx.GetError()
		}

		parsed := nextTokenIndex >= 0
		allRulesConsumed := !cursor.HasNext()
		allTokensConsumed := parsed && consumed && len(tokens[nextTokenIndex:]) == 0

		if allRulesConsumed && allTokensConsumed {
			// successful, complete parse
			return cursor.GetRuleInstanceTree(), ctx.GetError()
		} else if parsed && !allRulesConsumed && !allTokensConsumed {
			// in-progress parse
			more, err := cursor.Next(nextTokenIndex)
			if err != nil {
				ctx.AddError(err)
				return nil, ctx.GetError()
			}
			if !more {
				panic("unexpected result - expected more cursor entires if cursor.HasNext() but instead none")
			}
		} else {
			// unsuccessful parse - either failed (no match) or partial
			// (consumed all tokens before running out of rules or vice
			// versa)
			prev := cursor.PopRuleStack()
			for prev != nil && !prev.Advance() {
				prev = cursor.PopRuleStack()
			}
			if prev == nil {
				ctx.AddError(fmt.Errorf("no match"))
				return nil, ctx.GetError()
			}
			cursor.ResetTo(prev)
		}
	}
}

func tryMatchRule(rpc MDGrammarRuleParsingContext, tokens []MDToken, ctx *parserContext) (nextTokenIndex int, consumed bool, err error) {
	// TODO: Now that this is really only matching on single tokens we can probably change the
	// interface up a little bit. A refactor for when all basic rules are implemented.

	rule := rpc.GetRule()
	tokenIndex := rpc.GetTokenIndex()
	endOfInput := tokenIndex == len(tokens)-1

	if rule.GetType() == grammar.RULE_TOKEN {
		tokenRule := rule.(*grammar.MDTokenRule)
		if len(tokens) > tokenIndex && tokens[tokenIndex].GetGrammarName() == tokenRule.TokenType {
			rpc.MarkParsed(endOfInput)
			return tokenIndex + 1, true, nil
		}

		// It is possible that us failing to parse this particular token
		// causes a higher-level success, e.g. matching the rule /a*b/ on tokens [b]
		// should cause an initial parse failure but a success for the a* rule. In that
		// case we must continue parsing the next rule at the same token index.
		consumed := rpc.MarkFailed(endOfInput)
		if consumed {
			return tokenIndex, true, nil
		}
		return -1, false, nil
	}

	if rule.GetType() == grammar.RULE_REF {
		ruleRefRpc := rpc.(*mdRefRuleParsingContext)
		if refDef, prs := ctx.Rules[ruleRefRpc.Rule.Name]; prs {
			ruleRefRpc.ReferencedRule = refDef.Rule
			return tokenIndex, false, nil
		} else {
			return -1, false, fmt.Errorf("rule referenced but not defined: %s", ruleRefRpc.Rule.Name)
		}
	}

	// "Parent" rules - we return immediately & will begin exploring
	// their children.
	if rule.GetType() == grammar.RULE_PRODUCT {
		return tokenIndex, false, nil
	}

	if rule.GetType() == grammar.RULE_UNION {
		return tokenIndex, false, nil
	}

	if rule.GetType() == grammar.RULE_ATMOSTONE {
		if rpc.ShouldStopParsing() {
			rpc.MarkParsed(endOfInput)
			return tokenIndex, true, nil
		}
		return tokenIndex, false, nil
	}

	if rule.GetType() == grammar.RULE_ZEROPLUS {
		if rpc.ShouldStopParsing() {
			rpc.MarkParsed(endOfInput)
			return tokenIndex, true, nil
		}
		return tokenIndex, false, nil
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

	return -1, false, nil
}
