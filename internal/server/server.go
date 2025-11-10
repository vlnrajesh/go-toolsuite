package server

import (
	"encoding/json"
	"fmt"
	"go-toolsuite/internal/syswatch"
	"log"
	"net/http"
)

func StartServer(port int) {
	http.HandleFunc("/syswatch", handleSysWatch)
	addr := fmt.Sprintf(":%d", port)
	log.Printf("🚀 Starting Go Utility API Server on %s\n", addr)
	log.Fatal(http.ListenAndServe(addr, nil))
}

func handleSysWatch(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	stats, err := syswatch.GetSystemStats()
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to get system stats: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(stats)
}
