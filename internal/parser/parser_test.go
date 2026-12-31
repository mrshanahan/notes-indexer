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

func TestParse_Isolated(t *testing.T) {
	tests := []struct {
		name           string
		rules          map[string]grammar.MDGrammarRuleDef
		tokens         []MDToken
		expectedOutput MDGrammarRuleInstance
		expectedError  error
	}{}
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
				Rule: &grammar.MDTokenRule{
					TokenType: "bloop_token",
				},
				TokenType:  "bloop_token",
				TokenIndex: 0,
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
				Rule: &grammar.MDAtMostOneRule{
					Term: &grammar.MDTokenRule{
						TokenType: "bloop_token",
					},
				},
				Terms: []MDGrammarRuleInstance{
					&MDTokenRuleInstance{
						Rule: &grammar.MDTokenRule{
							TokenType: "bloop_token",
						},
						TokenType:  "bloop_token",
						TokenIndex: 0,
					},
				},
				TokenIndex: 0,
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
				Rule: &grammar.MDAtMostOneRule{
					Term: &grammar.MDTokenRule{
						TokenType: "bloop_token",
					},
				},
				Terms:      []MDGrammarRuleInstance{},
				TokenIndex: 0,
			},
			nil,
		},
		{
			"at-most-one-backtrack",
			map[string]grammar.MDGrammarRuleDef{
				"FOO": {
					Params: []string{},
					Rule: &grammar.MDProductRule{
						Terms: []grammar.MDGrammarRule{
							&grammar.MDAtMostOneRule{
								Term: &grammar.MDTokenRule{
									TokenType: "bloop_token",
								},
							},
							&grammar.MDTokenRule{TokenType: "bloop_token"},
						},
					},
					IsRoot: true,
				},
			},
			[]MDToken{
				mdTestToken{"bloop_token"},
			},
			&MDProductRuleInstance{
				Rule: &grammar.MDProductRule{
					Terms: []grammar.MDGrammarRule{
						&grammar.MDAtMostOneRule{
							Term: &grammar.MDTokenRule{
								TokenType: "bloop_token",
							},
						},
						&grammar.MDTokenRule{TokenType: "bloop_token"},
					},
				},
				Terms: []MDGrammarRuleInstance{
					&MDAtMostOneRuleInstance{
						Rule: &grammar.MDAtMostOneRule{
							Term: &grammar.MDTokenRule{
								TokenType: "bloop_token",
							},
						},
						Terms:      []MDGrammarRuleInstance{},
						TokenIndex: 0,
					},
					&MDTokenRuleInstance{
						Rule: &grammar.MDTokenRule{
							TokenType: "bloop_token",
						},
						TokenType:  "bloop_token",
						TokenIndex: 0,
					},
				},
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
				Rule: &grammar.MDZeroPlusRule{
					Term: &grammar.MDTokenRule{
						TokenType: "bloop_token",
					},
				},
				Terms:      []MDGrammarRuleInstance{},
				TokenIndex: 0,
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
				Rule: &grammar.MDZeroPlusRule{
					Term: &grammar.MDTokenRule{
						TokenType: "bloop_token",
					},
				},
				Terms: []MDGrammarRuleInstance{
					&MDTokenRuleInstance{
						Rule: &grammar.MDTokenRule{
							TokenType: "bloop_token",
						},
						TokenType:  "bloop_token",
						TokenIndex: 0,
					},
				},
				TokenIndex: 0,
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
				Rule: &grammar.MDZeroPlusRule{
					Term: &grammar.MDTokenRule{
						TokenType: "bloop_token",
					},
				},
				Terms: []MDGrammarRuleInstance{
					&MDTokenRuleInstance{
						Rule:       &grammar.MDTokenRule{TokenType: "bloop_token"},
						TokenType:  "bloop_token",
						TokenIndex: 0,
					},
					&MDTokenRuleInstance{
						Rule:       &grammar.MDTokenRule{TokenType: "bloop_token"},
						TokenType:  "bloop_token",
						TokenIndex: 1,
					},
					&MDTokenRuleInstance{
						Rule:       &grammar.MDTokenRule{TokenType: "bloop_token"},
						TokenType:  "bloop_token",
						TokenIndex: 2,
					},
					&MDTokenRuleInstance{
						Rule:       &grammar.MDTokenRule{TokenType: "bloop_token"},
						TokenType:  "bloop_token",
						TokenIndex: 3,
					},
					&MDTokenRuleInstance{
						Rule:       &grammar.MDTokenRule{TokenType: "bloop_token"},
						TokenType:  "bloop_token",
						TokenIndex: 4,
					},
				},
				TokenIndex: 0,
			},
			nil,
		},
		{
			"zero-plus-backtrack",
			map[string]grammar.MDGrammarRuleDef{
				"FOO": {
					Params: []string{},
					Rule: &grammar.MDProductRule{
						Terms: []grammar.MDGrammarRule{
							&grammar.MDZeroPlusRule{
								Term: &grammar.MDTokenRule{
									TokenType: "bloop_token",
								},
							},
							&grammar.MDTokenRule{TokenType: "bloop_token"},
						},
					},
					IsRoot: true,
				},
			},
			[]MDToken{
				mdTestToken{"bloop_token"},
				mdTestToken{"bloop_token"},
			},
			&MDProductRuleInstance{
				Rule: &grammar.MDProductRule{
					Terms: []grammar.MDGrammarRule{
						&grammar.MDZeroPlusRule{
							Term: &grammar.MDTokenRule{
								TokenType: "bloop_token",
							},
						},
						&grammar.MDTokenRule{TokenType: "bloop_token"},
					},
				},
				Terms: []MDGrammarRuleInstance{
					&MDZeroPlusRuleInstance{
						Rule: &grammar.MDZeroPlusRule{
							Term: &grammar.MDTokenRule{
								TokenType: "bloop_token",
							},
						},
						Terms: []MDGrammarRuleInstance{
							&MDTokenRuleInstance{
								Rule:       &grammar.MDTokenRule{TokenType: "bloop_token"},
								TokenType:  "bloop_token",
								TokenIndex: 0,
							},
						},
						TokenIndex: 0,
					},
					&MDTokenRuleInstance{
						Rule:       &grammar.MDTokenRule{TokenType: "bloop_token"},
						TokenType:  "bloop_token",
						TokenIndex: 1,
					},
				},
				TokenIndex: 0,
			},
			nil,
		},
		{
			"one-plus-zero",
			map[string]grammar.MDGrammarRuleDef{
				"FOO": {
					Params: []string{},
					Rule: &grammar.MDOnePlusRule{
						Term: &grammar.MDTokenRule{
							TokenType: "bloop_token",
						},
					},
					IsRoot: true,
				},
			},
			[]MDToken{},
			nil,
			fmt.Errorf("no match"),
		},
		{
			"one-plus-one",
			map[string]grammar.MDGrammarRuleDef{
				"FOO": {
					Params: []string{},
					Rule: &grammar.MDOnePlusRule{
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
			&MDOnePlusRuleInstance{
				Rule: &grammar.MDOnePlusRule{
					Term: &grammar.MDTokenRule{
						TokenType: "bloop_token",
					},
				},
				Terms: []MDGrammarRuleInstance{
					&MDTokenRuleInstance{
						Rule: &grammar.MDTokenRule{
							TokenType: "bloop_token",
						},
						TokenType:  "bloop_token",
						TokenIndex: 0,
					},
				},
				TokenIndex: 0,
			},
			nil,
		},
		{
			"one-plus-many",
			map[string]grammar.MDGrammarRuleDef{
				"FOO": {
					Params: []string{},
					Rule: &grammar.MDOnePlusRule{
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
			&MDOnePlusRuleInstance{
				Rule: &grammar.MDOnePlusRule{
					Term: &grammar.MDTokenRule{
						TokenType: "bloop_token",
					},
				},
				Terms: []MDGrammarRuleInstance{
					&MDTokenRuleInstance{
						Rule:       &grammar.MDTokenRule{TokenType: "bloop_token"},
						TokenType:  "bloop_token",
						TokenIndex: 0,
					},
					&MDTokenRuleInstance{
						Rule:       &grammar.MDTokenRule{TokenType: "bloop_token"},
						TokenType:  "bloop_token",
						TokenIndex: 1,
					},
					&MDTokenRuleInstance{
						Rule:       &grammar.MDTokenRule{TokenType: "bloop_token"},
						TokenType:  "bloop_token",
						TokenIndex: 2,
					},
					&MDTokenRuleInstance{
						Rule:       &grammar.MDTokenRule{TokenType: "bloop_token"},
						TokenType:  "bloop_token",
						TokenIndex: 3,
					},
					&MDTokenRuleInstance{
						Rule:       &grammar.MDTokenRule{TokenType: "bloop_token"},
						TokenType:  "bloop_token",
						TokenIndex: 4,
					},
				},
				TokenIndex: 0,
			},
			nil,
		},
		{
			"one-plus-backtrack",
			map[string]grammar.MDGrammarRuleDef{
				"FOO": {
					Params: []string{},
					Rule: &grammar.MDProductRule{
						Terms: []grammar.MDGrammarRule{
							&grammar.MDOnePlusRule{
								Term: &grammar.MDTokenRule{
									TokenType: "bloop_token",
								},
							},
							&grammar.MDTokenRule{TokenType: "bloop_token"},
						},
					},
					IsRoot: true,
				},
			},
			[]MDToken{
				mdTestToken{"bloop_token"},
				mdTestToken{"bloop_token"},
				mdTestToken{"bloop_token"},
			},
			&MDProductRuleInstance{
				Rule: &grammar.MDProductRule{
					Terms: []grammar.MDGrammarRule{
						&grammar.MDOnePlusRule{
							Term: &grammar.MDTokenRule{
								TokenType: "bloop_token",
							},
						},
						&grammar.MDTokenRule{TokenType: "bloop_token"},
					},
				},
				Terms: []MDGrammarRuleInstance{
					&MDOnePlusRuleInstance{
						Rule: &grammar.MDOnePlusRule{
							Term: &grammar.MDTokenRule{
								TokenType: "bloop_token",
							},
						},
						Terms: []MDGrammarRuleInstance{
							&MDTokenRuleInstance{
								Rule:       &grammar.MDTokenRule{TokenType: "bloop_token"},
								TokenType:  "bloop_token",
								TokenIndex: 0,
							},
							&MDTokenRuleInstance{
								Rule:       &grammar.MDTokenRule{TokenType: "bloop_token"},
								TokenType:  "bloop_token",
								TokenIndex: 1,
							},
						},
						TokenIndex: 0,
					},
					&MDTokenRuleInstance{
						Rule:       &grammar.MDTokenRule{TokenType: "bloop_token"},
						TokenType:  "bloop_token",
						TokenIndex: 2,
					},
				},
				TokenIndex: 0,
			},
			nil,
		},
		{
			"one-plus-multi-backtrack",
			map[string]grammar.MDGrammarRuleDef{
				"FOO": {
					Params: []string{},
					Rule: &grammar.MDProductRule{
						Terms: []grammar.MDGrammarRule{
							&grammar.MDOnePlusRule{
								Term: &grammar.MDTokenRule{
									TokenType: "bloop_token",
								},
							},
							&grammar.MDTokenRule{TokenType: "bloop_token"},
							&grammar.MDTokenRule{TokenType: "bloop_token"},
							&grammar.MDTokenRule{TokenType: "bloop_token"},
							&grammar.MDTokenRule{TokenType: "bloop_token"},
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
				mdTestToken{"bloop_token"},
			},
			&MDProductRuleInstance{
				Rule: &grammar.MDProductRule{
					Terms: []grammar.MDGrammarRule{
						&grammar.MDOnePlusRule{
							Term: &grammar.MDTokenRule{
								TokenType: "bloop_token",
							},
						},
						&grammar.MDTokenRule{TokenType: "bloop_token"},
						&grammar.MDTokenRule{TokenType: "bloop_token"},
						&grammar.MDTokenRule{TokenType: "bloop_token"},
						&grammar.MDTokenRule{TokenType: "bloop_token"},
					},
				},
				Terms: []MDGrammarRuleInstance{
					&MDOnePlusRuleInstance{
						Rule: &grammar.MDOnePlusRule{
							Term: &grammar.MDTokenRule{
								TokenType: "bloop_token",
							},
						},
						Terms: []MDGrammarRuleInstance{
							&MDTokenRuleInstance{
								Rule:       &grammar.MDTokenRule{TokenType: "bloop_token"},
								TokenType:  "bloop_token",
								TokenIndex: 0,
							},
							&MDTokenRuleInstance{
								Rule:       &grammar.MDTokenRule{TokenType: "bloop_token"},
								TokenType:  "bloop_token",
								TokenIndex: 1,
							},
						},
						TokenIndex: 0,
					},
					&MDTokenRuleInstance{
						Rule:       &grammar.MDTokenRule{TokenType: "bloop_token"},
						TokenType:  "bloop_token",
						TokenIndex: 2,
					},
					&MDTokenRuleInstance{
						Rule:       &grammar.MDTokenRule{TokenType: "bloop_token"},
						TokenType:  "bloop_token",
						TokenIndex: 3,
					},
					&MDTokenRuleInstance{
						Rule:       &grammar.MDTokenRule{TokenType: "bloop_token"},
						TokenType:  "bloop_token",
						TokenIndex: 4,
					},
					&MDTokenRuleInstance{
						Rule:       &grammar.MDTokenRule{TokenType: "bloop_token"},
						TokenType:  "bloop_token",
						TokenIndex: 5,
					},
				},
				TokenIndex: 0,
			},
			nil,
		},
		{
			"custom-repeat-zero-min-zero",
			map[string]grammar.MDGrammarRuleDef{
				"FOO": {
					Params: []string{},
					Rule: &grammar.MDCustomRepeatRule{
						Term: &grammar.MDTokenRule{
							TokenType: "bloop_token",
						},
						From: 0,
						To:   2,
					},
					IsRoot: true,
				},
			},
			[]MDToken{},
			&MDCustomRepeatRuleInstance{
				Rule: &grammar.MDCustomRepeatRule{
					Term: &grammar.MDTokenRule{
						TokenType: "bloop_token",
					},
					From: 0,
					To:   2,
				},
				Terms:      []MDGrammarRuleInstance{},
				TokenIndex: 0,
			},
			nil,
		},
		{
			"custom-repeat-one-min-zero",
			map[string]grammar.MDGrammarRuleDef{
				"FOO": {
					Params: []string{},
					Rule: &grammar.MDCustomRepeatRule{
						Term: &grammar.MDTokenRule{
							TokenType: "bloop_token",
						},
						From: 0,
						To:   2,
					},
					IsRoot: true,
				},
			},
			[]MDToken{
				mdTestToken{"bloop_token"},
			},
			&MDCustomRepeatRuleInstance{
				Rule: &grammar.MDCustomRepeatRule{
					Term: &grammar.MDTokenRule{
						TokenType: "bloop_token",
					},
					From: 0,
					To:   2,
				},
				Terms: []MDGrammarRuleInstance{
					&MDTokenRuleInstance{
						Rule:       &grammar.MDTokenRule{TokenType: "bloop_token"},
						TokenType:  "bloop_token",
						TokenIndex: 0,
					},
				},
				TokenIndex: 0,
			},
			nil,
		},
		{
			"custom-repeat-many-min-zero",
			map[string]grammar.MDGrammarRuleDef{
				"FOO": {
					Params: []string{},
					Rule: &grammar.MDCustomRepeatRule{
						Term: &grammar.MDTokenRule{
							TokenType: "bloop_token",
						},
						From: 0,
						To:   2,
					},
					IsRoot: true,
				},
			},
			[]MDToken{
				mdTestToken{"bloop_token"},
				mdTestToken{"bloop_token"},
			},
			&MDCustomRepeatRuleInstance{
				Rule: &grammar.MDCustomRepeatRule{
					Term: &grammar.MDTokenRule{
						TokenType: "bloop_token",
					},
					From: 0,
					To:   2,
				},
				Terms: []MDGrammarRuleInstance{
					&MDTokenRuleInstance{
						Rule:       &grammar.MDTokenRule{TokenType: "bloop_token"},
						TokenType:  "bloop_token",
						TokenIndex: 0,
					},
					&MDTokenRuleInstance{
						Rule:       &grammar.MDTokenRule{TokenType: "bloop_token"},
						TokenType:  "bloop_token",
						TokenIndex: 1,
					},
				},
				TokenIndex: 0,
			},
			nil,
		},
		{
			"custom-repeat-zero-min-one",
			map[string]grammar.MDGrammarRuleDef{
				"FOO": {
					Params: []string{},
					Rule: &grammar.MDCustomRepeatRule{
						Term: &grammar.MDTokenRule{
							TokenType: "bloop_token",
						},
						From: 1,
						To:   2,
					},
					IsRoot: true,
				},
			},
			[]MDToken{},
			nil,
			fmt.Errorf("no match"),
		},
		{
			"custom-repeat-one-min-one",
			map[string]grammar.MDGrammarRuleDef{
				"FOO": {
					Params: []string{},
					Rule: &grammar.MDCustomRepeatRule{
						Term: &grammar.MDTokenRule{
							TokenType: "bloop_token",
						},
						From: 1,
						To:   2,
					},
					IsRoot: true,
				},
			},
			[]MDToken{
				mdTestToken{"bloop_token"},
			},
			&MDCustomRepeatRuleInstance{
				Rule: &grammar.MDCustomRepeatRule{
					Term: &grammar.MDTokenRule{
						TokenType: "bloop_token",
					},
					From: 1,
					To:   2,
				},
				Terms: []MDGrammarRuleInstance{
					&MDTokenRuleInstance{
						Rule:       &grammar.MDTokenRule{TokenType: "bloop_token"},
						TokenType:  "bloop_token",
						TokenIndex: 0,
					},
				},
				TokenIndex: 0,
			},
			nil,
		},
		{
			"custom-repeat-many-min-one",
			map[string]grammar.MDGrammarRuleDef{
				"FOO": {
					Params: []string{},
					Rule: &grammar.MDCustomRepeatRule{
						Term: &grammar.MDTokenRule{
							TokenType: "bloop_token",
						},
						From: 1,
						To:   2,
					},
					IsRoot: true,
				},
			},
			[]MDToken{
				mdTestToken{"bloop_token"},
				mdTestToken{"bloop_token"},
			},
			&MDCustomRepeatRuleInstance{
				Rule: &grammar.MDCustomRepeatRule{
					Term: &grammar.MDTokenRule{
						TokenType: "bloop_token",
					},
					From: 1,
					To:   2,
				},
				Terms: []MDGrammarRuleInstance{
					&MDTokenRuleInstance{
						Rule:       &grammar.MDTokenRule{TokenType: "bloop_token"},
						TokenType:  "bloop_token",
						TokenIndex: 0,
					},
					&MDTokenRuleInstance{
						Rule:       &grammar.MDTokenRule{TokenType: "bloop_token"},
						TokenType:  "bloop_token",
						TokenIndex: 1,
					},
				},
				TokenIndex: 0,
			},
			nil,
		},
		{
			"custom-repeat-many-min-less",
			map[string]grammar.MDGrammarRuleDef{
				"FOO": {
					Params: []string{},
					Rule: &grammar.MDCustomRepeatRule{
						Term: &grammar.MDTokenRule{
							TokenType: "bloop_token",
						},
						From: 4,
						To:   6,
					},
					IsRoot: true,
				},
			},
			[]MDToken{
				mdTestToken{"bloop_token"},
				mdTestToken{"bloop_token"},
				mdTestToken{"bloop_token"},
			},
			nil,
			fmt.Errorf("no match"),
		},
		{
			"custom-repeat-many-min-many",
			map[string]grammar.MDGrammarRuleDef{
				"FOO": {
					Params: []string{},
					Rule: &grammar.MDCustomRepeatRule{
						Term: &grammar.MDTokenRule{
							TokenType: "bloop_token",
						},
						From: 4,
						To:   6,
					},
					IsRoot: true,
				},
			},
			[]MDToken{
				mdTestToken{"bloop_token"},
				mdTestToken{"bloop_token"},
				mdTestToken{"bloop_token"},
				mdTestToken{"bloop_token"},
			},
			&MDCustomRepeatRuleInstance{
				Rule: &grammar.MDCustomRepeatRule{
					Term: &grammar.MDTokenRule{
						TokenType: "bloop_token",
					},
					From: 4,
					To:   6,
				},
				Terms: []MDGrammarRuleInstance{
					&MDTokenRuleInstance{
						Rule:       &grammar.MDTokenRule{TokenType: "bloop_token"},
						TokenType:  "bloop_token",
						TokenIndex: 0,
					},
					&MDTokenRuleInstance{
						Rule:       &grammar.MDTokenRule{TokenType: "bloop_token"},
						TokenType:  "bloop_token",
						TokenIndex: 1,
					},
					&MDTokenRuleInstance{
						Rule:       &grammar.MDTokenRule{TokenType: "bloop_token"},
						TokenType:  "bloop_token",
						TokenIndex: 2,
					},
					&MDTokenRuleInstance{
						Rule:       &grammar.MDTokenRule{TokenType: "bloop_token"},
						TokenType:  "bloop_token",
						TokenIndex: 3,
					},
				},
				TokenIndex: 0,
			},
			nil,
		},
		{
			"custom-repeat-one-max-one",
			map[string]grammar.MDGrammarRuleDef{
				"FOO": {
					Params: []string{},
					Rule: &grammar.MDCustomRepeatRule{
						Term: &grammar.MDTokenRule{
							TokenType: "bloop_token",
						},
						From: 0,
						To:   1,
					},
					IsRoot: true,
				},
			},
			[]MDToken{
				mdTestToken{"bloop_token"},
			},
			&MDCustomRepeatRuleInstance{
				Rule: &grammar.MDCustomRepeatRule{
					Term: &grammar.MDTokenRule{
						TokenType: "bloop_token",
					},
					From: 0,
					To:   1,
				},
				Terms: []MDGrammarRuleInstance{
					&MDTokenRuleInstance{
						Rule:       &grammar.MDTokenRule{TokenType: "bloop_token"},
						TokenType:  "bloop_token",
						TokenIndex: 0,
					},
				},
				TokenIndex: 0,
			},
			nil,
		},
		{
			"custom-repeat-many-max-one",
			map[string]grammar.MDGrammarRuleDef{
				"FOO": {
					Params: []string{},
					Rule: &grammar.MDCustomRepeatRule{
						Term: &grammar.MDTokenRule{
							TokenType: "bloop_token",
						},
						From: 0,
						To:   1,
					},
					IsRoot: true,
				},
			},
			[]MDToken{
				mdTestToken{"bloop_token"},
				mdTestToken{"bloop_token"},
			},
			nil,
			fmt.Errorf("no match"),
		},
		{
			"custom-repeat-one-max-many",
			map[string]grammar.MDGrammarRuleDef{
				"FOO": {
					Params: []string{},
					Rule: &grammar.MDCustomRepeatRule{
						Term: &grammar.MDTokenRule{
							TokenType: "bloop_token",
						},
						From: 0,
						To:   2,
					},
					IsRoot: true,
				},
			},
			[]MDToken{
				mdTestToken{"bloop_token"},
			},
			&MDCustomRepeatRuleInstance{
				Rule: &grammar.MDCustomRepeatRule{
					Term: &grammar.MDTokenRule{
						TokenType: "bloop_token",
					},
					From: 0,
					To:   2,
				},
				Terms: []MDGrammarRuleInstance{
					&MDTokenRuleInstance{
						Rule:       &grammar.MDTokenRule{TokenType: "bloop_token"},
						TokenType:  "bloop_token",
						TokenIndex: 0,
					},
				},
				TokenIndex: 0,
			},
			nil,
		},
		{
			"custom-repeat-many-max-many",
			map[string]grammar.MDGrammarRuleDef{
				"FOO": {
					Params: []string{},
					Rule: &grammar.MDCustomRepeatRule{
						Term: &grammar.MDTokenRule{
							TokenType: "bloop_token",
						},
						From: 2,
						To:   4,
					},
					IsRoot: true,
				},
			},
			[]MDToken{
				mdTestToken{"bloop_token"},
				mdTestToken{"bloop_token"},
				mdTestToken{"bloop_token"},
				mdTestToken{"bloop_token"},
			},
			&MDCustomRepeatRuleInstance{
				Rule: &grammar.MDCustomRepeatRule{
					Term: &grammar.MDTokenRule{
						TokenType: "bloop_token",
					},
					From: 2,
					To:   4,
				},
				Terms: []MDGrammarRuleInstance{
					&MDTokenRuleInstance{
						Rule:       &grammar.MDTokenRule{TokenType: "bloop_token"},
						TokenType:  "bloop_token",
						TokenIndex: 0,
					},
					&MDTokenRuleInstance{
						Rule:       &grammar.MDTokenRule{TokenType: "bloop_token"},
						TokenType:  "bloop_token",
						TokenIndex: 1,
					},
					&MDTokenRuleInstance{
						Rule:       &grammar.MDTokenRule{TokenType: "bloop_token"},
						TokenType:  "bloop_token",
						TokenIndex: 2,
					},
					&MDTokenRuleInstance{
						Rule:       &grammar.MDTokenRule{TokenType: "bloop_token"},
						TokenType:  "bloop_token",
						TokenIndex: 3,
					},
				},
				TokenIndex: 0,
			},
			nil,
		},
		{
			"custom-repeat-backtrack-to-zero",
			map[string]grammar.MDGrammarRuleDef{
				"FOO": {
					Params: []string{},
					Rule: &grammar.MDProductRule{
						Terms: []grammar.MDGrammarRule{
							&grammar.MDCustomRepeatRule{
								Term: &grammar.MDTokenRule{
									TokenType: "bloop_token",
								},
								From: 0,
								To:   2,
							},
							&grammar.MDTokenRule{TokenType: "bloop_token"},
						},
					},
					IsRoot: true,
				},
			},
			[]MDToken{
				mdTestToken{"bloop_token"},
			},
			&MDProductRuleInstance{
				Rule: &grammar.MDProductRule{
					Terms: []grammar.MDGrammarRule{
						&grammar.MDCustomRepeatRule{
							Term: &grammar.MDTokenRule{
								TokenType: "bloop_token",
							},
							From: 0,
							To:   2,
						},
						&grammar.MDTokenRule{TokenType: "bloop_token"},
					},
				},
				Terms: []MDGrammarRuleInstance{
					&MDCustomRepeatRuleInstance{
						Rule: &grammar.MDCustomRepeatRule{
							Term: &grammar.MDTokenRule{
								TokenType: "bloop_token",
							},
							From: 0,
							To:   2,
						},
						Terms:      []MDGrammarRuleInstance{},
						TokenIndex: 0,
					},
					&MDTokenRuleInstance{
						Rule:       &grammar.MDTokenRule{TokenType: "bloop_token"},
						TokenType:  "bloop_token",
						TokenIndex: 0,
					},
				},
				TokenIndex: 0,
			},
			nil,
		},
		{
			"custom-repeat-backtrack-to-one",
			map[string]grammar.MDGrammarRuleDef{
				"FOO": {
					Params: []string{},
					Rule: &grammar.MDProductRule{
						Terms: []grammar.MDGrammarRule{
							&grammar.MDCustomRepeatRule{
								Term: &grammar.MDTokenRule{
									TokenType: "bloop_token",
								},
								From: 1,
								To:   3,
							},
							&grammar.MDTokenRule{TokenType: "bloop_token"},
							&grammar.MDTokenRule{TokenType: "bloop_token"},
						},
					},
					IsRoot: true,
				},
			},
			[]MDToken{
				mdTestToken{"bloop_token"},
				mdTestToken{"bloop_token"},
				mdTestToken{"bloop_token"},
			},
			&MDProductRuleInstance{
				Rule: &grammar.MDProductRule{
					Terms: []grammar.MDGrammarRule{
						&grammar.MDCustomRepeatRule{
							Term: &grammar.MDTokenRule{
								TokenType: "bloop_token",
							},
							From: 1,
							To:   3,
						},
						&grammar.MDTokenRule{TokenType: "bloop_token"},
						&grammar.MDTokenRule{TokenType: "bloop_token"},
					},
				},
				Terms: []MDGrammarRuleInstance{
					&MDCustomRepeatRuleInstance{
						Rule: &grammar.MDCustomRepeatRule{
							Term: &grammar.MDTokenRule{
								TokenType: "bloop_token",
							},
							From: 1,
							To:   3,
						},
						Terms: []MDGrammarRuleInstance{
							&MDTokenRuleInstance{
								Rule:       &grammar.MDTokenRule{TokenType: "bloop_token"},
								TokenType:  "bloop_token",
								TokenIndex: 0,
							},
						},
						TokenIndex: 0,
					},
					&MDTokenRuleInstance{
						Rule:       &grammar.MDTokenRule{TokenType: "bloop_token"},
						TokenType:  "bloop_token",
						TokenIndex: 1,
					},
					&MDTokenRuleInstance{
						Rule:       &grammar.MDTokenRule{TokenType: "bloop_token"},
						TokenType:  "bloop_token",
						TokenIndex: 2,
					},
				},
				TokenIndex: 0,
			},
			nil,
		},
		{
			"custom-repeat-backtrack-to-many",
			map[string]grammar.MDGrammarRuleDef{
				"FOO": {
					Params: []string{},
					Rule: &grammar.MDProductRule{
						Terms: []grammar.MDGrammarRule{
							&grammar.MDCustomRepeatRule{
								Term: &grammar.MDTokenRule{
									TokenType: "bloop_token",
								},
								From: 3,
								To:   5,
							},
							&grammar.MDTokenRule{TokenType: "bloop_token"},
							&grammar.MDTokenRule{TokenType: "bloop_token"},
							&grammar.MDTokenRule{TokenType: "bloop_token"},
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
				mdTestToken{"bloop_token"},
			},
			&MDProductRuleInstance{
				Rule: &grammar.MDProductRule{
					Terms: []grammar.MDGrammarRule{
						&grammar.MDCustomRepeatRule{
							Term: &grammar.MDTokenRule{
								TokenType: "bloop_token",
							},
							From: 3,
							To:   5,
						},
						&grammar.MDTokenRule{TokenType: "bloop_token"},
						&grammar.MDTokenRule{TokenType: "bloop_token"},
						&grammar.MDTokenRule{TokenType: "bloop_token"},
					},
				},
				Terms: []MDGrammarRuleInstance{
					&MDCustomRepeatRuleInstance{
						Rule: &grammar.MDCustomRepeatRule{
							Term: &grammar.MDTokenRule{
								TokenType: "bloop_token",
							},
							From: 3,
							To:   5,
						},
						Terms: []MDGrammarRuleInstance{
							&MDTokenRuleInstance{
								Rule:       &grammar.MDTokenRule{TokenType: "bloop_token"},
								TokenType:  "bloop_token",
								TokenIndex: 0,
							},
							&MDTokenRuleInstance{
								Rule:       &grammar.MDTokenRule{TokenType: "bloop_token"},
								TokenType:  "bloop_token",
								TokenIndex: 1,
							},
							&MDTokenRuleInstance{
								Rule:       &grammar.MDTokenRule{TokenType: "bloop_token"},
								TokenType:  "bloop_token",
								TokenIndex: 2,
							},
						},
						TokenIndex: 0,
					},
					&MDTokenRuleInstance{
						Rule:       &grammar.MDTokenRule{TokenType: "bloop_token"},
						TokenType:  "bloop_token",
						TokenIndex: 3,
					},
					&MDTokenRuleInstance{
						Rule:       &grammar.MDTokenRule{TokenType: "bloop_token"},
						TokenType:  "bloop_token",
						TokenIndex: 4,
					},
					&MDTokenRuleInstance{
						Rule:       &grammar.MDTokenRule{TokenType: "bloop_token"},
						TokenType:  "bloop_token",
						TokenIndex: 5,
					},
				},
				TokenIndex: 0,
			},
			nil,
		},
		{
			"custom-repeat-backtrack-to-under-min",
			map[string]grammar.MDGrammarRuleDef{
				"FOO": {
					Params: []string{},
					Rule: &grammar.MDProductRule{
						Terms: []grammar.MDGrammarRule{
							&grammar.MDCustomRepeatRule{
								Term: &grammar.MDTokenRule{
									TokenType: "bloop_token",
								},
								From: 3,
								To:   5,
							},
							&grammar.MDTokenRule{TokenType: "bloop_token"},
							&grammar.MDTokenRule{TokenType: "bloop_token"},
							&grammar.MDTokenRule{TokenType: "bloop_token"},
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
			nil,
			fmt.Errorf("no match"),
		},
		{
			"repeat-rules-greedy",
			map[string]grammar.MDGrammarRuleDef{
				"FOO": {
					Params: []string{},
					Rule: &grammar.MDProductRule{
						Terms: []grammar.MDGrammarRule{
							&grammar.MDCustomRepeatRule{
								Term: &grammar.MDTokenRule{
									TokenType: "bloop_token",
								},
								From: 1,
								To:   3,
							},
							&grammar.MDOnePlusRule{
								Term: &grammar.MDTokenRule{
									TokenType: "bloop_token",
								},
							},
							&grammar.MDZeroPlusRule{
								Term: &grammar.MDTokenRule{
									TokenType: "bloop_token",
								},
							},
							&grammar.MDOnePlusRule{
								Term: &grammar.MDTokenRule{
									TokenType: "bloop_token",
								},
							},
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
				mdTestToken{"bloop_token"},
			},
			&MDProductRuleInstance{
				Rule: &grammar.MDProductRule{
					Terms: []grammar.MDGrammarRule{
						&grammar.MDCustomRepeatRule{
							Term: &grammar.MDTokenRule{
								TokenType: "bloop_token",
							},
							From: 1,
							To:   3,
						},
						&grammar.MDOnePlusRule{
							Term: &grammar.MDTokenRule{
								TokenType: "bloop_token",
							},
						},
						&grammar.MDZeroPlusRule{
							Term: &grammar.MDTokenRule{
								TokenType: "bloop_token",
							},
						},
						&grammar.MDOnePlusRule{
							Term: &grammar.MDTokenRule{
								TokenType: "bloop_token",
							},
						},
					},
				},
				Terms: []MDGrammarRuleInstance{
					&MDCustomRepeatRuleInstance{
						Rule: &grammar.MDCustomRepeatRule{
							Term: &grammar.MDTokenRule{
								TokenType: "bloop_token",
							},
							From: 1,
							To:   3,
						},
						Terms: []MDGrammarRuleInstance{
							&MDTokenRuleInstance{
								Rule:       &grammar.MDTokenRule{TokenType: "bloop_token"},
								TokenType:  "bloop_token",
								TokenIndex: 0,
							},
							&MDTokenRuleInstance{
								Rule:       &grammar.MDTokenRule{TokenType: "bloop_token"},
								TokenType:  "bloop_token",
								TokenIndex: 1,
							},
							&MDTokenRuleInstance{
								Rule:       &grammar.MDTokenRule{TokenType: "bloop_token"},
								TokenType:  "bloop_token",
								TokenIndex: 2,
							},
						},
						TokenIndex: 0,
					},
					&MDOnePlusRuleInstance{
						Rule: &grammar.MDOnePlusRule{
							Term: &grammar.MDTokenRule{
								TokenType: "bloop_token",
							},
						},
						Terms: []MDGrammarRuleInstance{
							&MDTokenRuleInstance{
								Rule:       &grammar.MDTokenRule{TokenType: "bloop_token"},
								TokenType:  "bloop_token",
								TokenIndex: 3,
							},
							&MDTokenRuleInstance{
								Rule:       &grammar.MDTokenRule{TokenType: "bloop_token"},
								TokenType:  "bloop_token",
								TokenIndex: 4,
							},
						},
						TokenIndex: 3,
					},
					&MDZeroPlusRuleInstance{
						Rule: &grammar.MDZeroPlusRule{
							Term: &grammar.MDTokenRule{
								TokenType: "bloop_token",
							},
						},
						Terms:      []MDGrammarRuleInstance{},
						TokenIndex: 5,
					},
					&MDOnePlusRuleInstance{
						Rule: &grammar.MDOnePlusRule{
							Term: &grammar.MDTokenRule{
								TokenType: "bloop_token",
							},
						},
						Terms: []MDGrammarRuleInstance{
							&MDTokenRuleInstance{
								Rule:       &grammar.MDTokenRule{TokenType: "bloop_token"},
								TokenType:  "bloop_token",
								TokenIndex: 5,
							},
						},
						TokenIndex: 5,
					},
				},
				TokenIndex: 0,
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
					Rule: &grammar.MDTokenRule{
						TokenType: "bloop_token",
					},
					TokenType:  "bloop_token",
					TokenIndex: 0,
				},
				TokenIndex: 0,
				Rule: &grammar.MDRefRule{
					Name:   "BAR",
					Parent: nil,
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
				Rule: &grammar.MDProductRule{
					Terms: []grammar.MDGrammarRule{
						&grammar.MDTokenRule{TokenType: "bloop_token"},
						&grammar.MDTokenRule{TokenType: "bar_token"},
						&grammar.MDTokenRule{TokenType: "blam_token"},
					},
				},
				Terms: []MDGrammarRuleInstance{
					&MDTokenRuleInstance{
						Rule:       &grammar.MDTokenRule{TokenType: "bloop_token"},
						TokenType:  "bloop_token",
						TokenIndex: 0,
					},
					&MDTokenRuleInstance{
						Rule:       &grammar.MDTokenRule{TokenType: "bar_token"},
						TokenType:  "bar_token",
						TokenIndex: 1,
					},
					&MDTokenRuleInstance{
						Rule:       &grammar.MDTokenRule{TokenType: "blam_token"},
						TokenType:  "blam_token",
						TokenIndex: 2,
					},
				},
				TokenIndex: 0,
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
			"union-rule-match-first",
			map[string]grammar.MDGrammarRuleDef{
				"FOO": {
					Params: []string{},
					Rule: &grammar.MDUnionRule{
						Terms: []grammar.MDGrammarRule{
							&grammar.MDTokenRule{TokenType: "bloop_token"},
							&grammar.MDTokenRule{TokenType: "bar_token"},
							&grammar.MDTokenRule{TokenType: "blam_token"},
							&grammar.MDTokenRule{TokenType: "flim_token"},
						},
					},
					IsRoot: true,
				},
			},
			[]MDToken{
				mdTestToken{"bloop_token"},
			},
			&MDUnionRuleInstance{
				Rule: &grammar.MDUnionRule{
					Terms: []grammar.MDGrammarRule{
						&grammar.MDTokenRule{TokenType: "bloop_token"},
						&grammar.MDTokenRule{TokenType: "bar_token"},
						&grammar.MDTokenRule{TokenType: "blam_token"},
						&grammar.MDTokenRule{TokenType: "flim_token"},
					},
				},
				MatchingTermIndex: 0,
				MatchingTerm: &MDTokenRuleInstance{
					Rule:       &grammar.MDTokenRule{TokenType: "bloop_token"},
					TokenType:  "bloop_token",
					TokenIndex: 0,
				},
				TokenIndex: 0,
			},
			nil,
		},
		{
			"union-rule-match-middle",
			map[string]grammar.MDGrammarRuleDef{
				"FOO": {
					Params: []string{},
					Rule: &grammar.MDUnionRule{
						Terms: []grammar.MDGrammarRule{
							&grammar.MDTokenRule{TokenType: "bloop_token"},
							&grammar.MDTokenRule{TokenType: "bar_token"},
							&grammar.MDTokenRule{TokenType: "blam_token"},
							&grammar.MDTokenRule{TokenType: "flim_token"},
						},
					},
					IsRoot: true,
				},
			},
			[]MDToken{
				mdTestToken{"bar_token"},
			},
			&MDUnionRuleInstance{
				Rule: &grammar.MDUnionRule{
					Terms: []grammar.MDGrammarRule{
						&grammar.MDTokenRule{TokenType: "bloop_token"},
						&grammar.MDTokenRule{TokenType: "bar_token"},
						&grammar.MDTokenRule{TokenType: "blam_token"},
						&grammar.MDTokenRule{TokenType: "flim_token"},
					},
				},
				MatchingTermIndex: 1,
				MatchingTerm: &MDTokenRuleInstance{
					Rule:       &grammar.MDTokenRule{TokenType: "bar_token"},
					TokenType:  "bar_token",
					TokenIndex: 0,
				},
				TokenIndex: 0,
			},
			nil,
		},
		{
			"union-rule-match-last",
			map[string]grammar.MDGrammarRuleDef{
				"FOO": {
					Params: []string{},
					Rule: &grammar.MDUnionRule{
						Terms: []grammar.MDGrammarRule{
							&grammar.MDTokenRule{TokenType: "bloop_token"},
							&grammar.MDTokenRule{TokenType: "bar_token"},
							&grammar.MDTokenRule{TokenType: "blam_token"},
							&grammar.MDTokenRule{TokenType: "flim_token"},
						},
					},
					IsRoot: true,
				},
			},
			[]MDToken{
				mdTestToken{"flim_token"},
			},
			&MDUnionRuleInstance{
				Rule: &grammar.MDUnionRule{
					Terms: []grammar.MDGrammarRule{
						&grammar.MDTokenRule{TokenType: "bloop_token"},
						&grammar.MDTokenRule{TokenType: "bar_token"},
						&grammar.MDTokenRule{TokenType: "blam_token"},
						&grammar.MDTokenRule{TokenType: "flim_token"},
					},
				},
				MatchingTermIndex: 3,
				MatchingTerm: &MDTokenRuleInstance{
					Rule:       &grammar.MDTokenRule{TokenType: "flim_token"},
					TokenType:  "flim_token",
					TokenIndex: 0,
				},
				TokenIndex: 0,
			},
			nil,
		},
		{
			"union-rule-no-match",
			map[string]grammar.MDGrammarRuleDef{
				"FOO": {
					Params: []string{},
					Rule: &grammar.MDUnionRule{
						Terms: []grammar.MDGrammarRule{
							&grammar.MDTokenRule{TokenType: "bloop_token"},
							&grammar.MDTokenRule{TokenType: "bar_token"},
							&grammar.MDTokenRule{TokenType: "blam_token"},
							&grammar.MDTokenRule{TokenType: "flim_token"},
						},
					},
					IsRoot: true,
				},
			},
			[]MDToken{
				mdTestToken{"blorp_token"},
			},
			nil,
			errors.New("no match"),
		},
		{
			"union-rule-partial-match",
			map[string]grammar.MDGrammarRuleDef{
				"FOO": {
					Params: []string{},
					Rule: &grammar.MDUnionRule{
						Terms: []grammar.MDGrammarRule{
							&grammar.MDTokenRule{TokenType: "bloop_token"},
							&grammar.MDTokenRule{TokenType: "bar_token"},
							&grammar.MDTokenRule{TokenType: "blam_token"},
							&grammar.MDTokenRule{TokenType: "flim_token"},
						},
					},
					IsRoot: true,
				},
			},
			[]MDToken{
				mdTestToken{"bloop_token"},
				mdTestToken{"blorp_token"},
			},
			nil,
			fmt.Errorf("no match"),
		},
		{
			"union-rule-backtrack",
			map[string]grammar.MDGrammarRuleDef{
				"FOO": {
					Params: []string{},
					Rule: &grammar.MDProductRule{
						Terms: []grammar.MDGrammarRule{
							&grammar.MDUnionRule{
								Terms: []grammar.MDGrammarRule{
									&grammar.MDTokenRule{TokenType: "bloop_token"},
									&grammar.MDProductRule{
										Terms: []grammar.MDGrammarRule{
											&grammar.MDTokenRule{TokenType: "bloop_token"},
											&grammar.MDTokenRule{TokenType: "bar_token"},
										},
									},
								},
							},
							&grammar.MDTokenRule{TokenType: "blip_token"},
						},
					},
					IsRoot: true,
				},
			},
			[]MDToken{
				mdTestToken{"bloop_token"},
				mdTestToken{"bar_token"},
				mdTestToken{"blip_token"},
			},
			&MDProductRuleInstance{
				Rule: &grammar.MDProductRule{
					Terms: []grammar.MDGrammarRule{
						&grammar.MDUnionRule{
							Terms: []grammar.MDGrammarRule{
								&grammar.MDTokenRule{TokenType: "bloop_token"},
								&grammar.MDProductRule{
									Terms: []grammar.MDGrammarRule{
										&grammar.MDTokenRule{TokenType: "bloop_token"},
										&grammar.MDTokenRule{TokenType: "bar_token"},
									},
								},
							},
						},
						&grammar.MDTokenRule{TokenType: "blip_token"},
					},
				},
				Terms: []MDGrammarRuleInstance{
					&MDUnionRuleInstance{
						Rule: &grammar.MDUnionRule{
							Terms: []grammar.MDGrammarRule{
								&grammar.MDTokenRule{TokenType: "bloop_token"},
								&grammar.MDProductRule{
									Terms: []grammar.MDGrammarRule{
										&grammar.MDTokenRule{TokenType: "bloop_token"},
										&grammar.MDTokenRule{TokenType: "bar_token"},
									},
								},
							},
						},
						MatchingTermIndex: 1,
						MatchingTerm: &MDProductRuleInstance{
							Rule: &grammar.MDProductRule{
								Terms: []grammar.MDGrammarRule{
									&grammar.MDTokenRule{TokenType: "bloop_token"},
									&grammar.MDTokenRule{TokenType: "bar_token"},
								},
							},
							Terms: []MDGrammarRuleInstance{
								&MDTokenRuleInstance{
									Rule:       &grammar.MDTokenRule{TokenType: "bloop_token"},
									TokenType:  "bloop_token",
									TokenIndex: 0,
								},
								&MDTokenRuleInstance{
									Rule:       &grammar.MDTokenRule{TokenType: "bar_token"},
									TokenType:  "bar_token",
									TokenIndex: 1,
								},
							},
							TokenIndex: 0,
						},
						TokenIndex: 0,
					},
					&MDTokenRuleInstance{
						Rule:       &grammar.MDTokenRule{TokenType: "blip_token"},
						TokenType:  "blip_token",
						TokenIndex: 2,
					},
				},
				TokenIndex: 0,
			},
			nil,
		},
		{
			"union-rule-backtrack-partial",
			map[string]grammar.MDGrammarRuleDef{
				"FOO": {
					Params: []string{},
					Rule: &grammar.MDUnionRule{
						Terms: []grammar.MDGrammarRule{
							&grammar.MDTokenRule{TokenType: "bloop_token"},
							&grammar.MDProductRule{
								Terms: []grammar.MDGrammarRule{
									&grammar.MDTokenRule{TokenType: "bloop_token"},
									&grammar.MDTokenRule{TokenType: "blam_token"},
								},
							},
						},
					},
					IsRoot: true,
				},
			},
			[]MDToken{
				mdTestToken{"bloop_token"},
				mdTestToken{"blam_token"},
			},
			&MDUnionRuleInstance{
				Rule: &grammar.MDUnionRule{
					Terms: []grammar.MDGrammarRule{
						&grammar.MDTokenRule{TokenType: "bloop_token"},
						&grammar.MDProductRule{
							Terms: []grammar.MDGrammarRule{
								&grammar.MDTokenRule{TokenType: "bloop_token"},
								&grammar.MDTokenRule{TokenType: "blam_token"},
							},
						},
					},
				},
				MatchingTermIndex: 1,
				MatchingTerm: &MDProductRuleInstance{
					Rule: &grammar.MDProductRule{
						Terms: []grammar.MDGrammarRule{
							&grammar.MDTokenRule{TokenType: "bloop_token"},
							&grammar.MDTokenRule{TokenType: "blam_token"},
						},
					},
					Terms: []MDGrammarRuleInstance{
						&MDTokenRuleInstance{
							Rule:       &grammar.MDTokenRule{TokenType: "bloop_token"},
							TokenType:  "bloop_token",
							TokenIndex: 0,
						},
						&MDTokenRuleInstance{
							Rule:       &grammar.MDTokenRule{TokenType: "blam_token"},
							TokenType:  "blam_token",
							TokenIndex: 1,
						},
					},
					TokenIndex: 0,
				},
				TokenIndex: 0,
			},
			nil,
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
