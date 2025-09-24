package main

import (
	"google-meeting-scheduler/api"
	"log"
	"net/http"

	"github.com/gorilla/mux"
)

func main() {
	r := mux.NewRouter()

	// Auth routes
	r.HandleFunc("/auth/login", api.LoginHandler).Methods("GET")
	r.HandleFunc("/auth/callback", api.CallbackHandler).Methods("GET")

	// Drive routes
	r.HandleFunc("/drive/files", api.ListFilesHandler).Methods("GET")
	r.HandleFunc("/drive/process", api.ProcessFileHandler).Methods("GET")

	// Calendar route
	r.HandleFunc("/calendar/add", api.AddMeetingHandler).Methods("GET")

	log.Println("Server running at http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}
