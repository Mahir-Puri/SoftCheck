package eligibility

import (
	"fmt"
	"slices"
)

// Rule is one requirement of an award. Kind decides which other fields apply:
// "one_of" uses Field and Values, "min_gpa" uses Minimum and
// NewStudentsExempt, and "yes" uses Question.
type Rule struct {
	Kind              string   `json:"kind"`
	Field             string   `json:"field,omitempty"`
	Values            []string `json:"values,omitempty"`
	Minimum           float64  `json:"minimum,omitempty"`
	NewStudentsExempt bool     `json:"newStudentsExempt,omitempty"`
	Question          string   `json:"question,omitempty"`
	Requirement       string   `json:"requirement"`
}

// outcome is what a single rule says about a set of answers.
type outcome int

const (
	met     outcome = iota // the answers satisfy the rule
	notMet                 // the answers rule the student out
	unknown                // the answers are not enough to decide
)

// answerFor returns the student's answer for a field that a "one_of" rule
// tests. The field name has already been checked when the data was loaded.
func answerFor(answers Answers, field string) string {
	switch field {
	case "faculty":
		return answers.Faculty
	case "program":
		return answers.Program
	case "year":
		return answers.Year
	case "residency":
		return answers.Residency
	case "enrolment":
		return answers.Enrolment
	}
	return ""
}

// evaluate applies one rule to validated answers. The Checker combines the
// outcomes of all rules to decide which group an award belongs in.
func (rule Rule) evaluate(answers Answers, catalog Catalog) outcome {
	switch rule.Kind {
	case "one_of":
		if slices.Contains(rule.Values, answerFor(answers, rule.Field)) {
			return met
		}
		return notMet
	case "min_gpa":
		return rule.evaluateGPA(answers, catalog)
	case "yes":
		value := answers.Optional[rule.Question]
		if value == nil {
			return unknown
		}
		if *value {
			return met
		}
		return notMet
	}
	return unknown
}

// evaluateGPA compares a GPA band with the rule's minimum. A band that
// straddles the minimum, or no GPA at all, is unknown, except that a first
// year student with no GPA passes a rule that only binds continuing students.
func (rule Rule) evaluateGPA(answers Answers, catalog Catalog) outcome {
	gpaRange, _ := catalog.gpaRange(answers.GPA)
	if gpaRange.Unknown {
		if rule.NewStudentsExempt && answers.Year == "1" {
			return met
		}
		return unknown
	}
	if gpaRange.Low >= rule.Minimum {
		return met
	}
	if gpaRange.High < rule.Minimum {
		return notMet
	}
	return unknown
}

// validate checks that a rule read from JSON is complete and only refers to
// things the catalog knows, so that data mistakes fail at load time.
func (rule Rule) validate(catalog Catalog) error {
	if rule.Requirement == "" {
		return fmt.Errorf("rule %q has no requirement text", rule.Kind)
	}
	switch rule.Kind {
	case "one_of":
		options, ok := catalog.fieldOptions(rule.Field)
		if !ok {
			return fmt.Errorf("one_of rule has unknown field %q", rule.Field)
		}
		if len(rule.Values) == 0 {
			return fmt.Errorf("one_of rule for %q has no values", rule.Field)
		}
		for _, value := range rule.Values {
			if !hasOption(options, value) {
				return fmt.Errorf("one_of rule for %q has unknown value %q", rule.Field, value)
			}
		}
	case "min_gpa":
		if rule.Minimum <= 0 || rule.Minimum > 9 {
			return fmt.Errorf("min_gpa rule needs a minimum above 0 and at most 9")
		}
	case "yes":
		if !hasOption(catalog.Optional, rule.Question) {
			return fmt.Errorf("yes rule has unknown question %q", rule.Question)
		}
	default:
		return fmt.Errorf("unknown rule kind %q", rule.Kind)
	}
	return nil
}
