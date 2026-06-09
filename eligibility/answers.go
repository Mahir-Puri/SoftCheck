package eligibility

import (
	"fmt"
	"strings"
)

// Answers is what a student sends from the form. A question missing from
// Optional was skipped. Nothing here identifies the student.
type Answers struct {
	Faculty   string           `json:"faculty"`
	Program   string           `json:"program"`
	Year      string           `json:"year"`
	GPA       string           `json:"gpa"`
	Residency string           `json:"residency"`
	Enrolment string           `json:"enrolment"`
	Optional  map[string]*bool `json:"optional"`
}

// InvalidAnswersError says which answer was rejected and why. The HTTP
// handler sends its message back to the caller as a 400 response.
type InvalidAnswersError struct {
	Message string
}

// Error returns the explanation of the rejected answer, which makes
// InvalidAnswersError usable as a normal Go error.
func (err InvalidAnswersError) Error() string {
	return err.Message
}

// checkChoice confirms that a required answer is one of the listed choices.
// It returns an error naming the field and the accepted values otherwise.
func checkChoice(field, value string, options []Option) error {
	if hasOption(options, value) {
		return nil
	}
	accepted := strings.Join(optionIDs(options), ", ")
	if value == "" {
		return InvalidAnswersError{fmt.Sprintf("%s is required; use one of: %s", field, accepted)}
	}
	return InvalidAnswersError{fmt.Sprintf("%s has an unknown value; use one of: %s", field, accepted)}
}

// validate checks every answer against the catalog before any rule runs.
// It returns the first problem found, or nil when the answers are usable.
func (catalog Catalog) validate(answers Answers) error {
	if err := checkChoice("faculty", answers.Faculty, catalog.facultyOptions()); err != nil {
		return err
	}
	faculty, _ := catalog.faculty(answers.Faculty)
	gpaOptions := []Option{}
	for _, gpaRange := range catalog.GPARanges {
		gpaOptions = append(gpaOptions, Option{ID: gpaRange.ID, Label: gpaRange.Label})
	}

	required := []struct {
		field   string
		value   string
		options []Option
	}{
		{"program", answers.Program, faculty.Programs},
		{"year", answers.Year, catalog.Years},
		{"gpa", answers.GPA, gpaOptions},
		{"residency", answers.Residency, catalog.Residency},
		{"enrolment", answers.Enrolment, catalog.Enrolment},
	}
	for _, answer := range required {
		if err := checkChoice(answer.field, answer.value, answer.options); err != nil {
			return err
		}
	}

	for question, value := range answers.Optional {
		if !hasOption(catalog.Optional, question) {
			return InvalidAnswersError{"optional contains an unknown question"}
		}
		if value == nil {
			return InvalidAnswersError{fmt.Sprintf("optional.%s must be true or false; leave it out to skip", question)}
		}
	}
	return nil
}
