package handlers

import (
	asciiart "ascii-art-web/backend/ascii-art"
	"encoding/json"
	"net/http"
)

type SubmitRequest struct {
	Text   string //`json: "text"`
	Choice string //`json: "choice"`
}

func HandlerSubmit(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method is not allowed", http.StatusBadRequest)
		return
	}

	var req SubmitRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid input", http.StatusBadRequest)
		return
	}

	filename := req.Choice

	symbols, err := asciiart.FileRead(filename)

	if err != nil {
		http.Error(w, "Internal Error", http.StatusInternalServerError)
		return
	}

	result := asciiart.PrintAscii(req.Text, symbols)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"result": result,
	})

}
