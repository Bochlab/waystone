// Package httpjson handles the API's JSON envelope and strict request decoding.
package httpjson

import (
	"encoding/json"
	"io"
	"net/http"
)

func Write(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func Error(w http.ResponseWriter, status int, message string) {
	Write(w, status, map[string]string{"error": message})
}

func Read[T any](w http.ResponseWriter, r *http.Request, v *T) bool {
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if decoder.Decode(&v) != nil || v == nil || decoder.Decode(new(any)) != io.EOF {
		Error(w, http.StatusBadRequest, "Expected a single JSON object with valid fields.")
		return false
	}
	return true
}
