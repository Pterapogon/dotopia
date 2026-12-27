package main

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"time"

	"dotopia/api/internal/account"
)

const cookieName = "__Host-dotopia"
const origin = "https://dotopia.jp"

type auth struct{ service *account.Service }

func tokenOf(r *http.Request) string {
	c, err := r.Cookie(cookieName)
	if err != nil {
		return ""
	}
	return c.Value
}

func cookie(name, value string, age int) *http.Cookie {
	return &http.Cookie{Name: name, Value: value, Path: "/", MaxAge: age, Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode}
}

func (a auth) issue(w http.ResponseWriter, r *http.Request, u account.User) error {
	if old := tokenOf(r); old != "" {
		if err := a.service.Revoke(r.Context(), old); err != nil {
			return err
		}
	}
	value, err := a.service.Start(r.Context(), u)
	if err != nil {
		return err
	}
	http.SetCookie(w, cookie(cookieName, value, int(account.Lifetime/time.Second)))
	return nil
}

func writeUser(w http.ResponseWriter, u account.User) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(u)
}

func authFailure(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, account.ErrInvalid):
		w.WriteHeader(http.StatusBadRequest)
	case errors.Is(err, account.ErrConflict):
		w.WriteHeader(http.StatusConflict)
	case errors.Is(err, account.ErrDenied):
		w.WriteHeader(http.StatusUnauthorized)
	default:
		w.WriteHeader(http.StatusServiceUnavailable)
	}
}

func (a auth) endpoints(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/auth/me", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		u, err := a.service.Current(r.Context(), tokenOf(r))
		if err != nil {
			authFailure(w, err)
			return
		}
		writeUser(w, u)
	})
	for _, action := range []string{"register", "login", "logout"} {
		mux.HandleFunc("POST /api/auth/"+action, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Cache-Control", "no-store")
			if r.Header.Get("Origin") != origin {
				w.WriteHeader(http.StatusForbidden)
				return
			}
			if action == "logout" {
				if err := a.service.Revoke(r.Context(), tokenOf(r)); err != nil {
					authFailure(w, err)
					return
				}
				http.SetCookie(w, cookie(cookieName, "", -1))
				w.WriteHeader(http.StatusNoContent)
				return
			}
			if media, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type")); media != "application/json" {
				w.WriteHeader(http.StatusUnsupportedMediaType)
				return
			}
			var input struct{ Email, Password string }
			d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
			d.DisallowUnknownFields()
			if d.Decode(&input) != nil || d.Decode(new(any)) != io.EOF {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			authenticate := a.service.Login
			if action == "register" {
				authenticate = a.service.Register
			}
			u, err := authenticate(r.Context(), input.Email, input.Password)
			if err == nil {
				err = a.issue(w, r, u)
			}
			if err != nil {
				authFailure(w, err)
				return
			}
			writeUser(w, u)
		})
	}
}
