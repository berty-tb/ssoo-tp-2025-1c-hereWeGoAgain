package jsonR

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
)

func RespondWithError(w http.ResponseWriter, code int, message string) {
	if code > 499 {
		slog.Error(fmt.Sprintf("Responding with 5XX error: %v", message))
	}

	RespondWithJSON(w, code, map[string]string{"error": message})
}

func RespondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	dat, err := json.Marshal(payload)
	if err != nil {
		slog.Error(fmt.Sprintf("Failed to marshal JSON response: %v. Error: %v", payload, err))
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json") // Mejor usar Set para evitar duplicados
	w.WriteHeader(code)
	_, err = w.Write(dat)
	if err != nil {
		fmt.Errorf("Failed to write JSON response: %v", err)
	}
}
