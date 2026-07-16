package parser

import (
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
	defaultRules := map[string]grammar.MDGrammarRuleDef{
		"FOO": {
			Params: []string{},
			Rule: &grammar.MDProductRule{
				Terms: []grammar.MDGrammarRule{
					&grammar.MDTokenRule{TokenType: "bloop_token"},
					&grammar.MDOnePlusRule{
						Term: &grammar.MDRefRule{Name: "BAR"},
					},
				},
			},
			IsRoot: true,
		},
		"BAR": {
			Params: []string{},
			Rule: &grammar.MDUnionRule{
				Terms: []grammar.MDGrammarRule{
					&grammar.MDTokenRule{TokenType: "glorp_token"},
					&grammar.MDAtMostOneRule{
						Term: &grammar.MDTokenRule{TokenType: "plorp_token"},
					},
				},
			},
			IsRoot: false,
		},
	}
	tests := []struct {
		name           string
		rules          map[string]grammar.MDGrammarRuleDef
		tokens         []MDToken
		expectedOutput MDGrammarRuleInstance
		expectedError  error
	}{
		{
			"default",
			defaultRules,
			[]MDToken{
				mdTestToken{"bloop_token"},
				mdTestToken{"glorp_token"},
			},
			nil,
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
