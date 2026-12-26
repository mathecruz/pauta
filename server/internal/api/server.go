// Package api serves the board over HTTP: JSON API, change events, MCP and
// the embedded front end.
package api

import (
	"encoding/json"
	"errors"
	"io/fs"
	"mime"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/mathecruz/pauta/server/internal/board"
)

const maxBody = 1 << 20

type server struct {
	store *board.Store
	now   func() time.Time
}

type changed struct {
	Board *board.Board `json:"board"`
	Idea  *board.Idea  `json:"idea,omitempty"`
}

// NewHandler serves store, and static at /. Requests with a Host or Origin
// that is not this machine are refused.
func NewHandler(store *board.Store, static fs.FS, now func() time.Time) http.Handler {
	s := &server{store: store, now: now}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/board", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, store.Snapshot())
	})
	mux.HandleFunc("GET /api/events", s.events)
	mux.HandleFunc("POST /api/ideas", s.addIdea)
	mux.HandleFunc("PATCH /api/ideas/{id}", s.updateIdea)
	mux.HandleFunc("POST /api/ideas/{id}/move", s.moveIdea)
	mux.HandleFunc("POST /api/projects", s.addProject)
	mux.HandleFunc("DELETE /api/projects/{key}", s.removeProject)
	mux.HandleFunc("/api/", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "rota não encontrada"})
	})
	mux.Handle("/mcp", s.mcpHandler())
	mux.Handle("/", http.FileServerFS(static))
	return localOnly(mux)
}

func (s *server) addIdea(w http.ResponseWriter, r *http.Request) {
	var in board.NewIdea
	if !readJSON(w, r, &in) {
		return
	}
	s.changeIdea(w, http.StatusCreated, func(b *board.Board) (board.Idea, error) { return b.Add(in, s.now()) })
}

func (s *server) updateIdea(w http.ResponseWriter, r *http.Request) {
	var in board.Patch
	if !readJSON(w, r, &in) {
		return
	}
	id, _ := strconv.Atoi(r.PathValue("id"))
	s.changeIdea(w, http.StatusOK, func(b *board.Board) (board.Idea, error) { return b.Update(id, in, s.now()) })
}

func (s *server) moveIdea(w http.ResponseWriter, r *http.Request) {
	var in board.Move
	if !readJSON(w, r, &in) {
		return
	}
	id, _ := strconv.Atoi(r.PathValue("id"))
	s.changeIdea(w, http.StatusOK, func(b *board.Board) (board.Idea, error) { return b.Move(id, in, s.now()) })
}

func (s *server) addProject(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Name string `json:"name"`
	}
	if !readJSON(w, r, &in) {
		return
	}
	err := s.store.Change(func(b *board.Board) error { _, err := b.AddProject(in.Name); return err })
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, changed{Board: s.store.Snapshot()})
}

func (s *server) removeProject(w http.ResponseWriter, r *http.Request) {
	err := s.store.Change(func(b *board.Board) error { return b.RemoveProject(r.PathValue("key")) })
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, changed{Board: s.store.Snapshot()})
}

func (s *server) changeIdea(w http.ResponseWriter, code int, fn func(*board.Board) (board.Idea, error)) {
	it, err := s.idea(fn)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, code, changed{Board: s.store.Snapshot(), Idea: &it})
}

func (s *server) idea(fn func(*board.Board) (board.Idea, error)) (board.Idea, error) {
	var it board.Idea
	err := s.store.Change(func(b *board.Board) (err error) { it, err = fn(b); return err })
	return it, err
}

func (s *server) events(w http.ResponseWriter, r *http.Request) {
	ch, stop := s.store.Subscribe()
	defer stop()
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	rc := http.NewResponseController(w)
	ping := time.NewTicker(25 * time.Second)
	defer ping.Stop()
	msg := ": ok\n\n"
	for {
		if _, err := w.Write([]byte(msg)); err != nil {
			return
		}
		if err := rc.Flush(); err != nil {
			return
		}
		select {
		case <-r.Context().Done():
			return
		case <-ch:
			msg = "event: board\ndata: {}\n\n"
		case <-ping.C:
			msg = ": ping\n\n"
		}
	}
}

func readJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	mt, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mt != "application/json" {
		writeJSON(w, http.StatusUnsupportedMediaType, map[string]string{"error": "Content-Type deve ser application/json"})
		return false
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBody))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "JSON inválido: " + err.Error()})
		return false
	}
	return true
}

func writeError(w http.ResponseWriter, err error) {
	code := http.StatusInternalServerError
	if _, ok := errors.AsType[board.InvalidError](err); ok {
		code = http.StatusUnprocessableEntity
	} else if _, ok := errors.AsType[board.NotFoundError](err); ok {
		code = http.StatusNotFound
	}
	writeJSON(w, code, map[string]string{"error": err.Error()})
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

// Any website can send requests to localhost; checking Host and Origin keeps
// other pages from reading or changing the board.
func localOnly(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if !isLocalHost(r.Host) || (origin != "" && !isLocalOrigin(origin)) {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "acesso só a partir desta máquina"})
			return
		}
		h.ServeHTTP(w, r)
	})
}

func isLocalOrigin(origin string) bool {
	u, err := url.Parse(origin)
	return err == nil && u.Scheme == "http" && isLocalHost(u.Host)
}

func isLocalHost(hostport string) bool {
	host, _, err := net.SplitHostPort(hostport)
	if err != nil {
		host = hostport
	}
	return host == "localhost" || host == "127.0.0.1"
}
