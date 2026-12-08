package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/monika14r-m/NYX/internal/nyx"
)

func main() {
	dataFile := os.Getenv("NYX_DATA_FILE")
	if dataFile == "" {
		dataFile = filepath.Join("data", "nyx.json")
	}
	store, err := nyx.OpenStore(dataFile)
	if err != nil {
		log.Fatalf("open NYX store: %v", err)
	}

	addr := os.Getenv("NYX_ADDR")
	if addr == "" {
		addr = ":8080"
	}
	server := &http.Server{
		Addr:              addr,
		Handler:           nyx.NewHandler(store),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	log.Printf("NYX API listening on %s", addr)
	log.Fatal(server.ListenAndServe())
}

var _ = json.Valid
