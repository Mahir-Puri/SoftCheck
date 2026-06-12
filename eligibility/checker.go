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
