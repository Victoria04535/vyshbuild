package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"vyshbuild/analysis/service"
	"vyshbuild/internal/domain"
	"vyshbuild/internal/httpx"
	"vyshbuild/internal/storage"
)

func main() {
	reports, err := storage.NewJSON[domain.Report](os.Getenv("DATA_DIR"))
	if err != nil {
		log.Fatal(err)
	}
	artifacts := analysis.NewStoreClient(httpx.NewClient(os.Getenv("STORE_URL"), "Store", 10*time.Second))
	service := analysis.NewService(artifacts, reports)
	log.Fatal(http.ListenAndServe(":8082", analysis.Handler(service)))
}