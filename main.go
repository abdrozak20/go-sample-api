package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

// Struct untuk response JSON
type Message struct {
	Status  string `json:"status"`
	Message string `json:"message"`
}

// Handler untuk endpoint "/"
func homeHandler(w http.ResponseWriter, r *http.Request) {
	response := Message{Status: "success", Message: "Hello bro, Go API is running nih"}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func main() {
	http.HandleFunc("/", homeHandler)

	fmt.Println("Server running on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
