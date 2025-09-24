package auth

import (
	"context"
	"fmt"
	"google-meeting-scheduler/config"
	"net/http"

	"golang.org/x/oauth2"
)

var Token *oauth2.Token

func LoginHandler(w http.ResponseWriter, r *http.Request) {
	url := config.GoogleOAuthConfig.AuthCodeURL("state-token", oauth2.AccessTypeOffline)
	http.Redirect(w, r, url, http.StatusTemporaryRedirect)
}

func CallbackHandler(w http.ResponseWriter, r *http.Request) {
	code := r.URL.Query().Get("code")
	token, err := config.GoogleOAuthConfig.Exchange(context.Background(), code)
	if err != nil {
		http.Error(w, "Failed to exchange token: "+err.Error(), http.StatusInternalServerError)
		return
	}
	Token = token
	fmt.Fprintf(w, "Login successful! You can now access Drive and Calendar APIs.")
}
