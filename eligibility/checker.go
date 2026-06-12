// Package eligibility decides which UVic awards a student's form answers may
// qualify for. Award rules live in awards.json and form questions in
// questions.json; both are embedded in the program.
package eligibility

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

//go:embed questions.json
var questionsJSON []byte

//go:embed awards.json
var awardsJSON []byte

// Award is one scholarship or bursary as recorded from its official page.
// Empty text fields mean the page did not say.
type Award struct {
	ID            string   `json:"id"`
	Name          string   `json:"name"`
	Amount        string   `json:"amount"`
	Deadline      string   `json:"deadline"`
	Documents     []string `json:"documents"`
	URL           string   `json:"url"`
	CheckedOn     string   `json:"checkedOn"`
	Rules         []Rule   `json:"rules"`
	CheckYourself []string `json:"checkYourself"`
	Conditions    []string `json:"conditions"`
	Preferences   []string `json:"preferences"`
}

// Result is what the student sees for one award.
type Result struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Amount      string   `json:"amount"`
	Deadline    string   `json:"deadline"`
	Documents   []string `json:"documents"`
	URL         string   `json:"url"`
	CheckedOn   string   `json:"checkedOn"`
	Reasons     []string `json:"reasons"`
	Checks      []string `json:"checks"`
	Conditions  []string `json:"conditions"`
	Preferences []string `json:"preferences"`
}

// Results holds every award in exactly one of three groups.
type Results struct {
	Likely      []Result `json:"likely"`
	Check       []Result `json:"check"`
	NotEligible []Result `json:"notEligible"`
}

// Checker owns the loaded catalog and awards. It does not change after it is
// built, so one Checker can serve many requests at once.
type Checker struct {
	catalog Catalog
	awards  []Award
}

// New builds a Checker from the two JSON documents. It returns an error when
// either one has a mistake that would make results wrong.
func New(questions, awards []byte) (*Checker, error) {
	checker := &Checker{}
	if err := decodeStrict(questions, &checker.catalog); err != nil {
		return nil, fmt.Errorf("questions: %w", err)
	}
	file := struct {
		Awards []Award `json:"awards"`
	}{}
	if err := decodeStrict(awards, &file); err != nil {
		return nil, fmt.Errorf("awards: %w", err)
	}
	if err := validateAwards(file.Awards, checker.catalog); err != nil {
		return nil, fmt.Errorf("awards: %w", err)
	}
	checker.awards = file.Awards
	return checker, nil
}

// Default builds a Checker from the JSON files embedded in this package. The
// HTTP handler calls it once when the function starts.
func Default() (*Checker, error) {
	return New(questionsJSON, awardsJSON)
}

// decodeStrict reads JSON into target and rejects field names that target
// does not have, which catches typos in the data files.
func decodeStrict(data []byte, target any) error {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	return decoder.Decode(target)
}

// validateAwards checks that each award has the facts a result card needs and
// that its rules are well formed.
func validateAwards(awards []Award, catalog Catalog) error {
	if len(awards) == 0 {
		return fmt.Errorf("no awards listed")
	}
	seen := map[string]bool{}
	for _, award := range awards {
		if award.ID == "" || award.Name == "" {
			return fmt.Errorf("an award is missing its id or name")
		}
		if seen[award.ID] {
			return fmt.Errorf("duplicate award id %q", award.ID)
		}
		seen[award.ID] = true
		if !strings.HasPrefix(award.URL, "https://www.uvic.ca/") {
			return fmt.Errorf("%s: url must be an https://www.uvic.ca/ page", award.ID)
		}
		if _, err := time.Parse(time.DateOnly, award.CheckedOn); err != nil {
			return fmt.Errorf("%s: checkedOn must be a date like 2026-01-31", award.ID)
		}
		for _, rule := range award.Rules {
			if err := rule.validate(catalog); err != nil {
				return fmt.Errorf("%s: %w", award.ID, err)
			}
		}
	}
	return nil
}

// Check validates the answers and sorts every award into a group, keeping the
// order of awards.json within each group. It stores nothing.
func (checker *Checker) Check(answers Answers) (Results, error) {
	if err := checker.catalog.validate(answers); err != nil {
		return Results{}, err
	}
	results := Results{Likely: []Result{}, Check: []Result{}, NotEligible: []Result{}}
	for _, award := range checker.awards {
		result := checker.checkAward(award, answers)
		if len(result.Reasons) > 0 {
			results.NotEligible = append(results.NotEligible, result)
		} else if len(result.Checks) > 0 {
			results.Check = append(results.Check, result)
		} else {
			results.Likely = append(results.Likely, result)
		}
	}
	return results, nil
}

// checkAward runs one award's rules. A failed rule becomes a reason; an
// undecided rule becomes something to check. A ruled-out award lists no checks.
func (checker *Checker) checkAward(award Award, answers Answers) Result {
	result := Result{
		ID:          award.ID,
		Name:        award.Name,
		Amount:      award.Amount,
		Deadline:    award.Deadline,
		Documents:   copyList(award.Documents),
		URL:         award.URL,
		CheckedOn:   award.CheckedOn,
		Reasons:     []string{},
		Checks:      []string{},
		Conditions:  copyList(award.Conditions),
		Preferences: copyList(award.Preferences),
	}
	for _, rule := range award.Rules {
		switch rule.evaluate(answers, checker.catalog) {
		case notMet:
			result.Reasons = append(result.Reasons, rule.Requirement)
		case unknown:
			result.Checks = append(result.Checks, "Your answers can't settle this: "+rule.Requirement)
		}
	}
	if len(result.Reasons) > 0 {
		result.Checks = []string{}
		return result
	}
	result.Checks = append(result.Checks, award.CheckYourself...)
	return result
}

// copyList returns a copy that is never nil, so the JSON response always
// holds an array and callers cannot change the loaded award.
func copyList(items []string) []string {
	return append([]string{}, items...)
}
