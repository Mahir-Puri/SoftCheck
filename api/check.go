// Package handler holds the Vercel function served at /api/check.
package handler

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"strings"

	"softcheck/eligibility"
)

// maxBodyBytes is far above what a full set of answers needs.
const maxBodyBytes = 4096

// checker is built once per function instance from the embedded JSON.
var checker, checkerErr = eligibility.Default()

// Handler answers POST /api/check: it reads the form answers, asks the
// eligibility package to group the awards and writes the groups as JSON.
// Answers are never logged or stored.
func Handler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		writeError(w, http.StatusMethodNotAllowed, "use POST")
		return
	}
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		writeError(w, http.StatusUnsupportedMediaType, "Content-Type must be application/json")
		return
	}
	answers, status, message := readAnswers(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	if message != "" {
		writeError(w, status, message)
		return
	}
	if checkerErr != nil {
		writeError(w, http.StatusInternalServerError, "award data could not be loaded")
		return
	}
	results, err := checker.Check(answers)
	var invalid eligibility.InvalidAnswersError
	if errors.As(err, &invalid) {
		writeError(w, http.StatusBadRequest, invalid.Message)
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "the check failed")
		return
	}
	writeJSON(w, http.StatusOK, results)
}

// readAnswers decodes exactly one JSON object from the request body. On
// failure it returns the HTTP status and message to send; the message is
// empty when the answers were read.
func readAnswers(body io.Reader) (eligibility.Answers, int, string) {
	answers := eligibility.Answers{}

	// Read everything first, so an oversized body is reported as oversized
	// even when it is not JSON at all.
	data, err := io.ReadAll(body)
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		return answers, http.StatusRequestEntityTooLarge, fmt.Sprintf("request body is larger than %d bytes", maxBodyBytes)
	}
	if err != nil {
		return answers, http.StatusBadRequest, "request body could not be read"
	}

	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	err = decoder.Decode(&answers)
	if err == nil {
		// Anything after the first object means the body is not what it claims.
		if _, extra := decoder.Token(); errors.Is(extra, io.EOF) {
			return answers, http.StatusOK, ""
		}
		return answers, http.StatusBadRequest, "request body must be a single JSON object"
	}

	var wrongType *json.UnmarshalTypeError
	if errors.As(err, &wrongType) && wrongType.Field != "" {
		return answers, http.StatusBadRequest, wrongType.Field + " has the wrong type"
	}
	if strings.HasPrefix(err.Error(), "json: unknown field") {
		return answers, http.StatusBadRequest, "request body has an unknown field"
	}
	return answers, http.StatusBadRequest, "request body must be a single JSON object"
}

// writeError sends a JSON body of the form {"error": "..."} with the given
// status, which is the shape the web form reads.
func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

// writeJSON sends a value as the whole response. Responses depend on personal
// answers, so they are marked not to be cached.
func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(status)
	// The status is already sent, so a failed write has no one to report to.
	_ = json.NewEncoder(w).Encode(value)
}
