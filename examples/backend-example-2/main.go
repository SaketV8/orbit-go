package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {

	const port string = "8082"
	const backendName string = "backend-2"

	mux := http.NewServeMux()

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		fmt.Fprintf(w, "Hello from %s (%s)\n", backendName, port)
	})

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		// time.Sleep(2 * time.Second)
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, "ok")
	})

	log.Println(backendName + " running on :" + port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
