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
			"TEST: unordered_list_indic? unordered_list_indic",
			map[string]mdGrammarRule{
				"TEST": &mdProductRule{
					[]mdGrammarRule{
						&mdAtMostOneRule{&mdTokenRule{"unordered_list_indic"}},
						&mdTokenRule{"unordered_list_indic"},
					},
				},
			},
			nil,
		},
	}

	for _, test := range tests {
		t.Run("parseGrammarRule", func(s *testing.T) {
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
