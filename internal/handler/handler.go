package handler

import (
	"encoding/json"
	// "log"
	"net/http"

	"github.com/saketV8/orbit-go/internal/backend"
	"github.com/saketV8/orbit-go/internal/logger"
	"github.com/saketV8/orbit-go/internal/server"
	"github.com/saketV8/orbit-go/internal/utils"
)

var log = logger.NewLog("")

type BackendStruct struct {
	URL    string `json:"url"`
	Weight int32  `json:"weight"`
}

func AddBackendHandler(server *server.Server) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		jsonResponse := utils.WriteJsonResponse

		if r.Method != http.MethodPost {
			// http.Error(w, "POST request required !!", http.StatusMethodNotAllowed)
			jsonResponse(w, http.StatusMethodNotAllowed, map[string]string{
				"error": "POST request required !!",
			})
			log.Println("Error:", "POST request required !!")
			return
		}

		// getin g the payload from the post request body
		var Body BackendStruct
		err := json.NewDecoder(r.Body).Decode(&Body)
		if err != nil {
			// http.Error(w, "Invalid Post Payload data", http.StatusBadRequest)
			jsonResponse(w, http.StatusBadRequest, map[string]string{
				"error": "Invalid Post Payload data",
			})
			log.Println("Error:", err)
			return
		}

		// now we can use this <Body>
		err = server.ServerPool.AddBackend(backend.NewBackendWithWeight(Body.URL, Body.Weight))
		if err != nil {
			// http.Error(w, err.Error(), http.StatusBadRequest)
			jsonResponse(w, http.StatusBadRequest, map[string]string{
				"error": err.Error(),
			})
			log.Println("Error:", err)
			return
		}

		// send respose
		// w.Header().Set("Content-Type", "application/json")
		// json.NewEncoder(w).Encode(map[string]string{
		// 	"message": "New Backend Added Successfully",
		// 	"Backend": Body.URL,
		// })
		jsonResponse(w, http.StatusOK, map[string]string{
			"message": "New Backend Added Successfully",
			"Backend": Body.URL,
		})
	}
}

func DeleteBackendHandler(server *server.Server) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		jsonResponse := utils.WriteJsonResponse

		if r.Method != http.MethodPost {
			// http.Error(w, "POST request required !!", http.StatusMethodNotAllowed)
			jsonResponse(w, http.StatusMethodNotAllowed, map[string]string{
				"error": "POST request required !!",
			})
			log.Println("Error:", "POST request required !!")
			return
		}

		// getin g the payload from the post request body
		var Body BackendStruct
		err := json.NewDecoder(r.Body).Decode(&Body)
		if err != nil {
			// http.Error(w, "Invalid Post Payload data", http.StatusBadRequest)
			jsonResponse(w, http.StatusBadRequest, map[string]string{
				"error": "Invalid Post Payload data",
			})
			log.Println("Error:", err)
			return
		}

		// now we can use this <Body>
		err = server.ServerPool.RemoveBackend(backend.NewBackend(Body.URL))
		if err != nil {
			// http.Error(w, err.Error(), http.StatusBadRequest)
			jsonResponse(w, http.StatusBadRequest, map[string]string{
				"error": err.Error(),
			})
			log.Println("Error:", err)
			return
		}

		// send respose
		// w.Header().Set("Content-Type", "application/json")
		// json.NewEncoder(w).Encode(map[string]string{
		// 	"message": "Backend Deleted Successfully",
		// 	"Backend": Body.URL,
		// })
		jsonResponse(w, http.StatusOK, map[string]string{
			"message": "Backend Deleted Successfully",
			"Backend": Body.URL,
		})
	}
}
