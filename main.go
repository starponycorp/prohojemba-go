package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"prohojemba-go/internal/config"
)

func main() {
	// Check if config file path is provided as command line argument
	if len(os.Args) < 2 {
		log.Fatal("Usage: go run main.go <config_file_path>")
	}

	configFilePath := os.Args[1]
	fmt.Printf("Using config file: %s\n", configFilePath)

	conf, err := config.LoadConfig(configFilePath)
	if err != nil {
		log.Fatal("[ERROR] loading config file:", err)
	}

	// Create HTTP server with one endpoint
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		fmt.Fprintf(w, "Hello, World!")
	})

	fmt.Printf("Server starting on %s\n", conf.Listen)
	log.Fatal(http.ListenAndServe(conf.Listen, nil))
}
