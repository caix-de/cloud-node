package daemon

import (
	"encoding/json"
	"fmt"
	"net/http"

	"cloud-node/internal/ipc"
)

// newHandler returns the routes of the local API.
func newHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api", apiHandler)
	mux.HandleFunc("/health", healthHandler)
	return mux
}

func apiHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req ipc.Request
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeResponse(w, ipc.Response{Success: false, Message: "Invalid request"})
		return
	}

	writeResponse(w, handleCommand(req))
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	resetHealthCounter()
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, "OK")
}

func writeResponse(w http.ResponseWriter, resp ipc.Response) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}
