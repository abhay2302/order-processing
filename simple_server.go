package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		html := `<!DOCTYPE html>
<html>
<head><title>Order Processing System - Test</title></head>
<body>
<h1>Order Processing System</h1>
<p>Server is running successfully!</p>
<p>This is a simplified version to test connectivity.</p>
<button onclick="fetch('/test').then(r=>r.json()).then(d=>alert(JSON.stringify(d)))">Test API</button>
</body>
</html>`
		w.Write([]byte(html))
	})

	http.HandleFunc("/test", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		response := map[string]string{
			"status": "success",
			"message": "API is working!",
		}
		json.NewEncoder(w).Encode(response)
	})

	fmt.Println("Starting simple server on http://localhost:8080")
	fmt.Println("Open your browser to http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}