package grammar

import (
	"errors"
	"fmt"
	"reflect"
	"testing"
)

func TestParseGrammarRule(t *testing.T) {
	tests := []struct {
		name           string
		input          string
		expectedOutput map[string]MDGrammarRuleDef
		expectedError  error
	}{
		{
			"simple-definition",
			"TEST: token1? token2",
			map[string]MDGrammarRuleDef{
				"TEST": ruleDef(
					prodRule(
						atMostOneRule(tokenRule("token1")),
						tokenRule("token2"),
					),
				),
			},
			nil,
		},
		{
			"mixed-rule-token",
			"TEST: RULE1 token1 RULE2 token2",
			map[string]MDGrammarRuleDef{
				"TEST": ruleDef(
					prodRule(
						refRule("RULE1"),
						tokenRule("token1"),
						refRule("RULE2"),
						tokenRule("token2"),
					),
				),
			},
			nil,
		},
		{
			"union-then-prod-subclauses",
			"TEST: RULE1 | token1 | RULE2 token2",
			map[string]MDGrammarRuleDef{
				"TEST": ruleDef(
					unionRule(
						refRule("RULE1"),
						tokenRule("token1"),
						prodRule(
							refRule("RULE2"),
							tokenRule("token2"),
						),
					),
				),
			},
			nil,
		},
		{
			"paren-subclauses",
			"TEST: (RULE1 | token1) (RULE2 | token2) | token3",
			map[string]MDGrammarRuleDef{
				"TEST": ruleDef(
					unionRule(
						prodRule(
							unionRule(refRule("RULE1"), tokenRule("token1")),
							unionRule(refRule("RULE2"), tokenRule("token2")),
						),
						tokenRule("token3"),
					),
				),
			},
			nil,
		},
		{
			"paren-nested-subclauses",
			"TEST: (RULE1 (token1 | token2) (token3 token4))",
			map[string]MDGrammarRuleDef{
				"TEST": ruleDef(
					prodRule(
						refRule("RULE1"),
						unionRule(tokenRule("token1"), tokenRule("token2")),
						prodRule(tokenRule("token3"), tokenRule("token4")),
					),
				),
			},
			nil,
		},
		{
			"term-modifiers",
			"TEST: (RULE1 RULE2)* (token1 | token2)? | 'a'+ | token3{3,4}",
			map[string]MDGrammarRuleDef{
				"TEST": ruleDef(
					unionRule(
						prodRule(
							zeroPlusRule(prodRule(refRule("RULE1"), refRule("RULE2"))),
							atMostOneRule(unionRule(tokenRule("token1"), tokenRule("token2"))),
						),
						onePlusRule(literalRule("a")),
						customRepeatRule(tokenRule("token3"), 3, 4),
					),
				),
			},
			nil,
		},
		{
			"multiple-rules-newline",
			"TEST1: token1 token2\nTEST2: RULE1*",
			map[string]MDGrammarRuleDef{
				"TEST1": ruleDef(prodRule(tokenRule("token1"), tokenRule("token2"))),
				"TEST2": ruleDef(zeroPlusRule(refRule("RULE1"))),
			},
			nil,
		},
		{
			"multiple-rules-oneline",
			"TEST1: token1 token2 TEST2: RULE1*",
			map[string]MDGrammarRuleDef{
				"TEST1": ruleDef(prodRule(tokenRule("token1"), tokenRule("token2"))),
				"TEST2": ruleDef(zeroPlusRule(refRule("RULE1"))),
			},
			nil,
		},
		{
			"group-defs-refs",
			"TEST1: (<GRP>:token1 token2) 'a' <GRP>*",
			map[string]MDGrammarRuleDef{
				"TEST1": ruleDef(
					prodRule(
						&mdGroupDefinitionRule{
							"GRP",
							prodRule(tokenRule("token1"), tokenRule("token2")),
						},
						literalRule("a"),
						zeroPlusRule(&mdGroupReferenceRule{"GRP"}),
					),
				),
			},
			nil,
		},
		{
			"func-rule",
			"TEST1: FUNC1(1, len(<WS>))",
			map[string]MDGrammarRuleDef{
				"TEST1": ruleDef(
					&mdFuncRefRule{
						"FUNC1",
						[]mdGrammarValue{
							&mdNumberLiteralValue{1},
							&mdFunctionCallValue{
								"len",
								[]mdGrammarValue{
									&mdGroupRefValue{"WS"},
								},
							},
						},
					},
				),
			},
			nil,
		},
		{
			"func-rule-indeterminate",
			"TEST1: FUNC1 ('a')",
			map[string]MDGrammarRuleDef{
				"TEST1": ruleDef(
					&mdIndeterminateRule{
						INDETERMINATE_FUNC_REF_OR_SUBGROUP,
						[]MDGrammarRule{
							&mdFuncRefRule{
								"FUNC1",
								[]mdGrammarValue{
									&mdCharLiteralValue{"a"},
								},
							},
							refRule("FUNC1"),
							&mdLiteralRule{"a"},
						},
					},
				),
			},
			nil,
		},
		{
			"func-rule-definition",
			"TEST1(a, b): a* b+",
			map[string]MDGrammarRuleDef{
				"TEST1": funcRuleDef(
					[]string{"a", "b"},
					prodRule(
						zeroPlusRule(tokenRule("a")),
						onePlusRule(tokenRule("b")),
					),
				),
			},
			nil,
		},
		{
			"func-rule-definition-single-param",
			"TEST1(b): 'a'* b",
			map[string]MDGrammarRuleDef{
				"TEST1": funcRuleDef(
					[]string{"b"},
					prodRule(
						zeroPlusRule(literalRule("a")),
						tokenRule("b"),
					),
				),
			},
			nil,
		},
		{
			"rule-end",
			"TEST1: RULE1",
			map[string]MDGrammarRuleDef{
				"TEST1": ruleDef(refRule("RULE1")),
			},
			nil,
		},
		// TODO: ensure all major components are tested at EOF/end of rule
		// TODO: error cases
	}

	for _, test := range tests {
		t.Run(test.name, func(s *testing.T) {
			actualOutput, actualError := ParseGrammarRules(test.input)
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

	rule, err := ParseGrammarRules(input)
	fmt.Printf("%v\n", rule)
	if err != nil {
		t.Errorf("error from parsing: %v", err)
	} else {
		t.Logf("rule: %v", rule)
	}
}

func ruleDef(rule MDGrammarRule) MDGrammarRuleDef {
	return MDGrammarRuleDef{
		[]string{},
		rule,
	}
}

func funcRuleDef(args []string, rule MDGrammarRule) MDGrammarRuleDef {
	return MDGrammarRuleDef{
		args,
		rule,
	}
}

func unionRule(rules ...MDGrammarRule) MDGrammarRule {
	return &mdUnionRule{rules}
}

func prodRule(rules ...MDGrammarRule) MDGrammarRule {
	return &mdProductRule{rules}
}

func refRule(name string) MDGrammarRule {
	return &mdRefRule{name}
}

func tokenRule(name string) MDGrammarRule {
	return &mdTokenRule{name}
}

func zeroPlusRule(rule MDGrammarRule) MDGrammarRule {
	return &mdZeroPlusRule{rule}
}

func onePlusRule(rule MDGrammarRule) MDGrammarRule {
	return &mdOnePlusRule{rule}
}

func atMostOneRule(rule MDGrammarRule) MDGrammarRule {
	return &mdAtMostOneRule{rule}
}

func customRepeatRule(rule MDGrammarRule, from, to int) MDGrammarRule {
	return &mdCustomRepeatRule{rule, from, to}
}

func literalRule(value string) MDGrammarRule {
	return &mdLiteralRule{value}
}
