package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/mathecruz/pauta/server/internal/board"
)

func start(t *testing.T) (*httptest.Server, *board.Store) {
	t.Helper()
	store, err := board.Open(filepath.Join(t.TempDir(), "pauta.json"))
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(NewHandler(store, fstest.MapFS{"index.html": {Data: []byte("oi")}}, time.Now))
	t.Cleanup(srv.Close)
	return srv, store
}

func call(t *testing.T, c *mcp.ClientSession, tool string, args any, out any) *mcp.CallToolResult {
	t.Helper()
	res, err := c.CallTool(context.Background(), &mcp.CallToolParams{Name: tool, Arguments: args})
	if err != nil {
		t.Fatal(err)
	}
	if out != nil {
		data, _ := json.Marshal(res.StructuredContent)
		if err := json.Unmarshal(data, out); err != nil {
			t.Fatal(err)
		}
	}
	return res
}

func TestMCP(t *testing.T) {
	srv, store := start(t)
	c, err := mcp.NewClient(&mcp.Implementation{Name: "test"}, nil).Connect(context.Background(), &mcp.StreamableClientTransport{Endpoint: srv.URL + "/mcp"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	var added ideasOutput
	call(t, c, "add_ideas", map[string]any{"ideas": []map[string]any{
		{"title": "Ler recibo", "project": "Tallyo"},
		{"title": "Metas", "project": "rente", "notes": "por ano"},
	}}, &added)
	if len(added.Ideas) != 2 || added.Ideas[0].Title != "Ler recibo" {
		t.Fatalf("added %+v", added)
	}
	if got := store.Snapshot().Ideas[0].Title; got != "Ler recibo" {
		t.Errorf("first idea is %q", got)
	}

	id := added.Ideas[1].ID
	call(t, c, "move_idea", map[string]any{"id": id, "stage": "fazendo"}, nil)
	var found ideasOutput
	call(t, c, "list_ideas", map[string]any{"stage": "fazendo", "text": "ANO"}, &found)
	if len(found.Ideas) != 1 || found.Ideas[0].ID != id {
		t.Errorf("found %+v", found)
	}

	call(t, c, "discard_idea", map[string]any{"id": id}, nil)
	call(t, c, "list_ideas", map[string]any{"project": "Rente"}, &found)
	if len(found.Ideas) != 0 {
		t.Errorf("discarded idea still listed: %+v", found)
	}
	call(t, c, "restore_idea", map[string]any{"id": id}, nil)
	if it, _ := store.Snapshot().Idea(id); it.Discarded {
		t.Error("idea was not restored")
	}

	res := call(t, c, "add_ideas", map[string]any{"ideas": []map[string]any{
		{"title": "Entra?", "project": "Tallyo"}, {"title": "Não", "project": "nada"},
	}}, nil)
	if !res.IsError || len(store.Snapshot().Ideas) != 2 {
		t.Error("a failed batch must add nothing")
	}
}

func TestRefusesOtherSites(t *testing.T) {
	srv, _ := start(t)
	for _, tc := range []struct {
		host, origin string
		want         int
	}{
		{"", "", 201}, {"", "http://localhost:5173", 201}, {"", "https://evil.example", 403}, {"evil.example", "", 403},
	} {
		req, _ := http.NewRequest("POST", srv.URL+"/api/ideas", strings.NewReader(`{"title":"x","project":"rente"}`))
		req.Header.Set("Content-Type", "application/json")
		if tc.origin != "" {
			req.Header.Set("Origin", tc.origin)
		}
		if tc.host != "" {
			req.Host = tc.host
		}
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != tc.want {
			t.Errorf("host %q origin %q: got %d, want %d", tc.host, tc.origin, res.StatusCode, tc.want)
		}
	}
}
