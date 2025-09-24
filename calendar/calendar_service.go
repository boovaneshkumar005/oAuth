package calendar

import (
	"context"
	"fmt"
	"google-meeting-scheduler/auth"
	"google-meeting-scheduler/config"
	"time"

	"google.golang.org/api/calendar/v3"
	"google.golang.org/api/option"
)

type CalendarService struct {
	svc *calendar.Service
}

func NewCalendarService() (*CalendarService, error) {
	ctx := context.Background()

	// Create a new HTTP client using the fresh token
	client := config.GoogleOAuthConfig.Client(ctx, auth.Token)

	// Pass the client to the Calendar service
	srv, err := calendar.NewService(ctx, option.WithHTTPClient(client))
	if err != nil {
		return nil, fmt.Errorf("failed to create calendar service: %v", err)
	}

	return &CalendarService{svc: srv}, nil
}

func (c *CalendarService) AddMeeting(title string, startTime, endTime time.Time) (*calendar.Event, error) {
	event := &calendar.Event{
		Summary: title,
		Start: &calendar.EventDateTime{
			DateTime: startTime.Format(time.RFC3339),
			TimeZone: "Asia/Kolkata",
		},
		End: &calendar.EventDateTime{
			DateTime: endTime.Format(time.RFC3339),
			TimeZone: "Asia/Kolkata",
		},
	}
	// fmt.Println("Token scopes:", auth.Token.Extra("scope"))
	// // Optional: get list of calendars to confirm 'primary' is correct
	// calendarList, err := c.svc.CalendarList.List().Do()
	// if err != nil {
	// 	return nil, fmt.Errorf("unable to list calendars: %v", err)
	// }
	// for _, cal := range calendarList.Items {
	// 	fmt.Printf("Calendar: %s, ID: %s\n", cal.Summary, cal.Id)
	// }

	createdEvent, err := c.svc.Events.Insert("primary", event).Do()
	if err != nil {
		return nil, fmt.Errorf("unable to create event: %v", err)
	}

	fmt.Printf("Event created: %s\nCalendarID: %s\nStart: %s\nEnd: %s\n",
		createdEvent.HtmlLink, createdEvent.ICalUID, createdEvent.Start.DateTime, createdEvent.End.DateTime)

	return createdEvent, nil

}

// Utility function to parse RFC3339 time
func ParseTime(s string) (time.Time, error) {
	return time.Parse(time.RFC3339, s)
}
