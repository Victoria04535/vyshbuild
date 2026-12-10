package main

import (
	"log"
	"net/http"
	"os"

	"vyshbuild/store/service"
)

func main() {
	repository, err := store.NewRepository(os.Getenv("DATA_DIR"))
	if err != nil {
		log.Fatal(err)
	}
	log.Fatal(http.ListenAndServe(":8081", store.Handler(repository)))
}