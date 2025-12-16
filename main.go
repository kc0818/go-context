package main

import (
	"encoding/json"
	"log"
	"net/http"
	"time"
)

type HealthResponse struct {
	Status string `json:"status"`
	Time   string `json:"time"`
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context() // Context を取得

	select {
	case <-time.After(100 * time.Millisecond):
		// 処理が完了した場合
	case <-ctx.Done():
		// クライアント切断など
		http.Error(w, ctx.Err().Error(), http.StatusRequestTimeout)
		return
	}

	resp := HealthResponse{
		Status: "ok",
		Time:   time.Now().Format(time.RFC3339),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func main() {
	http.HandleFunc("/health", healthHandler)

	log.Println("server started at :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
