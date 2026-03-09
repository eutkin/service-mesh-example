package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		fmt.Println("$PORT must be set")
		os.Exit(1)
	}
	endpoint := os.Getenv("ENDPOINT")
	if endpoint == "" {
		fmt.Println("Warning: ENDPOINT environment variable is not set")
		os.Exit(1)
	}

	client := &http.Client{
		Timeout: 5 * time.Second,
	}

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		resp, err := client.Get(endpoint)
		if err != nil {
			http.Error(w, fmt.Sprintf("Error calling endpoint: %v", err), http.StatusBadGateway)
			return
		}
		defer resp.Body.Close()

		// Копируем статус код от целевого сервиса
		w.WriteHeader(resp.StatusCode)

		// Копируем тело ответа
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			http.Error(w, fmt.Sprintf("Error reading response: %v", err), http.StatusInternalServerError)
			return
		}

		fmt.Fprint(w, string(body))
	})

	fmt.Println("Starting server on " + port + " port.")
	err := http.ListenAndServe(":"+port, nil)
	if err != nil {
		fmt.Printf("Error starting server: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("Finished server on " + port + " port.")
}
