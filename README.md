# Google Calendar & Drive Integration Project (Golang)

## Overview

This project demonstrates how to build a **Golang backend application** that allows users to:

1. **Sign up / Sign in with Google** using OAuth 2.0.
2. **Read files from Google Drive**.
3. **Create calendar events in Google Calendar** based on file data (like meeting schedules).
4. **Work entirely with Google APIs without a frontend or database** (for simplicity).

The application follows **clean architecture principles**, including **abstraction** and **encapsulation**, with a neat folder structure and modular API handlers.

---

## Features

* **Google OAuth 2.0 authentication**

  * Users can log in or sign up with Google.
  * OAuth scopes include:

    * `https://www.googleapis.com/auth/drive.readonly`
    * `https://www.googleapis.com/auth/calendar.events`
    * `https://www.googleapis.com/auth/userinfo.email`
    * `https://www.googleapis.com/auth/userinfo.profile`
  * Token is securely handled and used for all API calls.

* **Google Drive integration**

  * List files from a user’s Google Drive.
  * Select a file for processing (e.g., containing meeting schedule).

* **Google Calendar integration**

  * Parse meeting start and end times (RFC3339 format).
  * Create events in the user’s primary calendar.
  * Handles timezone offsets correctly (`+05:30` format).
  * Returns a direct event link for confirmation.

* **Error handling**

  * Validates RFC3339 time format.
  * Checks authentication and scope permissions.
  * Returns clear HTTP error messages.

* **Neat folder structure**

  ```
  project/
  ├── main.go             # Entry point with mux router
  ├── api/
  │   ├── auth.go         # Login and callback handlers
  │   ├── drive.go        # Drive file handlers
  │   └── calendar.go     # Calendar event handlers
  ├── config/
  │   └── config.go       # OAuth config and constants
  └── auth/
      └── auth.go         # Token storage and management
  ```

---

## Golang Concepts Used

1. **HTTP routing**

   * Using `gorilla/mux` for defining routes:

     * `/auth/login` → Initiate Google OAuth login.
     * `/auth/callback` → Receive OAuth token after user consent.
     * `/drive/files` → List files in Google Drive.
     * `/drive/process` → Read a file from Drive.
     * `/calendar/add` → Create calendar event.

2. **Abstraction and Encapsulation**

   * `CalendarService` encapsulates all Google Calendar logic.
   * `DriveService` encapsulates Google Drive logic.
   * Token handling abstracted in `auth` package.

3. **OAuth 2.0**

   * Uses `golang.org/x/oauth2` package for OAuth flows.
   * Token source is used to create authenticated HTTP clients for Google API calls.
   * Fresh token is generated after login to ensure correct scopes.

4. **Time parsing and formatting**

   * `time.Parse` and `time.Format` used to handle RFC3339 times.
   * URL-encoded times decoded safely for calendar insertion.

5. **JSON responses**

   * API returns event details in JSON.
   * Consistent error messages with proper HTTP status codes.

---

## Steps Performed in the Project

1. **Create a Go web server using mux**.
2. **Set up Google Cloud Project**

   * Enable **Drive API** and **Calendar API**.
   * Configure **OAuth consent screen**.
   * Create **OAuth client ID** with web application type.
3. **Implement login/signup with Google**

   * Redirect users to Google OAuth page.
   * Obtain OAuth token with required scopes.
4. **Access Google Drive**

   * List files from Drive using the token.
   * Process selected files.
5. **Add meetings to Google Calendar**

   * Parse start and end times from input or file.
   * Use Calendar API to insert event into primary calendar.
   * Return `HtmlLink` for verification.
6. **Handle errors and invalid inputs**

   * Invalid RFC3339 formats.
   * Missing query parameters.
   * Token scope issues.
7. **Ensure timezones and RFC3339 compliance**

   * URL-decode inputs.
   * Replace mis-encoded characters (`+` → `%2B`) if needed.

---

## Example API Calls

* **Login:**

```
GET http://localhost:8080/auth/login
```

* **Add calendar event:**

```
GET http://localhost:8080/calendar/add?title=Team%20Meeting&start=2025-09-25T11:10:00%2B05:30&end=2025-09-25T12:00:00%2B05:30
```

* **List Drive files:**

```
GET http://localhost:8080/drive/files
```

---

## Notes

* No database or frontend is needed for now. Everything works via HTTP requests.
* Always use **fresh OAuth token** after granting scopes.
* Times must be **RFC3339-compliant** (`YYYY-MM-DDTHH:MM:SS±HH:MM`) for Google Calendar events.
* Proper error messages guide the user in case of missing scopes, invalid input, or authentication issues.

---