package main

import (
	"context"
	"dotopia/api/internal/account"
	"dotopia/api/internal/floor"
	"dotopia/api/internal/mysqlstore"
	"io"
	"log"
	"net/http"
	"os"
	"time"

	"golang.org/x/oauth2"
)

func routes(plan floor.Plan, verify verifyPlayer) *http.ServeMux {
	mux := http.NewServeMux()
	room := newOffice(plan)
	room.verify = verify
	room.voice = issuer{key: os.Getenv("DOTOPIA_LK_KEY"), secret: os.Getenv("DOTOPIA_LK_SECRET")}
	mux.Handle("GET /api/office", room)
	rooms := roomHandler(plan, verify, room.voice)
	mux.HandleFunc("GET /api/rooms/{room}/socket", rooms)
	mux.HandleFunc(guestSocket, rooms)
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		io.WriteString(w, `{"status":"ok"}`)
	})
	return mux
}

func main() {
	data, err := os.ReadFile("/office.tmj")
	if err != nil {
		log.Fatal(err)
	}
	plan, err := parseMap(data)
	if err != nil {
		log.Fatal(err)
	}
	store, err := mysqlstore.Open(context.Background(), os.Getenv("MYSQL_PASSWORD"))
	if err != nil {
		log.Fatal("database initialization failed")
	}
	defer store.Close()
	accounts, err := account.New(store)
	if err != nil {
		log.Fatal("account initialization failed")
	}
	updates := &inboxUpdates{}
	directory := spaces{updates: updates, store: store, current: func(r *http.Request) (account.User, error) {
		return accounts.Current(r.Context(), tokenOf(r))
	}}
	mux := routes(plan, directory.verify)
	directory.endpoints(mux)
	messages{groups: store, updates: updates, store: store, current: directory.current}.endpoints(mux)
	login := auth{service: accounts}
	login.endpoints(mux)
	googleLogin{
		config: oauth2.Config{
			ClientID:     os.Getenv("DOTOPIA_GOOGLE_CLIENT_ID"),
			ClientSecret: os.Getenv("DOTOPIA_GOOGLE_CLIENT_SECRET"),
			RedirectURL:  origin + "/api/auth/google/callback",
			Scopes:       []string{"openid", "email"},
			Endpoint:     oauth2.Endpoint{AuthURL: "https://accounts.google.com/o/oauth2/v2/auth", TokenURL: "https://oauth2.googleapis.com/token", AuthStyle: oauth2.AuthStyleInParams},
		},
		userInfo: "https://openidconnect.googleapis.com/v1/userinfo",
		identify: store.Google, issue: login.issue,
	}.routes(mux)
	server := http.Server{Addr: ":8080", Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	log.Fatal(server.ListenAndServe())
}
