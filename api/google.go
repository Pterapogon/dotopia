package main

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"dotopia/api/internal/account"
	"golang.org/x/oauth2"
)

const flowCookie = "__Host-dotopia-google"

type googleLogin struct {
	config   oauth2.Config
	userInfo string
	identify func(context.Context, string, string) (account.User, error)
	issue    func(http.ResponseWriter, *http.Request, account.User) error
}

func (g googleLogin) routes(mux *http.ServeMux) {
	enabled := g.config.ClientID != "" && g.config.ClientSecret != ""
	mux.HandleFunc("GET /api/auth/providers", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]bool{"google": enabled})
	})
	if !enabled {
		return
	}
	mux.HandleFunc("GET /api/auth/google/start", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		state, verifier := rand.Text(), oauth2.GenerateVerifier()
		http.SetCookie(w, cookie(flowCookie, state+"."+verifier, 600))
		http.Redirect(w, r, g.config.AuthCodeURL(state, oauth2.S256ChallengeOption(verifier)), http.StatusFound)
	})
	mux.HandleFunc("GET /api/auth/google/callback", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Referrer-Policy", "no-referrer")
		http.SetCookie(w, cookie(flowCookie, "", -1))
		dest := "/"
		if err := g.complete(w, r); err != nil {
			dest = "/?login=failed"
			if errors.Is(err, account.ErrConflict) {
				dest = "/?login=conflict"
			}
		}
		http.Redirect(w, r, dest, http.StatusSeeOther)
	})
}

func (g googleLogin) complete(w http.ResponseWriter, r *http.Request) error {
	c, err := r.Cookie(flowCookie)
	if err != nil {
		return account.ErrDenied
	}
	state, verifier, ok := strings.Cut(c.Value, ".")
	query := r.URL.Query()
	if !ok || state == "" || state != query.Get("state") || verifier == "" || query.Get("code") == "" || query.Get("error") != "" {
		return account.ErrDenied
	}
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	access, err := g.config.Exchange(ctx, query.Get("code"), oauth2.VerifierOption(verifier))
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, g.userInfo, nil)
	if err != nil {
		return err
	}
	resp, err := g.config.Client(ctx, access).Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	var profile struct {
		Subject  string `json:"sub"`
		Email    string `json:"email"`
		Verified bool   `json:"email_verified"`
	}
	if resp.StatusCode != 200 || json.NewDecoder(io.LimitReader(resp.Body, 16384)).Decode(&profile) != nil || !profile.Verified || profile.Subject == "" || len(profile.Subject) > 255 {
		return account.ErrDenied
	}
	email, err := account.Address(profile.Email)
	if err != nil {
		return err
	}
	u, err := g.identify(ctx, profile.Subject, email)
	if err != nil {
		return err
	}
	return g.issue(w, r, u)
}
