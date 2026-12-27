package main

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"dotopia/api/internal/account"
	"golang.org/x/oauth2"
)

func TestGoogleCallback(t *testing.T) {
	for _, tc := range []string{"valid", "bad state", "unverified", "duplicate"} {
		t.Run(tc, func(t *testing.T) {
			access := rand.Text()
			verify := make(chan string, 1)
			provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				if r.URL.Path == "/token" {
					verify <- r.FormValue("code_verifier")
					json.NewEncoder(w).Encode(map[string]string{"access_token": access})
					return
				}
				if r.Header.Get("Authorization") != "Bearer "+access {
					w.WriteHeader(401)
					return
				}
				json.NewEncoder(w).Encode(map[string]any{"sub": "1", "email": "Test@example.invalid", "email_verified": tc != "unverified"})
			}))
			defer provider.Close()
			issued := false
			g := googleLogin{
				config:   oauth2.Config{ClientID: rand.Text(), ClientSecret: rand.Text(), Endpoint: oauth2.Endpoint{AuthURL: provider.URL, TokenURL: provider.URL + "/token", AuthStyle: oauth2.AuthStyleInParams}},
				userInfo: provider.URL + "/info",
				identify: func(_ context.Context, sub, email string) (account.User, error) {
					if email != "test@example.invalid" || sub != "1" {
						t.Fatal("bad profile")
					}
					if tc == "duplicate" {
						return account.User{}, account.ErrConflict
					}
					return account.User{ID: 1, Email: email}, nil
				},
				issue: func(http.ResponseWriter, *http.Request, account.User) error { issued = true; return nil },
			}
			mux := http.NewServeMux()
			g.routes(mux)
			w := httptest.NewRecorder()
			mux.ServeHTTP(w, httptest.NewRequest("GET", origin+"/api/auth/google/start", nil))
			redirect, err := url.Parse(w.Header().Get("Location"))
			if err != nil || redirect.Query().Get("code_challenge_method") != "S256" {
				t.Fatal("missing PKCE")
			}
			state := redirect.Query().Get("state")
			if tc == "bad state" {
				state = rand.Text()
			}
			req := httptest.NewRequest("GET", origin+"/api/auth/google/callback?code="+rand.Text()+"&state="+state, nil)
			req.AddCookie(w.Result().Cookies()[0])
			w = httptest.NewRecorder()
			mux.ServeHTTP(w, req)
			if issued != (tc == "valid") || w.Code != 303 || w.Result().Cookies()[0].MaxAge >= 0 {
				t.Fatal("unexpected callback")
			}
			if tc == "bad state" {
				if len(verify) != 0 {
					t.Fatal("state accepted")
				}
			} else if len(verify) != 1 || oauth2.S256ChallengeFromVerifier(<-verify) != redirect.Query().Get("code_challenge") {
				t.Fatal("wrong verifier")
			}
			if (tc == "duplicate") != strings.Contains(w.Header().Get("Location"), "conflict") {
				t.Fatal("bad redirect")
			}
		})
	}
}

func TestGoogleDisabled(t *testing.T) {
	mux := http.NewServeMux()
	googleLogin{}.routes(mux)
	for _, path := range []string{"start", "callback"} {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest("GET", origin+"/api/auth/google/"+path, nil))
		if w.Code != 404 {
			t.Fatal("provider not configured")
		}
	}
}
