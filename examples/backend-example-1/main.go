package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {

	const port string = "8081"
	const backendName string = "backend-1"

	mux := http.NewServeMux()

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}

		// Simulate 2-second processing time
		// time.Sleep(500 * time.Millisecond)
		// time.Sleep(2 * time.Second)
		fmt.Fprintf(w, "Hello from %s (%s)\n", backendName, port)
	})

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, "ok")
	})

	log.Println(backendName + " running on :" + port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
