package grammar

import (
	"fmt"
	"regexp"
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
	RULE_TOKEN_COLON
	RULE_TOKEN_RULE_DEFINITION
	RULE_TOKEN_COMMENT
	RULE_TOKEN_COMMA
	RULE_TOKEN_SQUOT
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

type mdGrammarRuleColon struct{}

func (t *mdGrammarRuleColon) GetType() mdGrammarRuleTokenType { return RULE_TOKEN_COLON }

func (t *mdGrammarRuleColon) String() string { return ":" }

type mdGrammarRuleRuleDefinition struct {
	Name string
}

func (t *mdGrammarRuleRuleDefinition) GetType() mdGrammarRuleTokenType {
	return RULE_TOKEN_RULE_DEFINITION
}

func (t *mdGrammarRuleRuleDefinition) String() string { return fmt.Sprintf("DEFN(%s)", t.Name) }

var (
	specialChars    string         = "[()+*|?<>:]"
	tokenPatt       *regexp.Regexp = regexp.MustCompile(fmt.Sprintf(`^([a-z0-9_]+)(%s|\s|$)`, specialChars))
	alphaPatt       *regexp.Regexp = regexp.MustCompile("[a-zA-Z]")
	rulePatt        *regexp.Regexp = regexp.MustCompile(fmt.Sprintf(`^([A-Z0-9_]+)(%s|\s|$)`, specialChars))
	wsPatt          *regexp.Regexp = regexp.MustCompile(`^\s*`)
	specialCharPatt *regexp.Regexp = regexp.MustCompile(fmt.Sprintf(`^%s`, specialChars))
	commentPatt     *regexp.Regexp = regexp.MustCompile(`^#`)
)

func tokenize(rule string) ([]mdGrammarRuleToken, error) {
	tokens := []mdGrammarRuleToken{}
	cur := rule
	for cur != "" {
		if wsLoc := wsPatt.FindStringIndex(cur); wsLoc != nil {
			cur = cur[wsLoc[1]:]
		}

		if loc := tokenPatt.FindStringSubmatchIndex(cur); loc != nil {
			name := cur[loc[2]:loc[3]]
			if !alphaPatt.MatchString(name) {
				return tokens, fmt.Errorf("token/rule name does not contain alpha character: %s", name)
			}
			tokens = append(tokens, &mdGrammarRuleTokenName{name})
			cur = cur[loc[3]:]
		} else if loc := rulePatt.FindStringSubmatchIndex(cur); loc != nil {
			name := cur[loc[2]:loc[3]]
			if !alphaPatt.MatchString(name) {
				return tokens, fmt.Errorf("token/rule name does not contain alpha character: %s", name)
			}
			tokens = append(tokens, &mdGrammarRuleRuleName{name})
			cur = cur[loc[3]:]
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
			default:
				return tokens, fmt.Errorf("unrecognized special character: %c", cur[0])
			}
			tokens = append(tokens, charToken)
			cur = cur[1:]
		} else if commentPatt.MatchString(cur) {
			return tokens, nil
		} else {
			return tokens, fmt.Errorf("could not process rest of rule string: %s", cur)
		}
	}

	return tokens, nil
}
