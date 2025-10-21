package grammar

import (
	"fmt"
	"os"
	"path"
	"reflect"
	"runtime"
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
			[]mdGrammarRuleToken{number(123)},
			fmt.Errorf("could not process rest of rule string: _456"),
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
		{
			"rule-function-def",
			"SOME_FUNC(n, m):",
			[]mdGrammarRuleToken{rule("SOME_FUNC"), oparen(), token("n"), comma(), token("m"), cparen(), colon()},
			nil,
		},
		{
			"rule-function-invoke",
			"some_token SOME_FUNC(n, m)",
			[]mdGrammarRuleToken{token("some_token"), rule("SOME_FUNC"), oparen(), token("n"), comma(), token("m"), cparen()},
			nil,
		},
		{
			"multiple-tokens-braces",
			"some_token{1,3}",
			[]mdGrammarRuleToken{token("some_token"), obrace(), number(1), comma(), number(3), cbrace()},
			nil,
		},
		{
			"literal-number",
			"some_token 123 another_token",
			[]mdGrammarRuleToken{token("some_token"), number(123), token("another_token")},
			nil,
		},
		{
			"zero-prefix-literal-number",
			"some_token 0123 another_token",
			[]mdGrammarRuleToken{token("some_token"), number(123), token("another_token")},
			nil,
		},
		{
			"literal-number-in-context",
			"some_token SOME_FUNC(n, plus(n, 1))",
			[]mdGrammarRuleToken{
				token("some_token"),
				rule("SOME_FUNC"),
				oparen(),
				token("n"),
				comma(),
				token("plus"),
				oparen(),
				token("n"),
				comma(),
				number(1),
				cparen(),
				cparen()},
			nil,
		},
		{
			"char-literal",
			"SOME_RULE '\\'? another_token",
			[]mdGrammarRuleToken{rule("SOME_RULE"), char("\\"), atMostOne(), token("another_token")},
			nil,
		},
		{
			"squot-char-literal",
			"SOME_RULE '''? another_token",
			[]mdGrammarRuleToken{rule("SOME_RULE"), char("'"), atMostOne(), token("another_token")},
			nil,
		},
		{
			"err-char-literal-nospace",
			"SOME_RULE' 'another_token",
			[]mdGrammarRuleToken{},
			fmt.Errorf("could not process rest of rule string: SOME_RULE' 'another_token"),
		},
		{
			"err-char-literal-is-string",
			"SOME_RULE 'abc'? another_token",
			[]mdGrammarRuleToken{rule("SOME_RULE")},
			fmt.Errorf("could not process rest of rule string: 'abc'? another_token"),
		},
		{
			"newline",
			"SOME_RULE\nANOTHER_RULE\ntoken",
			[]mdGrammarRuleToken{rule("SOME_RULE"), rule("ANOTHER_RULE"), token("token")},
			nil,
		},
		{
			"newline-multiple",
			"\nSOME_RULE\n\nANOTHER_RULE\n\n\ntoken\n",
			[]mdGrammarRuleToken{rule("SOME_RULE"), rule("ANOTHER_RULE"), token("token")},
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

func TestTokenize_FullGrammar(t *testing.T) {
	input, err := readGrammar()
	if err != nil {
		t.Fatalf("failed to read grammar: %v", err)
	}

	tokens, err := tokenize(input)
	if err != nil {
		t.Errorf("error from tokenization: %v", err)
	} else {
		t.Logf("tokenized: %v", tokens)
	}
}

func readGrammar() (string, error) {
	// Pattern to get filename: https://coderwall.com/p/_fmbug/go-get-path-to-current-file
	_, filename, _, ok := runtime.Caller(1)
	if !ok {
		return "", fmt.Errorf("failed to get caller filename")
	}
	fpath := path.Join(path.Dir(filename), "../../markdown_parsing_grammar_full.txt")
	bytes, err := os.ReadFile(fpath)
	if err != nil {
		return "", err
	}
	return string(bytes), nil
}

func token(name string) mdGrammarRuleToken { return &mdGrammarRuleTokenName{name} }

func rule(name string) mdGrammarRuleToken { return &mdGrammarRuleRuleName{name} }

func zeroOrMore() mdGrammarRuleToken { return &mdGrammarRuleSpecialChar{RULE_TOKEN_ZEROPLUS} }

func oneOrMore() mdGrammarRuleToken { return &mdGrammarRuleSpecialChar{RULE_TOKEN_ONEPLUS} }

func atMostOne() mdGrammarRuleToken { return &mdGrammarRuleSpecialChar{RULE_TOKEN_ATMOSTONE} }

func oparen() mdGrammarRuleToken { return &mdGrammarRuleSpecialChar{RULE_TOKEN_OPEN_PAREN} }

func cparen() mdGrammarRuleToken { return &mdGrammarRuleSpecialChar{RULE_TOKEN_CLOSE_PAREN} }

func or() mdGrammarRuleToken { return &mdGrammarRuleSpecialChar{RULE_TOKEN_OR} }

func obracket() mdGrammarRuleToken { return &mdGrammarRuleSpecialChar{RULE_TOKEN_OPEN_BRACKET} }

func cbracket() mdGrammarRuleToken { return &mdGrammarRuleSpecialChar{RULE_TOKEN_CLOSE_BRACKET} }

func obrace() mdGrammarRuleToken { return &mdGrammarRuleSpecialChar{RULE_TOKEN_OPEN_BRACE} }

func cbrace() mdGrammarRuleToken { return &mdGrammarRuleSpecialChar{RULE_TOKEN_CLOSE_BRACE} }

func colon() mdGrammarRuleToken { return &mdGrammarRuleSpecialChar{RULE_TOKEN_COLON} }

func comma() mdGrammarRuleToken { return &mdGrammarRuleSpecialChar{RULE_TOKEN_COMMA} }

func number(x int) mdGrammarRuleToken { return &mdGrammarRuleNumberLiteral{x} }

func char(x string) mdGrammarRuleToken { return &mdGrammarRuleCharLiteral{x} }
