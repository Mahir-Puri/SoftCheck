package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const validBody = `{"faculty":"humanities","program":"history","year":"2","gpa":"4_to_5",` +
	`"residency":"domestic","enrolment":"full_time","optional":{"financial_need":true}}`

// padTo returns the valid body followed by spaces up to the given length, so
// the size limit can be tested on both sides.
func padTo(length int) string {
	return validBody + strings.Repeat(" ", length-len(validBody))
}

// TestHandler covers each status the endpoint can return and checks that
// error responses explain what was wrong.
func TestHandler(t *testing.T) {
	const jsonType = "application/json"
	tests := []struct {
		name        string
		method      string
		contentType string
		body        string
		status      int
		contains    string
	}{
		{"valid", "POST", jsonType, validBody, 200, `"likely"`},
		{"valid with charset", "POST", "application/json; charset=utf-8", validBody, 200, `"likely"`},
		{"GET", "GET", "", "", 405, "use POST"},
		{"wrong content type", "POST", "text/plain", validBody, 415, "application/json"},
		{"missing content type", "POST", "", validBody, 415, "application/json"},
		{"empty body", "POST", jsonType, "", 400, "single JSON object"},
		{"broken JSON", "POST", jsonType, `{"faculty":`, 400, "single JSON object"},
		{"array", "POST", jsonType, `[]`, 400, "single JSON object"},
		{"two objects", "POST", jsonType, validBody + validBody, 400, "single JSON object"},
		{"trailing junk", "POST", jsonType, validBody + "x", 400, "single JSON object"},
		{"unknown field", "POST", jsonType, `{"name":"Sam"}`, 400, "unknown field"},
		{"wrong type", "POST", jsonType, `{"year":2}`, 400, "year has the wrong type"},
		{"unknown value", "POST", jsonType, strings.Replace(validBody, "humanities", "magic", 1), 400, "faculty has an unknown value"},
		{"exactly at the size limit", "POST", jsonType, padTo(maxBodyBytes), 200, `"likely"`},
		{"one byte over the limit", "POST", jsonType, padTo(maxBodyBytes + 1), 413, "larger than"},
		{"oversized and not JSON", "POST", jsonType, strings.Repeat("a", maxBodyBytes+1), 413, "larger than"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			request := httptest.NewRequest(test.method, "/api/check", strings.NewReader(test.body))
			if test.contentType != "" {
				request.Header.Set("Content-Type", test.contentType)
			}
			response := httptest.NewRecorder()

			Handler(response, request)

			if response.Code != test.status {
				t.Fatalf("status = %d, want %d; body %s", response.Code, test.status, response.Body)
			}
			if !strings.Contains(response.Body.String(), test.contains) {
				t.Errorf("body %s does not contain %q", response.Body, test.contains)
			}
			if !json.Valid(response.Body.Bytes()) {
				t.Errorf("body is not JSON: %s", response.Body)
			}
			if test.status == http.StatusMethodNotAllowed && response.Header().Get("Allow") != "POST" {
				t.Errorf("Allow header = %q", response.Header().Get("Allow"))
			}
		})
	}
}
