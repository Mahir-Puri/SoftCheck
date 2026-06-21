package eligibility

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"
)

// realChecker loads the embedded data files and stops the test if they have
// any mistake.
func realChecker(t *testing.T) *Checker {
	t.Helper()
	checker, err := Default()
	if err != nil {
		t.Fatalf("Default: %v", err)
	}
	return checker
}

// engineeringAnswers returns a domestic second year software engineering
// student who has answered yes to the money questions.
func engineeringAnswers() Answers {
	yes := true
	return Answers{
		Faculty:   "engineering_cs",
		Program:   "software_engineering",
		Year:      "2",
		GPA:       "5_5_to_6",
		Residency: "domestic",
		Enrolment: "full_time",
		Optional:  map[string]*bool{"financial_need": &yes, "max_student_loans": &yes},
	}
}

// groupOf returns the name of the group that holds an award and that award's
// result, so tests can assert on both.
func groupOf(results Results, id string) (string, Result) {
	groups := map[string][]Result{
		"likely":      results.Likely,
		"check":       results.Check,
		"notEligible": results.NotEligible,
	}
	for name, group := range groups {
		for _, result := range group {
			if result.ID == id {
				return name, result
			}
		}
	}
	return "missing", Result{}
}

// TestCheckGroupsRealAwards follows a few students through the real data and
// confirms where particular awards land.
func TestCheckGroupsRealAwards(t *testing.T) {
	yes, no := true, false
	tests := []struct {
		name   string
		change func(*Answers)
		award  string
		want   string
	}{
		{"all rules met", nil, "engineers-geoscientists-victoria-bursary", "likely"},
		{"one year too high", func(a *Answers) { a.Year = "3" }, "engineers-geoscientists-victoria-bursary", "notEligible"},
		{"computer science is not listed", func(a *Answers) { a.Program = "computer_science" }, "engineers-geoscientists-victoria-bursary", "notEligible"},
		{"skipped question", func(a *Answers) { a.Optional = nil }, "engineers-geoscientists-victoria-bursary", "check"},
		{"answered no", func(a *Answers) { a.Optional["max_student_loans"] = &no }, "50th-anniversary-bursary", "notEligible"},
		{"criteria a form cannot judge", func(a *Answers) { a.Optional["bc_born_raised"] = &yes }, "beer-knight-scholarship", "check"},
		{"international student new to UVic", func(a *Answers) {
			a.Residency, a.Year, a.GPA = "international", "1", "none"
			a.Optional["new_to_uvic"] = &yes
		}, "international-scholars-impact-award", "likely"},
		{"GPA below 5.5", func(a *Answers) {
			a.Faculty, a.Program, a.Year, a.GPA = "social_sciences", "economics", "3", "4_to_5"
		}, "bob-worth-economics-award", "notEligible"},
		{"GPA at 5.5", func(a *Answers) {
			a.Faculty, a.Program, a.Year = "social_sciences", "economics", "3"
		}, "bob-worth-economics-award", "check"},
	}

	checker := realChecker(t)
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			answers := engineeringAnswers()
			if test.change != nil {
				test.change(&answers)
			}
			results, err := checker.Check(answers)
			if err != nil {
				t.Fatalf("Check: %v", err)
			}
			if got, _ := groupOf(results, test.award); got != test.want {
				t.Errorf("%s is in %s, want %s", test.award, got, test.want)
			}
		})
	}
}

// TestCheckExplainsResults confirms that a ruled-out award states why, and
// that every award appears exactly once.
func TestCheckExplainsResults(t *testing.T) {
	checker := realChecker(t)
	results, err := checker.Check(engineeringAnswers())
	if err != nil {
		t.Fatalf("Check: %v", err)
	}

	total := len(results.Likely) + len(results.Check) + len(results.NotEligible)
	if total != len(checker.awards) {
		t.Errorf("results hold %d awards, want %d", total, len(checker.awards))
	}

	_, result := groupOf(results, "dorset-international-bursary")
	want := []string{"You need to be an international student."}
	if !slices.Equal(result.Reasons, want) {
		t.Errorf("reasons = %v, want %v", result.Reasons, want)
	}
	if len(result.Checks) != 0 {
		t.Errorf("a ruled-out award lists checks: %v", result.Checks)
	}

	body, err := json.Marshal(results)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	if strings.Contains(string(body), "null") {
		t.Errorf("response JSON contains null: %s", body)
	}
}

// TestCheckRejectsBadAnswers covers each way answers can be invalid and
// confirms the error names the problem.
func TestCheckRejectsBadAnswers(t *testing.T) {
	yes := true
	tests := []struct {
		name   string
		change func(*Answers)
		want   string
	}{
		{"missing faculty", func(a *Answers) { a.Faculty = "" }, "faculty is required"},
		{"unknown faculty", func(a *Answers) { a.Faculty = "magic" }, "faculty has an unknown value"},
		{"program from another faculty", func(a *Answers) { a.Program = "economics" }, "program has an unknown value"},
		{"unknown year", func(a *Answers) { a.Year = "6" }, "year has an unknown value"},
		{"unknown GPA band", func(a *Answers) { a.GPA = "11" }, "gpa has an unknown value"},
		{"missing residency", func(a *Answers) { a.Residency = "" }, "residency is required"},
		{"unknown enrolment", func(a *Answers) { a.Enrolment = "sometimes" }, "enrolment has an unknown value"},
		{"unknown optional question", func(a *Answers) { a.Optional["height"] = &yes }, "unknown question"},
		{"null optional answer", func(a *Answers) { a.Optional["woman"] = nil }, "must be true or false"},
	}

	checker := realChecker(t)
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			answers := engineeringAnswers()
			test.change(&answers)
			_, err := checker.Check(answers)
			var invalid InvalidAnswersError
			if !errors.As(err, &invalid) || !strings.Contains(invalid.Message, test.want) {
				t.Errorf("error = %v, want InvalidAnswersError containing %q", err, test.want)
			}
		})
	}
}

// TestEveryQuestionIsUsed keeps the form honest: each optional question, and
// each field the form requires, must matter to at least one award.
func TestEveryQuestionIsUsed(t *testing.T) {
	checker := realChecker(t)
	used := map[string]bool{}
	for _, award := range checker.awards {
		for _, rule := range award.Rules {
			switch rule.Kind {
			case "one_of":
				used[rule.Field] = true
			case "min_gpa":
				used["gpa"] = true
			case "yes":
				used[rule.Question] = true
			}
		}
	}

	wanted := []string{"faculty", "program", "year", "gpa", "residency", "enrolment"}
	wanted = append(wanted, optionIDs(checker.catalog.Optional)...)
	for _, question := range wanted {
		if !used[question] {
			t.Errorf("no award uses the %q question", question)
		}
	}
}

// TestNewRejectsBadData covers mistakes someone could make when editing the
// JSON files.
func TestNewRejectsBadData(t *testing.T) {
	good := `{"id":"a","name":"A","url":"https://www.uvic.ca/a","checkedOn":"2026-01-31"}`
	tests := []struct {
		name   string
		awards string
		want   string
	}{
		{"not JSON", `{`, "unexpected EOF"},
		{"misspelled field", `{"awards":[{"id":"a","nmae":"A"}]}`, "unknown field"},
		{"no awards", `{"awards":[]}`, "no awards"},
		{"missing name", `{"awards":[{"id":"a"}]}`, "missing its id or name"},
		{"duplicate id", `{"awards":[` + good + `,` + good + `]}`, "duplicate"},
		{"link off uvic.ca", `{"awards":[{"id":"a","name":"A","url":"https://example.com"}]}`, "url must be"},
		{"bad date", `{"awards":[{"id":"a","name":"A","url":"https://www.uvic.ca/a","checkedOn":"today"}]}`, "checkedOn"},
		{"bad rule", `{"awards":[{"id":"a","name":"A","url":"https://www.uvic.ca/a","checkedOn":"2026-01-31","rules":[{"kind":"nope","requirement":"x"}]}]}`, "unknown rule kind"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := New(questionsJSON, []byte(test.awards))
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Errorf("error = %v, want one containing %q", err, test.want)
			}
		})
	}
	if _, err := New([]byte(`{`), awardsJSON); err == nil {
		t.Error("bad questions JSON was accepted")
	}
}
