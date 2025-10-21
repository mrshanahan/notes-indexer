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
}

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

type mdGrammarRuleSpecialChar struct {
	Type mdGrammarRuleTokenType
}

func (t *mdGrammarRuleSpecialChar) GetType() mdGrammarRuleTokenType { return t.Type }

func (t *mdGrammarRuleSpecialChar) String() string {
	switch t.Type {
	case RULE_TOKEN_OPEN_PAREN:
		return "("
	case RULE_TOKEN_CLOSE_PAREN:
		return ")"
	case RULE_TOKEN_OPEN_BRACE:
		return "{"
	case RULE_TOKEN_CLOSE_BRACE:
		return "}"
	case RULE_TOKEN_OPEN_BRACKET:
		return "<"
	case RULE_TOKEN_CLOSE_BRACKET:
		return ">"
	case RULE_TOKEN_COLON:
		return ":"
	case RULE_TOKEN_COMMA:
		return ","
	case RULE_TOKEN_ZEROPLUS:
		return "*"
	case RULE_TOKEN_ONEPLUS:
		return "+"
	case RULE_TOKEN_ATMOSTONE:
		return "?"
	case RULE_TOKEN_OR:
		return "|"
	default:
		return ""
	}
}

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
	newlinePatt        *regexp.Regexp = regexp.MustCompile(`^[\n\r]+`)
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
				charToken = &mdGrammarRuleSpecialChar{RULE_TOKEN_OPEN_PAREN}
			case ')':
				charToken = &mdGrammarRuleSpecialChar{RULE_TOKEN_CLOSE_PAREN}
			case '+':
				charToken = &mdGrammarRuleSpecialChar{RULE_TOKEN_ONEPLUS}
			case '*':
				charToken = &mdGrammarRuleSpecialChar{RULE_TOKEN_ZEROPLUS}
			case '|':
				charToken = &mdGrammarRuleSpecialChar{RULE_TOKEN_OR}
			case '?':
				charToken = &mdGrammarRuleSpecialChar{RULE_TOKEN_ATMOSTONE}
			case '<':
				charToken = &mdGrammarRuleSpecialChar{RULE_TOKEN_OPEN_BRACKET}
			case '>':
				charToken = &mdGrammarRuleSpecialChar{RULE_TOKEN_CLOSE_BRACKET}
			case ':':
				charToken = &mdGrammarRuleSpecialChar{RULE_TOKEN_COLON}
			case ',':
				charToken = &mdGrammarRuleSpecialChar{RULE_TOKEN_COMMA}
			case '{':
				charToken = &mdGrammarRuleSpecialChar{RULE_TOKEN_OPEN_BRACE}
			case '}':
				charToken = &mdGrammarRuleSpecialChar{RULE_TOKEN_CLOSE_BRACE}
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
