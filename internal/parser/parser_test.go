package parser

import (
	"errors"
	"fmt"
	"reflect"
	"testing"

	"mrshanahan.com/notes-indexer/internal/grammar"
)

type mdTestToken struct {
	name string
}

func (t mdTestToken) GetGrammarName() string { return t.name }

func TestParse(t *testing.T) {
	tests := []struct {
		name           string
		rules          map[string]grammar.MDGrammarRuleDef
		tokens         []MDToken
		expectedOutput MDGrammarRuleInstance
		expectedError  error
	}{
		{
			"token",
			map[string]grammar.MDGrammarRuleDef{
				"FOO": {
					Params: []string{},
					Rule: &grammar.MDTokenRule{
						TokenType: "bloop_token",
					},
					IsRoot: true,
				},
			},
			[]MDToken{
				mdTestToken{"bloop_token"},
			},
			&MDTokenRuleInstance{
				TokenType: "bloop_token",
			},
			nil,
		},
		{
			"at-most-one-one",
			map[string]grammar.MDGrammarRuleDef{
				"FOO": {
					Params: []string{},
					Rule: &grammar.MDAtMostOneRule{
						Term: &grammar.MDTokenRule{
							TokenType: "bloop_token",
						},
					},
					IsRoot: true,
				},
			},
			[]MDToken{
				mdTestToken{"bloop_token"},
			},
			&MDAtMostOneRuleInstance{
				Terms: []MDGrammarRuleInstance{
					&MDTokenRuleInstance{
						TokenType: "bloop_token",
					},
				},
			},
			nil,
		},
		{
			"at-most-one-zero",
			map[string]grammar.MDGrammarRuleDef{
				"FOO": {
					Params: []string{},
					Rule: &grammar.MDAtMostOneRule{
						Term: &grammar.MDTokenRule{
							TokenType: "bloop_token",
						},
					},
					IsRoot: true,
				},
			},
			[]MDToken{},
			&MDAtMostOneRuleInstance{
				Terms: []MDGrammarRuleInstance{},
			},
			nil,
		},
		{
			"zero-plus-zero",
			map[string]grammar.MDGrammarRuleDef{
				"FOO": {
					Params: []string{},
					Rule: &grammar.MDZeroPlusRule{
						Term: &grammar.MDTokenRule{
							TokenType: "bloop_token",
						},
					},
					IsRoot: true,
				},
			},
			[]MDToken{},
			&MDZeroPlusRuleInstance{
				Terms: []MDGrammarRuleInstance{},
			},
			nil,
		},
		{
			"zero-plus-one",
			map[string]grammar.MDGrammarRuleDef{
				"FOO": {
					Params: []string{},
					Rule: &grammar.MDZeroPlusRule{
						Term: &grammar.MDTokenRule{
							TokenType: "bloop_token",
						},
					},
					IsRoot: true,
				},
			},
			[]MDToken{
				mdTestToken{"bloop_token"},
			},
			&MDZeroPlusRuleInstance{
				Terms: []MDGrammarRuleInstance{
					&MDTokenRuleInstance{
						TokenType: "bloop_token",
					},
				},
			},
			nil,
		},
		{
			"zero-plus-many",
			map[string]grammar.MDGrammarRuleDef{
				"FOO": {
					Params: []string{},
					Rule: &grammar.MDZeroPlusRule{
						Term: &grammar.MDTokenRule{
							TokenType: "bloop_token",
						},
					},
					IsRoot: true,
				},
			},
			[]MDToken{
				mdTestToken{"bloop_token"},
				mdTestToken{"bloop_token"},
				mdTestToken{"bloop_token"},
				mdTestToken{"bloop_token"},
				mdTestToken{"bloop_token"},
			},
			&MDZeroPlusRuleInstance{
				Terms: []MDGrammarRuleInstance{
					&MDTokenRuleInstance{
						TokenType: "bloop_token",
					},
					&MDTokenRuleInstance{
						TokenType: "bloop_token",
					},
					&MDTokenRuleInstance{
						TokenType: "bloop_token",
					},
					&MDTokenRuleInstance{
						TokenType: "bloop_token",
					},
					&MDTokenRuleInstance{
						TokenType: "bloop_token",
					},
				},
			},
			nil,
		},
		{
			"rule-ref",
			map[string]grammar.MDGrammarRuleDef{
				"FOO": {
					Params: []string{},
					Rule: &grammar.MDRefRule{
						Name: "BAR",
					},
					IsRoot: true,
				},
				"BAR": {
					Params: []string{},
					Rule: &grammar.MDTokenRule{
						TokenType: "bloop_token",
					},
					IsRoot: false,
				},
			},
			[]MDToken{
				mdTestToken{"bloop_token"},
			},
			&MDRuleRefInstance{
				Name: "BAR",
				Term: &MDTokenRuleInstance{
					TokenType: "bloop_token",
				},
			},
			nil,
		},
		{
			"rule-ref-no-exists",
			map[string]grammar.MDGrammarRuleDef{
				"FOO": {
					Params: []string{},
					Rule: &grammar.MDRefRule{
						Name: "BAR",
					},
					IsRoot: true,
				},
			},
			[]MDToken{
				mdTestToken{"bloop_token"},
			},
			nil,
			errors.Join(
				errors.New("rule referenced but not defined: BAR"),
				errors.New("no match"),
			),
		},
		{
			"product-rule-matching",
			map[string]grammar.MDGrammarRuleDef{
				"FOO": {
					Params: []string{},
					Rule: &grammar.MDProductRule{
						Terms: []grammar.MDGrammarRule{
							&grammar.MDTokenRule{TokenType: "bloop_token"},
							&grammar.MDTokenRule{TokenType: "bar_token"},
							&grammar.MDTokenRule{TokenType: "blam_token"},
						},
					},
					IsRoot: true,
				},
			},
			[]MDToken{
				mdTestToken{"bloop_token"},
				mdTestToken{"bar_token"},
				mdTestToken{"blam_token"},
			},
			&MDProductRuleInstance{
				Terms: []MDGrammarRuleInstance{
					&MDTokenRuleInstance{"bloop_token"},
					&MDTokenRuleInstance{"bar_token"},
					&MDTokenRuleInstance{"blam_token"},
				},
			},
			nil,
		},
		{
			"product-rule-no-matching",
			map[string]grammar.MDGrammarRuleDef{
				"FOO": {
					Params: []string{},
					Rule: &grammar.MDProductRule{
						Terms: []grammar.MDGrammarRule{
							&grammar.MDTokenRule{TokenType: "bloop_token"},
							&grammar.MDTokenRule{TokenType: "bar_token"},
							&grammar.MDTokenRule{TokenType: "blam_token"},
						},
					},
					IsRoot: true,
				},
			},
			[]MDToken{
				mdTestToken{"floop_token"},
				mdTestToken{"bar_token"},
				mdTestToken{"blam_token"},
			},
			nil,
			errors.New("no match"),
		},
		{
			"product-rule-partial-match",
			map[string]grammar.MDGrammarRuleDef{
				"FOO": {
					Params: []string{},
					Rule: &grammar.MDProductRule{
						Terms: []grammar.MDGrammarRule{
							&grammar.MDTokenRule{TokenType: "bloop_token"},
							&grammar.MDTokenRule{TokenType: "bar_token"},
							&grammar.MDTokenRule{TokenType: "blam_token"},
						},
					},
					IsRoot: true,
				},
			},
			[]MDToken{
				mdTestToken{"bloop_token"},
				mdTestToken{"bar_token"},
				mdTestToken{"flim_token"},
			},
			nil,
			errors.New("no match"),
		},
		{
			"partial-parse",
			map[string]grammar.MDGrammarRuleDef{
				"FOO": {
					Params: []string{},
					Rule: &grammar.MDTokenRule{
						TokenType: "bloop_token",
					},
					IsRoot: true,
				},
			},
			[]MDToken{
				mdTestToken{"bloop_token"},
				mdTestToken{"glorp_token"},
			},
			&MDTokenRuleInstance{
				TokenType: "bloop_token",
			},
			fmt.Errorf("parsed partial input; 1 tokens remaining after parsing: [{glorp_token}]"),
		},
		{
			"no-roots",
			map[string]grammar.MDGrammarRuleDef{
				"FOO": {
					Params: []string{},
					Rule:   nil,
					IsRoot: false,
				},
				"BAR": {
					Params: []string{},
					Rule:   nil,
					IsRoot: false,
				},
			},
			[]MDToken{
				mdTestToken{"bloop_token"},
				mdTestToken{"glorp_token"},
			},
			nil,
			fmt.Errorf("invalid grammar rules - no root rule found"),
		},
		{
			"multiple-roots",
			map[string]grammar.MDGrammarRuleDef{
				"FOO": {
					Params: []string{},
					Rule:   nil,
					IsRoot: false,
				},
				"BAR": {
					Params: []string{},
					Rule:   nil,
					IsRoot: true,
				},
				"BAZ": {
					Params: []string{},
					Rule:   nil,
					IsRoot: true,
				},
			},
			[]MDToken{
				mdTestToken{"bloop_token"},
				mdTestToken{"glorp_token"},
			},
			nil,
			fmt.Errorf("invalid grammar rules - multiple root rules found: [BAR BAZ]"),
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(s *testing.T) {
			actualOutput, actualError := Parse(test.rules, test.tokens)
			if !reflect.DeepEqual(test.expectedOutput, actualOutput) {
				s.Errorf("outputs not equal - expected=%v, actual=%v", test.expectedOutput, actualOutput)
			}
			if (actualError != nil && test.expectedError != nil && test.expectedError.Error() != actualError.Error()) ||
				((actualError == nil || test.expectedError == nil) && test.expectedError != actualError) {
				s.Errorf("errors not equal - expected=%v, actual=%v", test.expectedError, actualError)
			}
		})
	}
}
