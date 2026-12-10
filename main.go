package main

import (
	"encoding/json"
	"log"
	"net/http"
)

type winProbRequest struct {
	PlayerCards []Card `json:"playerCards"`
	Talon       []Card `json:"talon"`
	NoOfPlayers int    `json:"noOfPlayers"`
}

type winProbResponse struct {
	WinProbability float64 `json:"winProbability"`
}

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{
			"status": "Texas Hold'em Backend is running",
		})
	})

	mux.HandleFunc("/api/win-prob", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var req winProbRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid JSON: "+err.Error(), http.StatusBadRequest)
			return
		}

		probability, err := calcWinProb(req.PlayerCards, req.Talon, req.NoOfPlayers)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		writeJSON(w, http.StatusOK, winProbResponse{WinProbability: probability})
	})

	log.Println("Texas Hold'em Backend started on port 8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
