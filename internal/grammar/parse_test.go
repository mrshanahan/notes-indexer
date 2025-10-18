package grammar

import (
	"errors"
	"reflect"
	"testing"
)

func TestParseGrammarRule(t *testing.T) {
	tests := []struct {
		name           string
		input          string
		expectedOutput map[string]mdGrammarRule
		expectedError  error
	}{
		{
			"simple-definition",
			"TEST: token1? token2",
			map[string]mdGrammarRule{
				"TEST": prodRule(
					atMostOneRule(tokenRule("token1")),
					tokenRule("token2"),
				),
			},
			nil,
		},
		{
			"mixed-rule-token",
			"TEST: RULE1 token1 RULE2 token2",
			map[string]mdGrammarRule{
				"TEST": prodRule(
					refRule("RULE1"),
					tokenRule("token1"),
					refRule("RULE2"),
					tokenRule("token2"),
				),
			},
			nil,
		},
		{
			"union-then-prod-subclauses",
			"TEST: RULE1 | token1 | RULE2 token2",
			map[string]mdGrammarRule{
				"TEST": unionRule(
					refRule("RULE1"),
					tokenRule("token1"),
					prodRule(
						refRule("RULE2"),
						tokenRule("token2"),
					),
				),
			},
			nil,
		},
		{
			"paren-subclauses",
			"TEST: (RULE1 | token1) (RULE2 | token2) | token3",
			map[string]mdGrammarRule{
				"TEST": unionRule(
					prodRule(
						unionRule(refRule("RULE1"), tokenRule("token1")),
						unionRule(refRule("RULE2"), tokenRule("token2")),
					),
					tokenRule("token3"),
				),
			},
			nil,
		},
		{
			"paren-nested-subclauses",
			"TEST: (RULE1 (token1 | token2) (token3 token4))",
			map[string]mdGrammarRule{
				"TEST": prodRule(
					refRule("RULE1"),
					unionRule(tokenRule("token1"), tokenRule("token2")),
					prodRule(tokenRule("token3"), tokenRule("token4")),
				),
			},
			nil,
		},
		{
			"term-modifiers",
			"TEST: (RULE1 RULE2)* (token1 | token2)? | 'a'+ | token3{3,4}",
			map[string]mdGrammarRule{
				"TEST": unionRule(
					prodRule(
						zeroPlusRule(prodRule(refRule("RULE1"), refRule("RULE2"))),
						atMostOneRule(unionRule(tokenRule("token1"), tokenRule("token2"))),
					),
					onePlusRule(literalRule("a")),
					customRepeatRule(tokenRule("token3"), 3, 4),
				),
			},
			nil,
		},
		{
			"multiple-rules-newline",
			"TEST1: token1 token2\nTEST2: RULE1*",
			map[string]mdGrammarRule{
				"TEST1": prodRule(tokenRule("token1"), tokenRule("token2")),
				"TEST2": zeroPlusRule(refRule("RULE1")),
			},
			nil,
		},
		{
			"multiple-rules-oneline",
			"TEST1: token1 token2 TEST2: RULE1*",
			map[string]mdGrammarRule{
				"TEST1": prodRule(tokenRule("token1"), tokenRule("token2")),
				"TEST2": zeroPlusRule(refRule("RULE1")),
			},
			nil,
		},
		{
			"group-defs-refs",
			"TEST1: (<GRP>:token1 token2) 'a' <GRP>*",
			map[string]mdGrammarRule{
				"TEST1": prodRule(
					&mdGroupDefinitionRule{
						"GRP",
						prodRule(tokenRule("token1"), tokenRule("token2")),
					},
					literalRule("a"),
					zeroPlusRule(&mdGroupReferenceRule{"GRP"}),
				),
			},
			nil,
		},
		// TODO: ensure all major components are tested at EOF/end of rule
		// TODO: error cases
	}

	for _, test := range tests {
		t.Run(test.name, func(s *testing.T) {
			actualOutput, actualError := parseGrammarRules(test.input)
			if !reflect.DeepEqual(test.expectedOutput, actualOutput) {
				s.Errorf("outputs not equal - expected=%v, actual=%v", test.expectedOutput, actualOutput)
			}
			if !errors.Is(actualError, test.expectedError) {
				s.Errorf("errors not equal - expected=%v, actual=%v", test.expectedError, actualError)
			}
		})
	}
}

func TestParseGrammarRule_FullGrammar(t *testing.T) {
	input, err := readGrammar()
	if err != nil {
		t.Fatalf("failed to read grammar: %v", err)
	}

	rule, err := parseGrammarRules(input)
	if err != nil {
		t.Errorf("error from parsing: %v", err)
	} else {
		t.Logf("rule: %v", rule)
	}
}

func unionRule(rules ...mdGrammarRule) mdGrammarRule {
	return &mdUnionRule{rules}
}

func prodRule(rules ...mdGrammarRule) mdGrammarRule {
	return &mdProductRule{rules}
}

func refRule(name string) mdGrammarRule {
	return &mdRefRule{name}
}

func tokenRule(name string) mdGrammarRule {
	return &mdTokenRule{name}
}

func zeroPlusRule(rule mdGrammarRule) mdGrammarRule {
	return &mdZeroPlusRule{rule}
}

func onePlusRule(rule mdGrammarRule) mdGrammarRule {
	return &mdOnePlusRule{rule}
}

func atMostOneRule(rule mdGrammarRule) mdGrammarRule {
	return &mdAtMostOneRule{rule}
}

func customRepeatRule(rule mdGrammarRule, from, to int) mdGrammarRule {
	return &mdCustomRepeatRule{rule, from, to}
}

func literalRule(value string) mdGrammarRule {
	return &mdLiteralRule{value}
}
