package grammar

import (
	"fmt"
	"regexp"
	"strconv"
)

type mdGrammarRuleTokenType int

const (
	RULE_TOKEN_TOKEN_NAME mdGrammarRuleTokenType = iota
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
	RULE_TOKEN_COMMA
	RULE_TOKEN_NUMBER_LITERAL
	RULE_TOKEN_CHAR_LITERAL
)

type mdGrammarRuleToken interface {
	GetType() mdGrammarRuleTokenType
	GetSpan() []int
}

type mdGrammarRuleTokenName struct {
	Name string
	Span []int
}

func (t *mdGrammarRuleTokenName) GetType() mdGrammarRuleTokenType { return RULE_TOKEN_TOKEN_NAME }

func (t *mdGrammarRuleTokenName) GetSpan() []int { return t.Span }

func (t *mdGrammarRuleTokenName) String() string { return fmt.Sprintf("TOKEN(%s)%v", t.Name, t.Span) }

type mdGrammarRuleRuleName struct {
	Name string
	Span []int
}

func (t *mdGrammarRuleRuleName) GetType() mdGrammarRuleTokenType { return RULE_TOKEN_RULE_NAME }

func (t *mdGrammarRuleRuleName) GetSpan() []int { return t.Span }

func (t *mdGrammarRuleRuleName) String() string { return fmt.Sprintf("RULE(%s)%v", t.Name, t.Span) }

type mdGrammarRuleSpecialChar struct {
	Type mdGrammarRuleTokenType
	Span []int
}

func (t *mdGrammarRuleSpecialChar) GetType() mdGrammarRuleTokenType { return t.Type }

func (t *mdGrammarRuleSpecialChar) GetSpan() []int { return t.Span }

func (t *mdGrammarRuleSpecialChar) String() string {
	var baseStr string
	switch t.Type {
	case RULE_TOKEN_OPEN_PAREN:
		baseStr = "("
	case RULE_TOKEN_CLOSE_PAREN:
		baseStr = ")"
	case RULE_TOKEN_OPEN_BRACE:
		baseStr = "{"
	case RULE_TOKEN_CLOSE_BRACE:
		baseStr = "}"
	case RULE_TOKEN_OPEN_BRACKET:
		baseStr = "<"
	case RULE_TOKEN_CLOSE_BRACKET:
		baseStr = ">"
	case RULE_TOKEN_COLON:
		baseStr = ":"
	case RULE_TOKEN_COMMA:
		baseStr = ","
	case RULE_TOKEN_ZEROPLUS:
		baseStr = "*"
	case RULE_TOKEN_ONEPLUS:
		baseStr = "+"
	case RULE_TOKEN_ATMOSTONE:
		baseStr = "?"
	case RULE_TOKEN_OR:
		baseStr = "|"
	default:
		baseStr = ""
	}
	return fmt.Sprintf("%s%v", baseStr, t.Span)
}

type mdGrammarRuleNumberLiteral struct {
	Value int
	Span  []int
}

func (t *mdGrammarRuleNumberLiteral) GetType() mdGrammarRuleTokenType {
	return RULE_TOKEN_NUMBER_LITERAL
}

func (t *mdGrammarRuleNumberLiteral) GetSpan() []int { return t.Span }

func (t *mdGrammarRuleNumberLiteral) String() string {
	return fmt.Sprintf("NUMBER(%d)%v", t.Value, t.Span)
}

type mdGrammarRuleCharLiteral struct {
	Value string
	Span  []int
}

func (t *mdGrammarRuleCharLiteral) GetType() mdGrammarRuleTokenType {
	return RULE_TOKEN_CHAR_LITERAL
}

func (t *mdGrammarRuleCharLiteral) GetSpan() []int { return t.Span }

func (t *mdGrammarRuleCharLiteral) String() string { return fmt.Sprintf("CHAR(%s)%v", t.Value, t.Span) }

var (
	specialChars       string         = "[()+*|?<>:,{}]"
	newlinePatt        *regexp.Regexp = regexp.MustCompile(`^(\r\n|\n|\r)`)
	tokenPatt          *regexp.Regexp = regexp.MustCompile(fmt.Sprintf(`^([a-z][a-z0-9_]*)(%s|\s|$)`, specialChars))
	rulePatt           *regexp.Regexp = regexp.MustCompile(fmt.Sprintf(`^([A-Z][A-Z0-9_]*)(%s|\s|$)`, specialChars))
	wsPatt             *regexp.Regexp = regexp.MustCompile(`^\s+`)
	specialCharPatt    *regexp.Regexp = regexp.MustCompile(fmt.Sprintf(`^%s`, specialChars))
	commentPatt        *regexp.Regexp = regexp.MustCompile(`(?m)^#.*$`)
	numericLiteralPatt *regexp.Regexp = regexp.MustCompile("^[0-9]+")
	charLiteralPatt    *regexp.Regexp = regexp.MustCompile(`^'(.)'`)
)

func span(line, idx, relfrom, relto int) []int {
	return []int{line, idx + relfrom, idx + relto}
}

func tokenize(rule string) ([]mdGrammarRuleToken, error) {
	tokens := []mdGrammarRuleToken{}
	cur := rule
	idx := 0
	line := 0
	for cur != "" {
		if loc := newlinePatt.FindStringIndex(cur); loc != nil {
			line += 1
			cur = cur[loc[1]:]
			idx += loc[1]
		} else if loc := wsPatt.FindStringIndex(cur); loc != nil {
			cur = cur[loc[1]:]
			idx += loc[1]
		} else if loc := numericLiteralPatt.FindStringSubmatchIndex(cur); loc != nil {
			valueStr := cur[loc[0]:loc[1]]
			value, err := strconv.ParseUint(valueStr, 10, 32)
			if err != nil {
				return tokens, fmt.Errorf("failed to parse numeric literal: %s (%w)", valueStr, err)
			}
			tokens = append(tokens, &mdGrammarRuleNumberLiteral{int(value), span(line, idx, loc[0], loc[1])})
			cur = cur[loc[1]:]
			idx += loc[1]
		} else if loc := tokenPatt.FindStringSubmatchIndex(cur); loc != nil {
			name := cur[loc[2]:loc[3]]
			tokens = append(tokens, &mdGrammarRuleTokenName{name, span(line, idx, loc[2], loc[3])})
			cur = cur[loc[3]:]
			idx += loc[3]
		} else if loc := rulePatt.FindStringSubmatchIndex(cur); loc != nil {
			name := cur[loc[2]:loc[3]]
			tokens = append(tokens, &mdGrammarRuleRuleName{name, span(line, idx, loc[2], loc[3])})
			cur = cur[loc[3]:]
			idx += loc[3]
		} else if loc := charLiteralPatt.FindStringSubmatchIndex(cur); loc != nil {
			chr := cur[loc[2]:loc[3]]
			tokens = append(tokens, &mdGrammarRuleCharLiteral{chr, span(line, idx, loc[0], loc[1])})
			cur = cur[loc[1]:]
			idx += loc[1]
		} else if specialCharPatt.MatchString(cur) {
			var charToken mdGrammarRuleToken
			spn := span(line, idx, 0, 1)
			switch cur[0] {
			case '(':
				charToken = &mdGrammarRuleSpecialChar{RULE_TOKEN_OPEN_PAREN, spn}
			case ')':
				charToken = &mdGrammarRuleSpecialChar{RULE_TOKEN_CLOSE_PAREN, spn}
			case '+':
				charToken = &mdGrammarRuleSpecialChar{RULE_TOKEN_ONEPLUS, spn}
			case '*':
				charToken = &mdGrammarRuleSpecialChar{RULE_TOKEN_ZEROPLUS, spn}
			case '|':
				charToken = &mdGrammarRuleSpecialChar{RULE_TOKEN_OR, spn}
			case '?':
				charToken = &mdGrammarRuleSpecialChar{RULE_TOKEN_ATMOSTONE, spn}
			case '<':
				charToken = &mdGrammarRuleSpecialChar{RULE_TOKEN_OPEN_BRACKET, spn}
			case '>':
				charToken = &mdGrammarRuleSpecialChar{RULE_TOKEN_CLOSE_BRACKET, spn}
			case ':':
				charToken = &mdGrammarRuleSpecialChar{RULE_TOKEN_COLON, spn}
			case ',':
				charToken = &mdGrammarRuleSpecialChar{RULE_TOKEN_COMMA, spn}
			case '{':
				charToken = &mdGrammarRuleSpecialChar{RULE_TOKEN_OPEN_BRACE, spn}
			case '}':
				charToken = &mdGrammarRuleSpecialChar{RULE_TOKEN_CLOSE_BRACE, spn}
			default:
				return tokens, fmt.Errorf("unrecognized special character: %c", cur[0])
			}
			tokens = append(tokens, charToken)
			cur = cur[1:]
			idx += 1
		} else if loc := commentPatt.FindStringIndex(cur); loc != nil {
			cur = cur[loc[1]:]
			idx += loc[1]
		} else {
			return tokens, fmt.Errorf("could not process rest of rule string: %s", cur)
		}
	}

	return tokens, nil
}
