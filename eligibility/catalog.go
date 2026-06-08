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

// hasOption reports whether an ID is one of the listed choices. Answer and
// rule validation both use it to reject values the form never offers.
func hasOption(options []Option, id string) bool {
	for _, option := range options {
		if option.ID == id {
			return true
		}
	}
	return false
}

// optionIDs returns the IDs of the listed choices in order. It is used to
// tell the caller which values would have been accepted.
func optionIDs(options []Option) []string {
	ids := make([]string, 0, len(options))
	for _, option := range options {
		ids = append(ids, option.ID)
	}
	return ids
}

// faculty finds a faculty by ID. The second result is false when the catalog
// has no faculty with that ID.
func (catalog Catalog) faculty(id string) (Faculty, bool) {
	for _, faculty := range catalog.Faculties {
		if faculty.ID == id {
			return faculty, true
		}
	}
	return Faculty{}, false
}

// gpaRange finds a GPA band by ID. The second result is false when the
// catalog has no band with that ID.
func (catalog Catalog) gpaRange(id string) (GPARange, bool) {
	for _, gpaRange := range catalog.GPARanges {
		if gpaRange.ID == id {
			return gpaRange, true
		}
	}
	return GPARange{}, false
}
