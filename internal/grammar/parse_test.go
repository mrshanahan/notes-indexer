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
					true,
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
					true,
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
					true,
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
					true,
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
					true,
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
					true,
				),
			},
			nil,
		},
		{
			"multiple-rules-newline",
			"TEST1: token1 token2\nTEST2: RULE1*",
			map[string]MDGrammarRuleDef{
				"TEST1": ruleDef(prodRule(tokenRule("token1"), tokenRule("token2")), true),
				"TEST2": ruleDef(zeroPlusRule(refRule("RULE1")), false),
			},
			nil,
		},
		{
			"multiple-rules-oneline",
			"TEST1: token1 token2 TEST2: RULE1*",
			map[string]MDGrammarRuleDef{
				"TEST1": ruleDef(prodRule(tokenRule("token1"), tokenRule("token2")), true),
				"TEST2": ruleDef(zeroPlusRule(refRule("RULE1")), false),
			},
			nil,
		},
		{
			"group-defs-refs",
			"TEST1: (<GRP>:token1 token2) 'a' <GRP>*",
			map[string]MDGrammarRuleDef{
				"TEST1": ruleDef(
					prodRule(
						&MDGroupDefinitionRule{
							"GRP",
							prodRule(tokenRule("token1"), tokenRule("token2")),
							nil,
						},
						literalRule("a"),
						zeroPlusRule(&MDGroupReferenceRule{"GRP", nil}),
					),
					true,
				),
			},
			nil,
		},
		{
			"func-rule",
			"TEST1: FUNC1(1, len(<WS>))",
			map[string]MDGrammarRuleDef{
				"TEST1": ruleDef(
					&MDFuncRefRule{
						"FUNC1",
						[]MDGrammarValue{
							&MDNumberLiteralValue{1},
							&MDFunctionCallValue{
								"len",
								[]MDGrammarValue{
									&MDGroupRefValue{"WS"},
								},
							},
						},
						nil,
					},
					true,
				),
			},
			nil,
		},
		{
			"func-rule-indeterminate",
			"TEST1: FUNC1 ('a')",
			map[string]MDGrammarRuleDef{
				"TEST1": ruleDef(
					&MDIndeterminateRule{
						INDETERMINATE_FUNC_REF_OR_SUBGROUP,
						[]MDGrammarRule{
							&MDFuncRefRule{
								"FUNC1",
								[]MDGrammarValue{
									&MDCharLiteralValue{"a"},
								},
								nil,
							},
							refRule("FUNC1"),
							&MDLiteralRule{"a", nil},
						},
						nil,
					},
					true,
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
				"TEST1": ruleDef(refRule("RULE1"), true),
			},
			nil,
		},
		// TODO: ensure all major components are tested at EOF/end of rule
		// TODO: error cases
	}

	for _, test := range tests {
		t.Run(test.name, func(s *testing.T) {
			// Literal definition doesn't have explicit parent backlinks setup,
			// so we have to do that here
			for _, ruleDef := range test.expectedOutput {
				ruleDef.Rule.SetParent(nil)
			}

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

func ruleDef(rule MDGrammarRule, isRoot bool) MDGrammarRuleDef {
	return MDGrammarRuleDef{
		[]string{},
		rule,
		isRoot,
	}
}

func funcRuleDef(args []string, rule MDGrammarRule) MDGrammarRuleDef {
	return MDGrammarRuleDef{
		args,
		rule,
		false,
	}
}

func unionRule(rules ...MDGrammarRule) MDGrammarRule {
	return &MDUnionRule{rules, nil}
}

func prodRule(rules ...MDGrammarRule) MDGrammarRule {
	return &MDProductRule{rules, nil}
}

func refRule(name string) MDGrammarRule {
	return &MDRefRule{name, nil}
}

func tokenRule(name string) MDGrammarRule {
	return &MDTokenRule{name, nil}
}

func zeroPlusRule(rule MDGrammarRule) MDGrammarRule {
	return &MDZeroPlusRule{rule, nil}
}

func onePlusRule(rule MDGrammarRule) MDGrammarRule {
	return &MDOnePlusRule{rule, nil}
}

func atMostOneRule(rule MDGrammarRule) MDGrammarRule {
	return &MDAtMostOneRule{rule, nil}
}

func customRepeatRule(rule MDGrammarRule, from, to int) MDGrammarRule {
	return &MDCustomRepeatRule{rule, from, to, nil}
}

func literalRule(value string) MDGrammarRule {
	return &MDLiteralRule{value, nil}
}
