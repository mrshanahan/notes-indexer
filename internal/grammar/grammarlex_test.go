package grammar

import (
	"fmt"
	"reflect"
	"testing"
)

func TestTokenize(t *testing.T) {
	tests := []struct {
		name           string
		rule           string
		expectedTokens []mdGrammarRuleToken
		expectedError  error
	}{
		{
			"just-token-name",
			"some_token_123",
			[]mdGrammarRuleToken{token("some_token_123")},
			nil,
		},
		{
			"just-rule-name",
			"SOME_RULE_123",
			[]mdGrammarRuleToken{rule("SOME_RULE_123")},
			nil,
		},
		{
			"rule-and-token",
			"SOME_RULE some_token",
			[]mdGrammarRuleToken{rule("SOME_RULE"), token("some_token")},
			nil,
		},
		{
			"err-mixed-case",
			"SOME_rule",
			[]mdGrammarRuleToken{},
			fmt.Errorf("could not process rest of rule string: SOME_rule"),
		},
		{
			"err-dashes-token",
			"some-rule",
			[]mdGrammarRuleToken{},
			fmt.Errorf("could not process rest of rule string: some-rule"),
		},
		{
			"err-dashes-rule",
			"SOME-RULE",
			[]mdGrammarRuleToken{},
			fmt.Errorf("could not process rest of rule string: SOME-RULE"),
		},
		{
			"err-no-alpha-token-rule",
			"123_456",
			[]mdGrammarRuleToken{},
			fmt.Errorf("token/rule name does not contain alpha character: 123_456"),
		},
		{
			"err-returns-partial",
			"SOME_RULE blah-blah some_token",
			[]mdGrammarRuleToken{rule("SOME_RULE")},
			fmt.Errorf("could not process rest of rule string: blah-blah some_token"),
		},
		{
			"zero-or-more-tokens",
			"some_token*",
			[]mdGrammarRuleToken{token("some_token"), zeroOrMore()},
			nil,
		},
		{
			"one-or-more-tokens",
			"some_token+",
			[]mdGrammarRuleToken{token("some_token"), oneOrMore()},
			nil,
		},
		{
			"at-most-one-token",
			"some_token?",
			[]mdGrammarRuleToken{token("some_token"), atMostOne()},
			nil,
		},
		{
			"or-tokens",
			"some_token | another_token",
			[]mdGrammarRuleToken{token("some_token"), or(), token("another_token")},
			nil,
		},
		{
			"combined",
			"some_token another_token | (THIS_RULE THAT_RULE)+ | some_token? ANOTHER_RULE*",
			[]mdGrammarRuleToken{
				token("some_token"),
				token("another_token"),
				or(),
				oparen(),
				rule("THIS_RULE"),
				rule("THAT_RULE"),
				cparen(),
				oneOrMore(),
				or(),
				token("some_token"),
				atMostOne(),
				rule("ANOTHER_RULE"),
				zeroOrMore(),
			},
			nil,
		},
		{
			"comment-entire-line",
			"# This is a comment!",
			[]mdGrammarRuleToken{},
			nil,
		},
		{
			"comment-partial-line",
			"some_token | ANOTHER_RULE # this_is_a_comment",
			[]mdGrammarRuleToken{token("some_token"), or(), rule("ANOTHER_RULE")},
			nil,
		},
		{
			"valid-rule-definition",
			"ANOTHER_RULE:",
			[]mdGrammarRuleToken{rule("ANOTHER_RULE"), colon()},
			nil,
		},
		{
			"rule-definition-token", // This will be an error during parsing, but is fine for tokenization.
			"another_rule:",
			[]mdGrammarRuleToken{token("another_rule"), colon()},
			nil,
		},
		{
			"rule-definition-middle-of-line", // This will be an error during parsing, but is fine for tokenization.
			"RULE_NAME ANOTHER_RULE: token_name",
			[]mdGrammarRuleToken{rule("RULE_NAME"), rule("ANOTHER_RULE"), colon(), token("token_name")},
			nil,
		},
		{
			"rule-definition-no-following-space", // This will be an error during parsing, but is fine for tokenization.
			"ANOTHER_RULE:token_name",
			[]mdGrammarRuleToken{rule("ANOTHER_RULE"), colon(), token("token_name")},
			nil,
		},
		{
			"capture-ref",
			"<ref>:this is a test",
			[]mdGrammarRuleToken{obracket(), token("ref"), cbracket(), colon(), token("this"), token("is"), token("a"), token("test")},
			nil,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(s *testing.T) {
			actualTokens, actualError := tokenize(test.rule)
			if !reflect.DeepEqual(test.expectedTokens, actualTokens) {
				s.Errorf("token mismatch: expected %v, got %v", test.expectedTokens, actualTokens)
			}
			if (actualError != nil && test.expectedError != nil && test.expectedError.Error() != actualError.Error()) ||
				((actualError == nil || test.expectedError == nil) && test.expectedError != actualError) {
				s.Errorf("error mismatch: expected %v, got %v", test.expectedError, actualError)
			}
		})
	}
}

func token(name string) mdGrammarRuleToken { return &mdGrammarRuleTokenName{name} }

func rule(name string) mdGrammarRuleToken { return &mdGrammarRuleRuleName{name} }

func zeroOrMore() mdGrammarRuleToken { return &mdGrammarRuleZeroOrMore{} }

func oneOrMore() mdGrammarRuleToken { return &mdGrammarRuleOneOrMore{} }

func atMostOne() mdGrammarRuleToken { return &mdGrammarRuleAtMostOne{} }

func oparen() mdGrammarRuleToken { return &mdGrammarRuleOpenParen{} }

func cparen() mdGrammarRuleToken { return &mdGrammarRuleCloseParen{} }

func or() mdGrammarRuleToken { return &mdGrammarRuleOr{} }

func obracket() mdGrammarRuleToken { return &mdGrammarRuleOpenBracket{} }

func cbracket() mdGrammarRuleToken { return &mdGrammarRuleCloseBracket{} }

func colon() mdGrammarRuleToken { return &mdGrammarRuleColon{} }
