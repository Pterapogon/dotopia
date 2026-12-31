package main

import (
	"io"
	"mime"
	"net/http"
	"net/url"

	"dotopia/api/internal/group"
)

func (m messages) file(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	u, err := m.viewer(r)
	if err != nil {
		authFailure(w, err)
		return
	}
	id, err := pathID(r, "group")
	if err != nil {
		spaceFailure(w, err)
		return
	}
	if r.Method == http.MethodPost {
		if r.Header.Get("Origin") != origin {
			w.WriteHeader(403)
			return
		}
		if r.Header.Get("Content-Type") != "application/octet-stream" {
			w.WriteHeader(415)
			return
		}
		name, err := url.PathUnescape(r.Header.Get("X-Dotopia-Filename"))
		if err != nil {
			w.WriteHeader(400)
			return
		}
		data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, group.FileLimit))
		if err != nil {
			w.WriteHeader(413)
			return
		}
		peers, err := m.groups.ShareFile(r.Context(), u.ID, id, name, data)
		if err == group.ErrFile {
			w.WriteHeader(400)
			return
		}
		if err != nil {
			spaceFailure(w, err)
			return
		}
		m.updates.notify(peers...)
		w.WriteHeader(204)
		return
	}
	seq, err := pathID(r, "seq")
	if err != nil {
		spaceFailure(w, err)
		return
	}
	if r.Method == http.MethodDelete {
		if r.Header.Get("Origin") != origin {
			w.WriteHeader(403)
			return
		}
		peers, err := m.groups.RemoveFile(r.Context(), u.ID, id, seq)
		if err != nil {
			spaceFailure(w, err)
			return
		}
		m.updates.notify(peers...)
		w.WriteHeader(204)
		return
	}
	name, data, err := m.groups.GroupFile(r.Context(), u.ID, id, seq)
	if err != nil {
		spaceFailure(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; sandbox")
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": name}))
	w.Write(data)
}
