package handlers

import (
	"encoding/json"
	"net/http"
)

type HealthResponse struct {
	Status  string `json:"status"`
	Message string `json:"message"`
}

func HealthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	response := HealthResponse{
		Status:  "success",
		Message: "Server is healthy now",
	}
	// byteData, err := json.Marshal(response)
	err := json.NewEncoder(w).Encode(response)
	if err != nil {
		// log.Fatal(err) -> internally calls os.Exit(1). This terminates the entire application.

		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	// w.Write(byteData) -> due to NewEncoder this is not required
}
