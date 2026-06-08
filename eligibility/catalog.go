package eligibility

// Option is one choice the form can offer for a question.
type Option struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

// Faculty is a faculty and the programs the form lists under it.
type Faculty struct {
	ID       string   `json:"id"`
	Label    string   `json:"label"`
	Programs []Option `json:"programs"`
}

// GPARange is a band of grade points on UVic's 9-point scale. Unknown marks
// the "no GPA yet" choice, which has no numbers to compare.
type GPARange struct {
	ID      string  `json:"id"`
	Label   string  `json:"label"`
	Low     float64 `json:"low"`
	High    float64 `json:"high"`
	Unknown bool    `json:"unknown"`
}

// Catalog lists every question and allowed answer. It is read from
// questions.json, which the web form also imports.
type Catalog struct {
	Faculties []Faculty  `json:"faculties"`
	Years     []Option   `json:"years"`
	GPARanges []GPARange `json:"gpaRanges"`
	Residency []Option   `json:"residency"`
	Enrolment []Option   `json:"enrolment"`
	Optional  []Option   `json:"optional"`
}
