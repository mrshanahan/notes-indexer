package grammar

import (
	"fmt"
	"regexp"
	"strconv"
)

type mdGrammarRuleTokenType int

const (
	RULE_TOKEN_NEWLINE mdGrammarRuleTokenType = iota
	RULE_TOKEN_TOKEN_NAME
	RULE_TOKEN_RULE_NAME
	RULE_TOKEN_OPEN_PAREN
	RULE_TOKEN_CLOSE_PAREN
	RULE_TOKEN_ZEROPLUS
	RULE_TOKEN_ONEPLUS
	RULE_TOKEN_ATMOSTONE
	RULE_TOKEN_OR
	RULE_TOKEN_OPEN_BRACKET
	RULE_TOKEN_CLOSE_BRACKET
	RULE_TOKEN_OPEN_BRACE
	RULE_TOKEN_CLOSE_BRACE
	RULE_TOKEN_COLON
	RULE_TOKEN_RULE_DEFINITION
	RULE_TOKEN_COMMENT
	RULE_TOKEN_COMMA
	RULE_TOKEN_NUMBER_LITERAL
	RULE_TOKEN_CHAR_LITERAL
)

type mdGrammarRuleToken interface {
	GetType() mdGrammarRuleTokenType
}

type mdGrammarRuleNewline struct{}

func (t *mdGrammarRuleNewline) GetType() mdGrammarRuleTokenType { return RULE_TOKEN_NEWLINE }

func (t *mdGrammarRuleNewline) String() string { return "NL" }

type mdGrammarRuleTokenName struct {
	Name string
}

func (t *mdGrammarRuleTokenName) GetType() mdGrammarRuleTokenType { return RULE_TOKEN_TOKEN_NAME }

func (t *mdGrammarRuleTokenName) String() string { return fmt.Sprintf("TOKEN(%s)", t.Name) }

type mdGrammarRuleRuleName struct {
	Name string
}

func (t *mdGrammarRuleRuleName) GetType() mdGrammarRuleTokenType { return RULE_TOKEN_RULE_NAME }

func (t *mdGrammarRuleRuleName) String() string { return fmt.Sprintf("RULE(%s)", t.Name) }

type mdGrammarRuleLiteral struct {
	Value string
	Type  mdGrammarRuleTokenType
}

func (t *mdGrammarRuleLiteral) GetType() mdGrammarRuleTokenType { return t.Type }

func (t *mdGrammarRuleLiteral) String() string { return fmt.Sprintf("'%s'", t.Value) }

type mdGrammarRuleOpenParen struct{}

func (t *mdGrammarRuleOpenParen) GetType() mdGrammarRuleTokenType { return RULE_TOKEN_OPEN_PAREN }

func (t *mdGrammarRuleOpenParen) String() string { return "(" }

type mdGrammarRuleCloseParen struct{}

func (t *mdGrammarRuleCloseParen) GetType() mdGrammarRuleTokenType { return RULE_TOKEN_CLOSE_PAREN }

func (t *mdGrammarRuleCloseParen) String() string { return ")" }

type mdGrammarRuleZeroOrMore struct{}

func (t *mdGrammarRuleZeroOrMore) GetType() mdGrammarRuleTokenType { return RULE_TOKEN_ZEROPLUS }

func (t *mdGrammarRuleZeroOrMore) String() string { return "*" }

type mdGrammarRuleOneOrMore struct{}

func (t *mdGrammarRuleOneOrMore) GetType() mdGrammarRuleTokenType { return RULE_TOKEN_ONEPLUS }

func (t *mdGrammarRuleOneOrMore) String() string { return "+" }

type mdGrammarRuleAtMostOne struct{}

func (t *mdGrammarRuleAtMostOne) GetType() mdGrammarRuleTokenType { return RULE_TOKEN_ATMOSTONE }

func (t *mdGrammarRuleAtMostOne) String() string { return "?" }

type mdGrammarRuleOr struct{}

func (t *mdGrammarRuleOr) GetType() mdGrammarRuleTokenType { return RULE_TOKEN_OR }

func (t *mdGrammarRuleOr) String() string { return "|" }

type mdGrammarRuleOpenBracket struct{}

func (t *mdGrammarRuleOpenBracket) GetType() mdGrammarRuleTokenType { return RULE_TOKEN_OPEN_BRACKET }

func (t *mdGrammarRuleOpenBracket) String() string { return "<" }

type mdGrammarRuleCloseBracket struct{}

func (t *mdGrammarRuleCloseBracket) GetType() mdGrammarRuleTokenType { return RULE_TOKEN_CLOSE_BRACKET }

func (t *mdGrammarRuleCloseBracket) String() string { return ">" }

type mdGrammarRuleOpenBrace struct{}

func (t *mdGrammarRuleOpenBrace) GetType() mdGrammarRuleTokenType { return RULE_TOKEN_OPEN_BRACE }

func (t *mdGrammarRuleOpenBrace) String() string { return "{" }

type mdGrammarRuleCloseBrace struct{}

func (t *mdGrammarRuleCloseBrace) GetType() mdGrammarRuleTokenType { return RULE_TOKEN_CLOSE_BRACE }

func (t *mdGrammarRuleCloseBrace) String() string { return "}" }

type mdGrammarRuleColon struct{}

func (t *mdGrammarRuleColon) GetType() mdGrammarRuleTokenType { return RULE_TOKEN_COLON }

func (t *mdGrammarRuleColon) String() string { return ":" }

type mdGrammarRuleComma struct{}

func (t *mdGrammarRuleComma) GetType() mdGrammarRuleTokenType { return RULE_TOKEN_COMMA }

func (t *mdGrammarRuleComma) String() string { return "," }

type mdGrammarRuleNumberLiteral struct {
	Value int
}

func (t *mdGrammarRuleNumberLiteral) GetType() mdGrammarRuleTokenType {
	return RULE_TOKEN_NUMBER_LITERAL
}

func (t *mdGrammarRuleNumberLiteral) String() string { return fmt.Sprintf("NUMBER(%d)", t.Value) }

type mdGrammarRuleCharLiteral struct {
	Value string
}

func (t *mdGrammarRuleCharLiteral) GetType() mdGrammarRuleTokenType {
	return RULE_TOKEN_CHAR_LITERAL
}

func (t *mdGrammarRuleCharLiteral) String() string { return fmt.Sprintf("CHAR(%s)", t.Value) }

var (
	specialChars       string         = "[()+*|?<>:,{}]"
	newlinePatt        *regexp.Regexp = regexp.MustCompile(`^\n\r?`)
	tokenPatt          *regexp.Regexp = regexp.MustCompile(fmt.Sprintf(`^([a-z][a-z0-9_]*)(%s|\s|$)`, specialChars))
	rulePatt           *regexp.Regexp = regexp.MustCompile(fmt.Sprintf(`^([A-Z][A-Z0-9_]*)(%s|\s|$)`, specialChars))
	wsPatt             *regexp.Regexp = regexp.MustCompile(`^\s+`)
	specialCharPatt    *regexp.Regexp = regexp.MustCompile(fmt.Sprintf(`^%s`, specialChars))
	commentPatt        *regexp.Regexp = regexp.MustCompile(`(?m)^#.*$`)
	numericLiteralPatt *regexp.Regexp = regexp.MustCompile("^[0-9]+")
	charLiteralPatt    *regexp.Regexp = regexp.MustCompile(`^'(.)'`)
)

func tokenize(rule string) ([]mdGrammarRuleToken, error) {
	tokens := []mdGrammarRuleToken{}
	cur := rule
	for cur != "" {
		if loc := newlinePatt.FindStringIndex(cur); loc != nil {
			tokens = append(tokens, &mdGrammarRuleNewline{})
			cur = cur[loc[1]:]
		} else if loc := wsPatt.FindStringIndex(cur); loc != nil {
			cur = cur[loc[1]:]
		} else if loc := numericLiteralPatt.FindStringSubmatchIndex(cur); loc != nil {
			valueStr := cur[loc[0]:loc[1]]
			value, err := strconv.ParseUint(valueStr, 10, 32)
			if err != nil {
				return tokens, fmt.Errorf("failed to parse numeric literal: %s (%w)", valueStr, err)
			}
			tokens = append(tokens, &mdGrammarRuleNumberLiteral{int(value)})
			cur = cur[loc[1]:]
		} else if loc := tokenPatt.FindStringSubmatchIndex(cur); loc != nil {
			name := cur[loc[2]:loc[3]]
			tokens = append(tokens, &mdGrammarRuleTokenName{name})
			cur = cur[loc[3]:]
		} else if loc := rulePatt.FindStringSubmatchIndex(cur); loc != nil {
			name := cur[loc[2]:loc[3]]
			tokens = append(tokens, &mdGrammarRuleRuleName{name})
			cur = cur[loc[3]:]
		} else if loc := charLiteralPatt.FindStringSubmatchIndex(cur); loc != nil {
			chr := cur[loc[2]:loc[3]]
			tokens = append(tokens, &mdGrammarRuleCharLiteral{chr})
			cur = cur[loc[1]:]
		} else if specialCharPatt.MatchString(cur) {
			var charToken mdGrammarRuleToken
			switch cur[0] {
			case '(':
				charToken = &mdGrammarRuleOpenParen{}
			case ')':
				charToken = &mdGrammarRuleCloseParen{}
			case '+':
				charToken = &mdGrammarRuleOneOrMore{}
			case '*':
				charToken = &mdGrammarRuleZeroOrMore{}
			case '|':
				charToken = &mdGrammarRuleOr{}
			case '?':
				charToken = &mdGrammarRuleAtMostOne{}
			case '<':
				charToken = &mdGrammarRuleOpenBracket{}
			case '>':
				charToken = &mdGrammarRuleCloseBracket{}
			case ':':
				charToken = &mdGrammarRuleColon{}
			case ',':
				charToken = &mdGrammarRuleComma{}
			case '{':
				charToken = &mdGrammarRuleOpenBrace{}
			case '}':
				charToken = &mdGrammarRuleCloseBrace{}
			default:
				return tokens, fmt.Errorf("unrecognized special character: %c", cur[0])
			}
			tokens = append(tokens, charToken)
			cur = cur[1:]
		} else if loc := commentPatt.FindStringIndex(cur); loc != nil {
			cur = cur[loc[1]:]
		} else {
			return tokens, fmt.Errorf("could not process rest of rule string: %s", cur)
		}
	}

	return tokens, nil
}
