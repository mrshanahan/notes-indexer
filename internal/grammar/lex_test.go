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
			[]mdGrammarRuleToken{token("some_token_123", 0, 0, len("some_token_123"))},
			nil,
		},
		{
			"just-rule-name",
			"SOME_RULE_123",
			[]mdGrammarRuleToken{rule("SOME_RULE_123", 0, 0, len("SOME_RULE_123"))},
			nil,
		},
		{
			"rule-and-token",
			"SOME_RULE some_token",
			[]mdGrammarRuleToken{
				rule("SOME_RULE", 0, 0, len("SOME_RULE")),
				token("some_token", 0, len("SOME_RULE "), len("SOME_RULE some_token"))},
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
			[]mdGrammarRuleToken{number(123, 0, 0, 3)},
			fmt.Errorf("could not process rest of rule string: _456"),
		},
		{
			"err-returns-partial",
			"SOME_RULE blah-blah some_token",
			[]mdGrammarRuleToken{rule("SOME_RULE", 0, 0, len("SOME_RULE"))},
			fmt.Errorf("could not process rest of rule string: blah-blah some_token"),
		},
		{
			"zero-or-more-tokens",
			"some_token*",
			[]mdGrammarRuleToken{token("some_token", 0, 0, len("some_token")), zeroOrMore(0, len("some_token"))},
			nil,
		},
		{
			"one-or-more-tokens",
			"some_token+",
			[]mdGrammarRuleToken{token("some_token", 0, 0, len("some_token")), oneOrMore(0, len("some_token"))},
			nil,
		},
		{
			"at-most-one-token",
			"some_token?",
			[]mdGrammarRuleToken{token("some_token", 0, 0, len("some_token")), atMostOne(0, len("some_token"))},
			nil,
		},
		{
			"or-tokens",
			"some_token | another_token",
			[]mdGrammarRuleToken{
				token("some_token", 0, 0, len("some_token")),
				or(0, len("some_token ")),
				token("another_token", 0, len("some_token | "), len("some_token | another_token")),
			},
			nil,
		},
		{
			"combined",
			"some_token another_token | (THIS_RULE THAT_RULE)+ | some_token? ANOTHER_RULE*",
			[]mdGrammarRuleToken{
				token("some_token",
					0, 0, len("some_token")),
				token("another_token",
					0, len("some_token "), len("some_token another_token")),
				or(
					0, len("some_token another_token ")),
				oparen(
					0, len("some_token another_token | ")),
				rule("THIS_RULE",
					0, len("some_token another_token | ("), len("some_token another_token | (THIS_RULE")),
				rule("THAT_RULE",
					0, len("some_token another_token | (THIS_RULE "), len("some_token another_token | (THIS_RULE THAT_RULE")),
				cparen(
					0, len("some_token another_token | (THIS_RULE THAT_RULE")),
				oneOrMore(
					0, len("some_token another_token | (THIS_RULE THAT_RULE)")),
				or(
					0, len("some_token another_token | (THIS_RULE THAT_RULE)+ ")),
				token("some_token",
					0, len("some_token another_token | (THIS_RULE THAT_RULE)+ | "), len("some_token another_token | (THIS_RULE THAT_RULE)+ | some_token")),
				atMostOne(
					0, len("some_token another_token | (THIS_RULE THAT_RULE)+ | some_token")),
				rule("ANOTHER_RULE",
					0, len("some_token another_token | (THIS_RULE THAT_RULE)+ | some_token? "), len("some_token another_token | (THIS_RULE THAT_RULE)+ | some_token? ANOTHER_RULE")),
				zeroOrMore(
					0, len("some_token another_token | (THIS_RULE THAT_RULE)+ | some_token? ANOTHER_RULE")),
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
			[]mdGrammarRuleToken{
				token("some_token", 0, 0, len("some_token")),
				or(0, len("some_token ")),
				rule("ANOTHER_RULE", 0, len("some_token | "), len("some_token | ANOTHER_RULE")),
			},
			nil,
		},
		{
			"valid-rule-definition",
			"ANOTHER_RULE:",
			[]mdGrammarRuleToken{rule("ANOTHER_RULE", 0, 0, len("ANOTHER_RULE")), colon(0, len("ANOTHER_RULE"))},
			nil,
		},
		{
			"rule-definition-token", // This will be an error during parsing, but is fine for tokenization.
			"another_rule:",
			[]mdGrammarRuleToken{token("another_rule", 0, 0, len("another_rule")), colon(0, len("another_rule"))},
			nil,
		},
		{
			"rule-definition-middle-of-line", // This will be an error during parsing, but is fine for tokenization.
			"RULE_NAME ANOTHER_RULE: token_name",
			[]mdGrammarRuleToken{
				rule("RULE_NAME", 0, 0, len("RULE_NAME")),
				rule("ANOTHER_RULE", 0, len("RULE_NAME "), len("RULE_NAME ANOTHER_RULE")),
				colon(0, len("RULE_NAME ANOTHER_RULE")),
				token("token_name", 0, len("RULE_NAME ANOTHER_RULE: "), len("RULE_NAME ANOTHER_RULE: token_name")),
			},
			nil,
		},
		{
			"rule-definition-no-following-space", // This will be an error during parsing, but is fine for tokenization.
			"ANOTHER_RULE:token_name",
			[]mdGrammarRuleToken{
				rule("ANOTHER_RULE", 0, 0, len("ANOTHER_RULE")),
				colon(0, len("ANOTHER_RULE")),
				token("token_name", 0, len("ANOTHER_RULE:"), len("ANOTHER_RULE:token_name")),
			},
			nil,
		},
		{
			"capture-ref",
			"<ref>:this is a test",
			[]mdGrammarRuleToken{
				obracket(0, 0),
				token("ref", 0, len("<"), len("<ref")),
				cbracket(0, len("<ref")),
				colon(0, len("<ref>")),
				token("this", 0, len("<ref>:"), len("<ref>:this")),
				token("is", 0, len("<ref>:this "), len("<ref>:this is")),
				token("a", 0, len("<ref>:this is "), len("<ref>:this is a")),
				token("test", 0, len("<ref>:this is a "), len("<ref>:this is a test")),
			},
			nil,
		},
		{
			"rule-function-def",
			"SOME_FUNC(n, m):",
			[]mdGrammarRuleToken{
				rule("SOME_FUNC", 0, 0, len("SOME_FUNC")),
				oparen(0, len("SOME_FUNC")),
				token("n", 0, len("SOME_FUNC("), len("SOME_FUNC(n")),
				comma(0, len("SOME_FUNC(n")),
				token("m", 0, len("SOME_FUNC(n, "), len("SOME_FUNC(n, m")),
				cparen(0, len("SOME_FUNC(n, m")),
				colon(0, len("SOME_FUNC(n, m)")),
			},
			nil,
		},
		{
			"rule-function-invoke",
			"some_token SOME_FUNC(n, m)",
			[]mdGrammarRuleToken{
				token("some_token", 0, 0, len("some_token")),
				rule("SOME_FUNC", 0, len("some_token "), len("some_token SOME_FUNC")),
				oparen(0, len("some_token SOME_FUNC")),
				token("n", 0, len("some_token SOME_FUNC("), len("some_token SOME_FUNC(n")),
				comma(0, len("some_token SOME_FUNC(n")),
				token("m", 0, len("some_token SOME_FUNC(n, "), len("some_token SOME_FUNC(n, m")),
				cparen(0, len("some_token SOME_FUNC(n, m")),
			},
			nil,
		},
		{
			"multiple-tokens-braces",
			"some_token{1,3}",
			[]mdGrammarRuleToken{
				token("some_token", 0, 0, len("some_token")),
				obrace(0, len("some_token")),
				number(1, 0, len("some_token{"), len("some_token{1")),
				comma(0, len("some_token{1")),
				number(3, 0, len("some_token{1,"), len("some_token{1,3")),
				cbrace(0, len("some_token{1,3")),
			},
			nil,
		},
		{
			"literal-number",
			"some_token 123 another_token",
			[]mdGrammarRuleToken{
				token("some_token", 0, 0, len("some_token")),
				number(123, 0, len("some_token "), len("some_token 123")),
				token("another_token", 0, len("some_token 123 "), len("some_token 123 another_token")),
			},
			nil,
		},
		{
			"zero-prefix-literal-number",
			"some_token 0123 another_token",
			[]mdGrammarRuleToken{
				token("some_token", 0, 0, len("some_token")),
				number(123, 0, len("some_token "), len("some_token 0123")),
				token("another_token", 0, len("some_token 0123 "), len("some_token 0123 another_token")),
			},
			nil,
		},
		{
			"literal-number-in-context",
			"some_token SOME_FUNC(n, plus(n, 1))",
			[]mdGrammarRuleToken{
				token("some_token", 0, 0, len("some_token")),
				rule("SOME_FUNC", 0, len("some_token "), len("some_token SOME_FUNC")),
				oparen(0, len("some_token SOME_FUNC")),
				token("n", 0, len("some_token SOME_FUNC("), len("some_token SOME_FUNC(n")),
				comma(0, len("some_token SOME_FUNC(n")),
				token("plus", 0, len("some_token SOME_FUNC(n, "), len("some_token SOME_FUNC(n, plus")),
				oparen(0, len("some_token SOME_FUNC(n, plus")),
				token("n", 0, len("some_token SOME_FUNC(n, plus("), len("some_token SOME_FUNC(n, plus(n")),
				comma(0, len("some_token SOME_FUNC(n, plus(n")),
				number(1, 0, len("some_token SOME_FUNC(n, plus(n, "), len("some_token SOME_FUNC(n, plus(n, 1")),
				cparen(0, len("some_token SOME_FUNC(n, plus(n, 1")),
				cparen(0, len("some_token SOME_FUNC(n, plus(n, 1)")),
			},
			nil,
		},
		{
			"char-literal",
			"SOME_RULE '\\'? another_token",
			[]mdGrammarRuleToken{
				rule("SOME_RULE", 0, 0, len("SOME_RULE")),
				char("\\", 0, len("SOME_RULE "), len("SOME_RULE '\\'")),
				atMostOne(0, len("SOME_RULE '\\'")),
				token("another_token", 0, len("SOME_RULE '\\'? "), len("SOME_RULE '\\'? another_token")),
			},
			nil,
		},
		{
			"squot-char-literal",
			"SOME_RULE '''? another_token",
			[]mdGrammarRuleToken{
				rule("SOME_RULE", 0, 0, len("SOME_RULE")),
				char("'", 0, len("SOME_RULE "), len("SOME_RULE '''")),
				atMostOne(0, len("SOME_RULE '''")),
				token("another_token", 0, len("SOME_RULE '''? "), len("SOME_RULE '''? another_token")),
			},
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
			[]mdGrammarRuleToken{rule("SOME_RULE", 0, 0, len("SOME_RULE"))},
			fmt.Errorf("could not process rest of rule string: 'abc'? another_token"),
		},
		{
			"newline",
			"SOME_RULE\nANOTHER_RULE\ntoken",
			[]mdGrammarRuleToken{
				rule("SOME_RULE", 0, 0, len("SOME_RULE")),
				rule("ANOTHER_RULE", 1, len("SOME_RULE\n"), len("SOME_RULE\nANOTHER_RULE")),
				token("token", 2, len("SOME_RULE\nANOTHER_RULE\n"), len("SOME_RULE\nANOTHER_RULE\ntoken")),
			},
			nil,
		},
		{
			"newline-multiple",
			"\nSOME_RULE\n\nANOTHER_RULE\n\n\ntoken\n",
			[]mdGrammarRuleToken{
				rule("SOME_RULE", 1, len("\n"), len("\nSOME_RULE")),
				rule("ANOTHER_RULE", 3, len("\nSOME_RULE\n\n"), len("\nSOME_RULE\n\nANOTHER_RULE")),
				token("token", 6, len("\nSOME_RULE\n\nANOTHER_RULE\n\n\n"), len("\nSOME_RULE\n\nANOTHER_RULE\n\n\ntoken")),
			},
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

func token(name string, line, from, to int) mdGrammarRuleToken {
	return &mdGrammarRuleTokenName{name, []int{line, from, to}}
}

func rule(name string, line, from, to int) mdGrammarRuleToken {
	return &mdGrammarRuleRuleName{name, []int{line, from, to}}
}

func zeroOrMore(line, idx int) mdGrammarRuleToken {
	return &mdGrammarRuleSpecialChar{RULE_TOKEN_ZEROPLUS, []int{line, idx, idx + 1}}
}

func oneOrMore(line, idx int) mdGrammarRuleToken {
	return &mdGrammarRuleSpecialChar{RULE_TOKEN_ONEPLUS, []int{line, idx, idx + 1}}
}

func atMostOne(line, idx int) mdGrammarRuleToken {
	return &mdGrammarRuleSpecialChar{RULE_TOKEN_ATMOSTONE, []int{line, idx, idx + 1}}
}

func oparen(line, idx int) mdGrammarRuleToken {
	return &mdGrammarRuleSpecialChar{RULE_TOKEN_OPEN_PAREN, []int{line, idx, idx + 1}}
}

func cparen(line, idx int) mdGrammarRuleToken {
	return &mdGrammarRuleSpecialChar{RULE_TOKEN_CLOSE_PAREN, []int{line, idx, idx + 1}}
}

func or(line, idx int) mdGrammarRuleToken {
	return &mdGrammarRuleSpecialChar{RULE_TOKEN_OR, []int{line, idx, idx + 1}}
}

func obracket(line, idx int) mdGrammarRuleToken {
	return &mdGrammarRuleSpecialChar{RULE_TOKEN_OPEN_BRACKET, []int{line, idx, idx + 1}}
}

func cbracket(line, idx int) mdGrammarRuleToken {
	return &mdGrammarRuleSpecialChar{RULE_TOKEN_CLOSE_BRACKET, []int{line, idx, idx + 1}}
}

func obrace(line, idx int) mdGrammarRuleToken {
	return &mdGrammarRuleSpecialChar{RULE_TOKEN_OPEN_BRACE, []int{line, idx, idx + 1}}
}

func cbrace(line, idx int) mdGrammarRuleToken {
	return &mdGrammarRuleSpecialChar{RULE_TOKEN_CLOSE_BRACE, []int{line, idx, idx + 1}}
}

func colon(line, idx int) mdGrammarRuleToken {
	return &mdGrammarRuleSpecialChar{RULE_TOKEN_COLON, []int{line, idx, idx + 1}}
}

func comma(line, idx int) mdGrammarRuleToken {
	return &mdGrammarRuleSpecialChar{RULE_TOKEN_COMMA, []int{line, idx, idx + 1}}
}

func number(x int, line, from, to int) mdGrammarRuleToken {
	return &mdGrammarRuleNumberLiteral{x, []int{line, from, to}}
}

func char(x string, line, from, to int) mdGrammarRuleToken {
	return &mdGrammarRuleCharLiteral{x, []int{line, from, to}}
}
