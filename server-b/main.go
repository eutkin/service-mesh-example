package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
)

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		_, err := io.WriteString(w, "Hello World")
		if err != nil {
			fmt.Println(err)
		}
	})
	port := os.Getenv("PORT")
	if port == "" {
		fmt.Println("$PORT must be set")
		os.Exit(1)
	}
	fmt.Println("Starting server on " + port + " port.")
	err := http.ListenAndServe(":"+port, nil)
	if err != nil {
		fmt.Printf("Error starting server: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("Finished server on " + port + " port.")
}
