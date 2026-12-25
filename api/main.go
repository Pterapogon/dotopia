package main

import (
	"dotopia/api/internal/floor"
	"io"
	"log"
	"net/http"
	"os"
	"time"
)

func routes(plan floor.Plan) http.Handler {
	mux := http.NewServeMux()
	room := newOffice(plan)
	room.voice = issuer{key: os.Getenv("DOTOPIA_LK_KEY"), secret: os.Getenv("DOTOPIA_LK_SECRET")}
	mux.Handle("GET /api/office", room)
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
	server := http.Server{Addr: ":8080", Handler: routes(plan), ReadHeaderTimeout: 5 * time.Second}
	log.Fatal(server.ListenAndServe())
}
