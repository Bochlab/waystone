// Package httpjson handles the API's JSON envelope and strict request decoding.
package httpjson

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
)

// ServerFailure is all a client learns about an unexpected error. The log has more.
const ServerFailure = "Something failed on the server. Try again. If it happens again, check the Waystone log."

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
	err := decoder.Decode(&v)
	if err == nil && v != nil {
		err = decoder.Decode(new(any))
		if err == io.EOF {
			return true
		}
	}
	if limit, ok := errors.AsType[*http.MaxBytesError](err); ok {
		Error(w, http.StatusRequestEntityTooLarge, fmt.Sprintf("Request too large. Send at most %d bytes of JSON.", limit.Limit))
	} else {
		Error(w, http.StatusBadRequest, "Expected a single JSON object with valid fields.")
	}
	return false
}
