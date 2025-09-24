package api

import (
	"google-meeting-scheduler/auth"
	"net/http"
)

func LoginHandler(w http.ResponseWriter, r *http.Request) {
	auth.LoginHandler(w, r)
}

func CallbackHandler(w http.ResponseWriter, r *http.Request) {
	auth.CallbackHandler(w, r)
}
