package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"vyshbuild/gateway/service"
	"vyshbuild/internal/httpx"
)

func main() {
	store := httpx.NewClient(os.Getenv("STORE_URL"), "Store", 10*time.Second)
	analysis := httpx.NewClient(os.Getenv("ANALYSIS_URL"), "Analysis", 30*time.Second)
	server := gateway.New(store, analysis)
	addr := os.Getenv("LISTEN_ADDR")
	if addr == "" {
		addr = ":8080"
	}
	log.Fatal(http.ListenAndServe(addr, server.Handler()))
}