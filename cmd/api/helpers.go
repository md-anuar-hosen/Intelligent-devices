package main

import (
	"encoding/json"
	"net/http"
)

func writeJSON(w http.ResponseWriter, status int, data any, headers http.Header) {
	js, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		http.Error(w, "unable to marshal JSON", http.StatusInternalServerError)
		return
	}

	for key, value := range headers {
		w.Header()[key] = value
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	w.Write(js)
}
