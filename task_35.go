package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type SyncTask struct {
	ID        string `json:"id"`
	Action    string `json:"action"`
	Timestamp int64  `json:"timestamp"`
}

func processSyncTasks(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var tasks []SyncTask
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&tasks); err != nil {
		http.Error(w, "invalid JSON payload", http.StatusBadRequest)
		return
	}
	for _, task := range tasks {
		fmt.Printf("processing sync task %s: %s\n", task.ID, task.Action)
	}
	w.WriteHeader(http.StatusNoContent)
}

func main() {}
