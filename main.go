package main

import (
	"ascii-art-web/backend/handlers"
	"net/http"
)

func main() {
	http.HandleFunc("/submit", handlers.HandlerSubmit)

	http.Handle("/", http.FileServer(http.Dir("./frontend")))

	if err := http.ListenAndServe(":8080", nil); err != nil {
		return
	}

}
