package api

import (
	"fmt"
	"google-meeting-scheduler/auth"
	"google-meeting-scheduler/calendar"
	"google-meeting-scheduler/drive"
	"google-meeting-scheduler/utils"
	"net/http"
)

// List files from Google Drive
func ListFilesHandler(w http.ResponseWriter, r *http.Request) {
	if auth.Token == nil {
		http.Error(w, "User not authenticated", http.StatusUnauthorized)
		return
	}
	driveService, err := drive.NewDriveService()
	if err != nil {
		http.Error(w, "Failed to create Drive service: "+err.Error(), http.StatusInternalServerError)
		return
	}
	files, err := driveService.ListFiles()
	if err != nil {
		http.Error(w, "Failed to list files: "+err.Error(), http.StatusInternalServerError)
		return
	}
	for _, f := range files {
		fmt.Fprintf(w, "Name: %s, ID: %s\n", f.Name, f.Id)
	}
}

// Process selected file to add meetings
func ProcessFileHandler(w http.ResponseWriter, r *http.Request) {
	if auth.Token == nil {
		http.Error(w, "User not authenticated", http.StatusUnauthorized)
		return
	}

	fileId := r.URL.Query().Get("fileId")
	if fileId == "" {
		http.Error(w, "fileId query parameter required", http.StatusBadRequest)
		return
	}

	// Drive service
	driveService, _ := drive.NewDriveService()
	content, err := driveService.ReadFile(fileId)
	if err != nil {
		http.Error(w, "Failed to read file: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Parse meetings
	meetings, err := utils.ParseCSV(content)
	if err != nil {
		http.Error(w, "Failed to parse file: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Calendar service
	calService, _ := calendar.NewCalendarService()
	for _, m := range meetings {
		calService.AddMeeting(m.Title, m.StartTime, m.EndTime)
		fmt.Fprintf(w, "Added meeting: %s\n", m.Title)
	}
}
