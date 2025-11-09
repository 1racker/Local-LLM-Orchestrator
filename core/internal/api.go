package main

import (
	"encoding/json"
	"net/http"
)

type TaskRequest struct {
	Input string `json:"input"`
}

type TaskResponse struct {
	Output string `json:"output"`
}

func handleTask(w http.ResponseWriter, r *http.Request) {
	var req TaskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	resp, err := callAI(req.Input)
	if err != nil {
		http.Error(w, "AI service error", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(TaskResponse{Output: resp})
}