package main

import (
	"encoding/json"
	"log"
	"net/http"
)

type Request struct {
	Players []Player `json:"players"`
}

type Response struct {
	MinPot int    `json:"minPot,omitempty"`
	Error  string `json:"error,omitempty"`
}

func minPotHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(Response{
			Error: "Only POST requests are allowed",
		})
		return
	}

	var request Request

	err := json.NewDecoder(r.Body).Decode(&request)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(Response{
			Error: "Invalid JSON",
		})
		return
	}

	minPot, err := calcMinPot(request.Players)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(Response{
			Error: err.Error(),
		})
		return
	}

	json.NewEncoder(w).Encode(Response{
		MinPot: minPot,
	})
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(map[string]string{
		"status": "Texas Hold'em Backend is running",
	})
}

func main() {
	http.HandleFunc("/health", healthHandler)
	http.HandleFunc("/api/min-pot", minPotHandler)

	log.Println("Texas Hold'em Backend started on port 8080")

	log.Fatal(http.ListenAndServe(":8080", nil))
}
