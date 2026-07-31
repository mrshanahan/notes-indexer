package parser

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"mrshanahan.com/notes-indexer/internal/grammar"
	"mrshanahan.com/notes-indexer/internal/util"
)

type MDGrammarRuleInstance interface {
	GetType() grammar.MDGrammarRuleType
}

type MDTokenRuleInstance struct {
	TokenType string
}

func (i *MDTokenRuleInstance) GetType() grammar.MDGrammarRuleType { return grammar.RULE_TOKEN }

func (i *MDTokenRuleInstance) String() string { return i.TokenType }

type MDAtMostOneRuleInstance struct {
	Terms []MDGrammarRuleInstance
}

func (i *MDAtMostOneRuleInstance) GetType() grammar.MDGrammarRuleType { return grammar.RULE_ATMOSTONE }

func (i *MDAtMostOneRuleInstance) String() string {
	terms := util.Map(i.Terms, func(j MDGrammarRuleInstance) string { return fmt.Sprintf("%v", j) })
	return fmt.Sprintf("?:(%s)", strings.Join(terms, " "))
}

type MDZeroPlusRuleInstance struct {
	Terms []MDGrammarRuleInstance
}

func (i *MDZeroPlusRuleInstance) GetType() grammar.MDGrammarRuleType { return grammar.RULE_ZEROPLUS }

func (i *MDZeroPlusRuleInstance) String() string {
	terms := util.Map(i.Terms, func(j MDGrammarRuleInstance) string { return fmt.Sprintf("%v", j) })
	return fmt.Sprintf("*:(%s)", strings.Join(terms, " "))
}

type MDRuleRefInstance struct {
	Name string
	Term MDGrammarRuleInstance
}

func (i *MDRuleRefInstance) GetType() grammar.MDGrammarRuleType { return grammar.RULE_REF }

func (i *MDRuleRefInstance) String() string { return fmt.Sprintf("%s:(%v)", i.Name, i.Term) }

type MDProductRuleInstance struct {
	Terms []MDGrammarRuleInstance
}

func (i *MDProductRuleInstance) GetType() grammar.MDGrammarRuleType { return grammar.RULE_PRODUCT }

func (i *MDProductRuleInstance) String() string {
	terms := util.Map(i.Terms, func(j MDGrammarRuleInstance) string { return fmt.Sprintf("%v", j) })
	return strings.Join(terms, " ")
}

type MDUnionRuleInstance struct {
	MatchingTermIndex int
	MatchingTerm      MDGrammarRuleInstance
}

func (i *MDUnionRuleInstance) GetType() grammar.MDGrammarRuleType { return grammar.RULE_UNION }

func (i *MDUnionRuleInstance) String() string {
	return fmt.Sprintf("UNION(%d):(%v)", i.MatchingTermIndex, i.MatchingTerm)
}

type MDToken interface {
	GetGrammarName() string
}

type parserContext struct {
	Index  int
	Rules  map[string]grammar.MDGrammarRuleDef
	Errors []error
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
	c.Index = d.Index
}

func newParserContext(rules map[string]grammar.MDGrammarRuleDef) *parserContext {
	return &parserContext{
		Index:  0,
		Rules:  rules,
		Errors: nil,
	}
}

func Parse(rules map[string]grammar.MDGrammarRuleDef, tokens []MDToken) (MDGrammarRuleInstance, error) {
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
	ctx := newParserContext(rules)
	if parsed := tryMatchRule(rules[root].Rule, tokens, ctx); parsed != nil {
		if ctx.Index < len(tokens) {
			ctx.AddError(fmt.Errorf("parsed partial input; %d tokens remaining after parsing: %v", len(tokens)-ctx.Index, tokens[ctx.Index:]))
		}
		return parsed, ctx.GetError()
	}

	ctx.AddError(fmt.Errorf("no match"))
	return nil, ctx.GetError()
}

func tryMatchRule(rule grammar.MDGrammarRule, tokens []MDToken, ctx *parserContext) MDGrammarRuleInstance {
	oldContext := *ctx

	// TODO: Properly backtrack context, esp. index

	if rule.GetType() == grammar.RULE_TOKEN {
		tokenRule := rule.(*grammar.MDTokenRule)
		if len(tokens) > ctx.Index && tokens[ctx.Index].GetGrammarName() == tokenRule.TokenType {
			ctx.Index += 1
			return &MDTokenRuleInstance{
				TokenType: tokenRule.TokenType,
			}
		}
		ctx.RestoreFrom(oldContext)
		return nil
	}

	if rule.GetType() == grammar.RULE_REF {
		refRule := rule.(*grammar.MDRefRule)
		if r, prs := ctx.Rules[refRule.Name]; prs {
			matched := tryMatchRule(r.Rule, tokens, ctx)
			if matched != nil {
				return &MDRuleRefInstance{
					Name: refRule.Name,
					Term: matched,
				}
			}
		} else {
			ctx.AddError(fmt.Errorf("rule referenced but not defined: %s", refRule.Name))
		}
		ctx.RestoreFrom(oldContext)
		return nil
	}

	if rule.GetType() == grammar.RULE_PRODUCT {
		prodRule := rule.(*grammar.MDProductRule)
		terms := []MDGrammarRuleInstance{}
		for _, r := range prodRule.Terms {
			matched := tryMatchRule(r, tokens, ctx)
			if matched != nil {
				terms = append(terms, matched)
			} else {
				ctx.RestoreFrom(oldContext)
				return nil
			}
		}
		return &MDProductRuleInstance{Terms: terms}
	}

	if rule.GetType() == grammar.RULE_UNION {
		unionRule := rule.(*grammar.MDUnionRule)
		for i, r := range unionRule.Terms {
			matched := tryMatchRule(r, tokens, ctx)
			if matched != nil {
				return &MDUnionRuleInstance{
					MatchingTermIndex: i,
					MatchingTerm:      matched,
				}
			}
		}
		ctx.RestoreFrom(oldContext)
		return nil
	}

	if rule.GetType() == grammar.RULE_ATMOSTONE {
		atMostOneRule := rule.(*grammar.MDAtMostOneRule)
		terms := []MDGrammarRuleInstance{}
		if res := tryMatchRule(atMostOneRule.Term, tokens, ctx); res != nil {
			terms = append(terms, res)
		}
		return &MDAtMostOneRuleInstance{Terms: terms}
	}

	if rule.GetType() == grammar.RULE_ZEROPLUS {
		zeroPlusRule := rule.(*grammar.MDZeroPlusRule)
		terms := []MDGrammarRuleInstance{}
		res := tryMatchRule(zeroPlusRule.Term, tokens, ctx)
		for res != nil {
			terms = append(terms, res)
			res = tryMatchRule(zeroPlusRule.Term, tokens, ctx)
		}
		return &MDZeroPlusRuleInstance{Terms: terms}
	}

	ctx.RestoreFrom(oldContext)
	return nil
}
