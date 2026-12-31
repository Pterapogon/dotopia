package main

import (
	"context"
	"dotopia/api/internal/group"
	"dotopia/api/internal/space"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func (groupFixture) ShareFile(_ context.Context, actor, id int64, name string, data []byte) ([]int64, error) {
	if actor != 1 || id != 7 || name != "資料.txt" || string(data) != "abc" {
		return nil, group.ErrFile
	}
	return []int64{1}, nil
}
func (groupFixture) GroupFile(_ context.Context, actor, id, seq int64) (string, []byte, error) {
	if actor != 1 || id != 7 || seq != 5 {
		return "", nil, space.ErrDenied
	}
	return "資料.txt", []byte("abc"), nil
}
func TestFileAPI(t *testing.T) {
	m := messages{groups: groupFixture{}, current: fixtureSpaces().current, updates: &inboxUpdates{}}
	mux := http.NewServeMux()
	m.endpoints(mux)
	for _, tc := range []struct {
		method, path, src, body string
		code                    int
	}{
		{"DELETE", "/5", "", "", 403}, {"DELETE", "/6", origin, "", 404}, {"DELETE", "/5", origin, "", 204},
		{"POST", "", "", "abc", 403}, {"POST", "", origin, strings.Repeat("x", group.FileLimit+1), 413},
		{"POST", "", origin, "abc", 204}, {"GET", "/6", "", "", 404}, {"GET", "/5", "", "", 200},
	} {
		r := httptest.NewRequest(tc.method, "/api/groups/7/files"+tc.path, strings.NewReader(tc.body))
		r.Header.Set("Origin", tc.src)
		r.Header.Set("Content-Type", "application/octet-stream")
		r.Header.Set("X-Dotopia-Filename", "%E8%B3%87%E6%96%99.txt")
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		if w.Code != tc.code || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatal(tc.code, w.Code)
		}
		if w.Code == 200 && (w.Body.String() != "abc" || !strings.HasPrefix(w.Header().Get("Content-Disposition"), "attachment;") || w.Header().Get("X-Content-Type-Options") != "nosniff") {
			t.Fatal("download headers")
		}
	}
}

func (groupFixture) RemoveFile(_ context.Context, actor, id, seq int64) ([]int64, error) {
	if actor != 1 || id != 7 || seq != 5 {
		return nil, space.ErrDenied
	}
	return []int64{1}, nil
}
