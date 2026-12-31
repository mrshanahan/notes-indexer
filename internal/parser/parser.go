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

type MDOnePlusRuleInstance struct {
	Rule       *grammar.MDOnePlusRule
	Terms      []MDGrammarRuleInstance
	TokenIndex int
}

func (i *MDOnePlusRuleInstance) GetType() grammar.MDGrammarRuleType { return grammar.RULE_ONEPLUS }

func (i *MDOnePlusRuleInstance) GetRule() grammar.MDGrammarRule { return i.Rule }

func (i *MDOnePlusRuleInstance) GetTokenIndex() int { return i.TokenIndex }

func (i *MDOnePlusRuleInstance) String() string {
	terms := util.Map(i.Terms, func(j MDGrammarRuleInstance) string { return fmt.Sprintf("%v", j) })
	return fmt.Sprintf("+:(%s)", strings.Join(terms, " "))
}

type MDCustomRepeatRuleInstance struct {
	Rule       *grammar.MDCustomRepeatRule
	Terms      []MDGrammarRuleInstance
	TokenIndex int
}

func (i *MDCustomRepeatRuleInstance) GetType() grammar.MDGrammarRuleType {
	return grammar.RULE_CUSTOMREPEAT
}

func (i *MDCustomRepeatRuleInstance) GetRule() grammar.MDGrammarRule { return i.Rule }

func (i *MDCustomRepeatRuleInstance) GetTokenIndex() int { return i.TokenIndex }

func (i *MDCustomRepeatRuleInstance) String() string {
	terms := util.Map(i.Terms, func(j MDGrammarRuleInstance) string { return fmt.Sprintf("%v", j) })
	return fmt.Sprintf("{%d,%d}:(%s)", i.Rule.From, i.Rule.To, strings.Join(terms, " "))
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
		unsuccessfulParse := !parsed ||
			(!allRulesConsumed && allTokensConsumed) ||
			(allRulesConsumed && !allTokensConsumed)

		if unsuccessfulParse {
			// unsuccessful parse - either failed (no match) or partial
			// (consumed all tokens before running out of rules or vice
			// versa). If we can reset the cursor state we want to immediately
			// try to advance via Next().
			prev := cursor.PopRuleStack()
			for prev != nil && !prev.RollBack() {
				prev = cursor.PopRuleStack()
			}
			if prev == nil {
				ctx.AddError(fmt.Errorf("no match"))
				return nil, ctx.GetError()
			}
			cursor.ResetTo(prev)
			cur := cursor.Current()
			nextTokenIndex = cur.GetStartTokenIndex() + cur.GetLength()
			allRulesConsumed = !cursor.HasNext()
		}

		if allRulesConsumed && allTokensConsumed {
			// successful, complete parse
			return cursor.GetRuleInstanceTree(), ctx.GetError()
		} else {
			// in-progress parse
			more, err := cursor.Next(nextTokenIndex)
			if err != nil {
				ctx.AddError(err)
				return nil, ctx.GetError()
			}
			if more == allRulesConsumed {
				panic("unexpected result - expected more cursor entries if cursor.HasNext() but instead none")
			}
		}
	}
}

// TODO: Store token length instead of current index. The GetTokenIndex()+1 above doesn't work
// on empty sequences. Specifically, a 1-token sequence will have Start/Current = x, but so will
// an empty sequence, so we need to say GetTokenIndex() + GetLength() (x+0 for empty, x+1 for single).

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
			return tokenIndex + rpc.GetLength(), true, nil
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

	if rule.GetType() == grammar.RULE_ONEPLUS {
		if rpc.ShouldStopParsing() {
			rpc.MarkParsed(endOfInput)
			return tokenIndex, true, nil
		}
		return tokenIndex, false, nil
	}

	if rule.GetType() == grammar.RULE_CUSTOMREPEAT {
		if rpc.ShouldStopParsing() {
			rpc.MarkParsed(endOfInput)
			return tokenIndex, true, nil
		}
		return tokenIndex, false, nil
	}

	return -1, false, nil
}
