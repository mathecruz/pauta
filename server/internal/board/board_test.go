package board

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

var now = time.Date(2026, 12, 26, 9, 0, 0, 0, time.UTC)

func boardWith(t *testing.T, titles ...string) *Board {
	t.Helper()
	b := New()
	for i := len(titles) - 1; i >= 0; i-- {
		if _, err := b.Add(NewIdea{Title: titles[i], Project: "Tallyo"}, now); err != nil {
			t.Fatal(err)
		}
	}
	return b
}

func column(b *Board, s Stage) []string {
	var out []string
	for _, it := range b.Ideas {
		if it.Stage == s {
			out = append(out, it.Title)
		}
	}
	return out
}

func idOf(b *Board, title string) int {
	for _, it := range b.Ideas {
		if it.Title == title {
			return it.ID
		}
	}
	return 0
}

func TestMovePlacesIdea(t *testing.T) {
	for name, tc := range map[string]struct {
		move func(b *Board) Move
		want []string
	}{
		"top":            {func(*Board) Move { return Move{Stage: StageIdeas} }, []string{"b", "a", "c"}},
		"last":           {func(*Board) Move { return Move{Stage: StageIdeas, Last: true} }, []string{"a", "c", "b"}},
		"before a":       {func(b *Board) Move { return Move{Stage: StageIdeas, Before: idOf(b, "a")} }, []string{"b", "a", "c"}},
		"stays in place": {func(b *Board) Move { return Move{Stage: StageIdeas, Before: idOf(b, "c")} }, []string{"a", "b", "c"}},
		"other column":   {func(*Board) Move { return Move{Stage: StageDoing} }, []string{"a", "c"}},
	} {
		t.Run(name, func(t *testing.T) {
			b := boardWith(t, "a", "b", "c")
			if _, err := b.Move(idOf(b, "b"), tc.move(b), now); err != nil {
				t.Fatal(err)
			}
			if got := column(b, StageIdeas); !reflect.DeepEqual(got, tc.want) {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestRejectsBadInput(t *testing.T) {
	b := boardWith(t, "a", "b")
	a := idOf(b, "a")
	discarded := true
	b.Update(idOf(b, "b"), Patch{Discarded: &discarded}, now)
	for name, fn := range map[string]func() error{
		"empty title":      func() error { _, err := b.Add(NewIdea{Title: "  ", Project: "rente"}, now); return err },
		"unknown project":  func() error { _, err := b.Add(NewIdea{Title: "x", Project: "nada"}, now); return err },
		"unknown stage":    func() error { _, err := b.Move(a, Move{Stage: "nada"}, now); return err },
		"before itself":    func() error { _, err := b.Move(a, Move{Stage: StageIdeas, Before: a}, now); return err },
		"before elsewhere": func() error { _, err := b.Move(a, Move{Stage: StageDone, Before: idOf(b, "b")}, now); return err },
		"move discarded":   func() error { _, err := b.Move(idOf(b, "b"), Move{Stage: StageDone}, now); return err },
		"same project":     func() error { _, err := b.AddProject(" TALLYO "); return err },
		"project in use":   func() error { return b.RemoveProject("tallyo") },
	} {
		if fn() == nil {
			t.Errorf("%s: want an error", name)
		}
	}
}

func TestStoreSurvivesRestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sub", "pauta.json")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Change(func(b *Board) error { _, err := b.Add(NewIdea{Title: "x", Project: "Rente"}, now); return err }); err != nil {
		t.Fatal(err)
	}
	again, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(again.Snapshot(), s.Snapshot()) {
		t.Error("board changed after reopening")
	}
}

func TestOpenKeepsBrokenFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pauta.json")
	os.WriteFile(path, []byte("{"), 0o600)
	if _, err := Open(path); err == nil {
		t.Fatal("want an error")
	}
	if data, _ := os.ReadFile(path); string(data) != "{" {
		t.Error("the broken file was overwritten")
	}
}
