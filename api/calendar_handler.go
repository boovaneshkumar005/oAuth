package api

import (
	"encoding/json"
	"google-meeting-scheduler/auth"
	"google-meeting-scheduler/calendar"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// AddMeetingHandler handles /calendar/add
func AddMeetingHandler(w http.ResponseWriter, r *http.Request) {
	if auth.Token == nil {
		http.Error(w, "User not authenticated", http.StatusUnauthorized)
		return
	}

	// Parse query params
	title := r.URL.Query().Get("title")
	startRaw := r.URL.Query().Get("start")
	endRaw := r.URL.Query().Get("end")

	if title == "" || startRaw == "" || endRaw == "" {
		http.Error(w, "title, start, end query parameters required", http.StatusBadRequest)
		return
	}

	// URL-decode start/end times
	startStr, err := url.QueryUnescape(startRaw)
	if err != nil {
		http.Error(w, "Invalid start time", http.StatusBadRequest)
		return
	}
	endStr, err := url.QueryUnescape(endRaw)
	if err != nil {
		http.Error(w, "Invalid end time", http.StatusBadRequest)
		return
	}

	startStr = strings.ReplaceAll(startStr, " ", "+")
	endStr = strings.ReplaceAll(endStr, " ", "+")
	// Parse times
	startTime, err := time.Parse(time.RFC3339, startStr)
	if err != nil {
		http.Error(w, "Invalid start time format, must be RFC3339", http.StatusBadRequest)
		return
	}
	endTime, err := time.Parse(time.RFC3339, endStr)
	if err != nil {
		http.Error(w, "Invalid end time format, must be RFC3339", http.StatusBadRequest)
		return
	}

	// Create calendar service with fresh token
	calService, err := calendar.NewCalendarService()
	if err != nil {
		http.Error(w, "Failed to create calendar service: "+err.Error(), http.StatusInternalServerError)
		return
	}

	event, err := calService.AddMeeting(title, startTime, endTime)
	if err != nil {
		http.Error(w, "Failed to add meeting: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Return JSON response
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"title": title,
		"start": startTime.Format(time.RFC3339),
		"end":   endTime.Format(time.RFC3339),
		"link":  event.HtmlLink,
	})
}
