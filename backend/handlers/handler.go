package handlers

import (
	asciiart "ascii-art-web/backend/ascii-art"
	"encoding/json"
	"net/http"
)

/*
Creating the new structure for the JSON body,
which will help us to divide the choice and text
*/
type SubmitRequest struct {
	Text   string `json:"text"`
	Choice string `json:"choice"`
}

/* package http in its own handles each request in the new goroutine
that is why no need to add the work with the goroutines and channels there
*/

func HandlerSubmit(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost { //important check for the method used to send request. we accept only POST
		http.Error(w, "Method is not allowed", http.StatusBadRequest)
		return
	}

	var req SubmitRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil { //decoding JSON into req's fields
		http.Error(w, "Invalid input", http.StatusBadRequest)
		return
	}

	if req.Text == "" || req.Choice == "" { //if input or banner is empty request shuts down
		http.Error(w, "Invalid input", http.StatusNotFound)
		return
	}

	filename := req.Choice //defining the choice of user

	symbols, err := asciiart.FileRead(filename) //getting the result of parsing the symbols from the file

	if err != nil { //checking for the error from parsing
		http.Error(w, "Internal Error", http.StatusInternalServerError)
		return
	}

	result := asciiart.PrintAscii(req.Text, symbols) //getting the strung result for output

	w.Header().Set("Content-Type", "application/json") //telling browser that we are sending an answer in json format

	json.NewEncoder(w).Encode(map[string]string{ //encoding the result into json format, where key is string "result" and value is our actual result
		"result": result,
	})

}
