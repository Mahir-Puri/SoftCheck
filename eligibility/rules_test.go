package eligibility

import "testing"

// testCatalog returns a small made-up catalog for rule tests, so they do not
// change when the real questions do. Its "mid" band straddles 5.0 on purpose.
func testCatalog() Catalog {
	return Catalog{
		Faculties: []Faculty{
			{ID: "arts", Programs: []Option{{ID: "history"}, {ID: "other"}}},
			{ID: "stem", Programs: []Option{{ID: "math"}, {ID: "other"}}},
		},
		Years: []Option{{ID: "1"}, {ID: "2"}, {ID: "3"}},
		GPARanges: []GPARange{
			{ID: "low", Low: 0, High: 1.9},
			{ID: "edge", Low: 2.0, High: 3.9},
			{ID: "mid", Low: 4.0, High: 5.4},
			{ID: "high", Low: 5.5, High: 9.0},
			{ID: "none", Unknown: true},
		},
		Residency: []Option{{ID: "domestic"}, {ID: "international"}},
		Enrolment: []Option{{ID: "full_time"}, {ID: "part_time"}},
		Optional:  []Option{{ID: "need"}},
	}
}

// testAnswers returns valid answers for testCatalog that individual test
// cases adjust.
func testAnswers() Answers {
	return Answers{
		Faculty:   "arts",
		Program:   "history",
		Year:      "2",
		GPA:       "mid",
		Residency: "domestic",
		Enrolment: "full_time",
	}
}

// TestRuleEvaluate covers every rule kind and every field a "one_of" rule can
// test, including both sides of each GPA boundary.
func TestRuleEvaluate(t *testing.T) {
	yes, no := true, false
	oneOf := func(field string, values ...string) Rule {
		return Rule{Kind: "one_of", Field: field, Values: values}
	}
	gpa := func(minimum float64, exempt bool) Rule {
		return Rule{Kind: "min_gpa", Minimum: minimum, NewStudentsExempt: exempt}
	}
	needRule := Rule{Kind: "yes", Question: "need"}

	tests := []struct {
		name   string
		rule   Rule
		change func(*Answers)
		want   outcome
	}{
		{"faculty listed", oneOf("faculty", "arts"), nil, met},
		{"faculty not listed", oneOf("faculty", "stem"), nil, notMet},
		{"program listed", oneOf("program", "math", "history"), nil, met},
		{"program not listed", oneOf("program", "math"), nil, notMet},
		{"first listed year", oneOf("year", "2", "3"), nil, met},
		{"year just below the list", oneOf("year", "2", "3"), func(a *Answers) { a.Year = "1" }, notMet},
		{"last listed year", oneOf("year", "2", "3"), func(a *Answers) { a.Year = "3" }, met},
		{"residency listed", oneOf("residency", "domestic"), nil, met},
		{"residency not listed", oneOf("residency", "international"), nil, notMet},
		{"enrolment listed", oneOf("enrolment", "full_time"), nil, met},
		{"enrolment not listed", oneOf("enrolment", "full_time"), func(a *Answers) { a.Enrolment = "part_time" }, notMet},

		{"band starts exactly at minimum", gpa(2.0, false), func(a *Answers) { a.GPA = "edge" }, met},
		{"band ends just below minimum", gpa(2.0, false), func(a *Answers) { a.GPA = "low" }, notMet},
		{"band starts above minimum", gpa(2.0, false), nil, met},
		{"band ends exactly at minimum", gpa(5.4, false), nil, unknown},
		{"band straddles minimum", gpa(5.0, false), nil, unknown},
		{"band just under 5.5", gpa(5.5, false), nil, notMet},
		{"band starting at 5.5", gpa(5.5, false), func(a *Answers) { a.GPA = "high" }, met},
		{"no GPA", gpa(2.0, false), func(a *Answers) { a.GPA = "none" }, unknown},
		{"no GPA, first year, exempt rule", gpa(2.0, true), func(a *Answers) { a.GPA, a.Year = "none", "1" }, met},
		{"no GPA, second year, exempt rule", gpa(2.0, true), func(a *Answers) { a.GPA = "none" }, unknown},
		{"no GPA, first year, rule not exempt", gpa(2.0, false), func(a *Answers) { a.GPA, a.Year = "none", "1" }, unknown},
		{"low GPA, first year, exempt rule", gpa(2.0, true), func(a *Answers) { a.GPA, a.Year = "low", "1" }, notMet},

		{"answered yes", needRule, func(a *Answers) { a.Optional = map[string]*bool{"need": &yes} }, met},
		{"answered no", needRule, func(a *Answers) { a.Optional = map[string]*bool{"need": &no} }, notMet},
		{"skipped", needRule, nil, unknown},

		{"unknown kind never passes", Rule{Kind: "mystery"}, nil, unknown},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			answers := testAnswers()
			if test.change != nil {
				test.change(&answers)
			}
			if got := test.rule.evaluate(answers, testCatalog()); got != test.want {
				t.Errorf("evaluate = %d, want %d", got, test.want)
			}
		})
	}
}

// TestRuleValidate covers the data mistakes that must stop the program from
// loading, one per rule kind.
func TestRuleValidate(t *testing.T) {
	tests := []struct {
		name  string
		rule  Rule
		valid bool
	}{
		{"good one_of", Rule{Kind: "one_of", Field: "year", Values: []string{"1"}, Requirement: "x"}, true},
		{"good min_gpa at 9", Rule{Kind: "min_gpa", Minimum: 9, Requirement: "x"}, true},
		{"good yes", Rule{Kind: "yes", Question: "need", Requirement: "x"}, true},
		{"no requirement text", Rule{Kind: "yes", Question: "need"}, false},
		{"unknown kind", Rule{Kind: "max_gpa", Requirement: "x"}, false},
		{"unknown field", Rule{Kind: "one_of", Field: "age", Values: []string{"1"}, Requirement: "x"}, false},
		{"no values", Rule{Kind: "one_of", Field: "year", Requirement: "x"}, false},
		{"unknown value", Rule{Kind: "one_of", Field: "year", Values: []string{"9"}, Requirement: "x"}, false},
		{"minimum of 0", Rule{Kind: "min_gpa", Requirement: "x"}, false},
		{"minimum over 9", Rule{Kind: "min_gpa", Minimum: 9.1, Requirement: "x"}, false},
		{"unknown question", Rule{Kind: "yes", Question: "age", Requirement: "x"}, false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := test.rule.validate(testCatalog())
			if (err == nil) != test.valid {
				t.Errorf("validate error = %v, want valid = %t", err, test.valid)
			}
		})
	}
}
