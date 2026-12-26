// Package board holds the projects and ideas and the rules to change them.
package board

import (
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

// MaxTitle is the longest title accepted, in characters.
const MaxTitle = 200

// Stage is a column of the board.
type Stage string

// The columns, in board order.
const (
	StageIdeas Stage = "ideias"
	StageTodo  Stage = "a-fazer"
	StageDoing Stage = "fazendo"
	StageDone  Stage = "feito"
)

// Stages lists the columns in board order.
var Stages = []Stage{StageIdeas, StageTodo, StageDoing, StageDone}

// Project groups ideas. Key is derived from the name and never changes.
type Project struct {
	Key  string `json:"key"`
	Name string `json:"name"`
}

// Idea is one entry of the board.
type Idea struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	Notes     string    `json:"notes"`
	Project   string    `json:"project"`
	Stage     Stage     `json:"stage"`
	Discarded bool      `json:"discarded"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// Board is the whole state. The order of Ideas is the order inside each column.
type Board struct {
	Rev      int       `json:"rev"`
	NextID   int       `json:"nextId"`
	Projects []Project `json:"projects"`
	Ideas    []Idea    `json:"ideas"`
}

// InvalidError reports input that breaks a rule.
type InvalidError struct{ msg string }

func (e InvalidError) Error() string { return e.msg }

// NotFoundError reports an idea or project that does not exist.
type NotFoundError struct{ msg string }

func (e NotFoundError) Error() string { return e.msg }

func invalid(format string, args ...any) error { return InvalidError{fmt.Sprintf(format, args...)} }

// NewIdea is the input of Add. An empty Stage means StageIdeas.
type NewIdea struct {
	Title   string `json:"title" jsonschema:"título curto da ideia"`
	Project string `json:"project" jsonschema:"chave ou nome do projeto"`
	Notes   string `json:"notes,omitempty" jsonschema:"detalhes, contexto ou links"`
	Stage   Stage  `json:"stage,omitempty" jsonschema:"ideias (padrão), a-fazer, fazendo ou feito"`
}

// Patch changes the fields that are not nil.
type Patch struct {
	Title     *string `json:"title,omitempty"`
	Notes     *string `json:"notes,omitempty"`
	Project   *string `json:"project,omitempty"`
	Discarded *bool   `json:"discarded,omitempty"`
}

// Move sends an idea to a column: before another idea, last, or first when
// neither is given.
type Move struct {
	Stage  Stage `json:"stage"`
	Before int   `json:"before,omitempty"`
	Last   bool  `json:"last,omitempty"`
}

// New returns a board with the initial projects and no ideas.
func New() *Board {
	return &Board{
		NextID: 1,
		Projects: []Project{
			{"platformoon", "Platformoon"},
			{"tallyo", "Tallyo"},
			{"rente", "Rente"},
			{"tastigo", "Tastigo"},
		},
		Ideas: []Idea{},
	}
}

// Validate checks a board read from disk.
func (b *Board) Validate() error {
	projects := map[string]bool{}
	for _, p := range b.Projects {
		if p.Key == "" || projects[p.Key] {
			return fmt.Errorf("projeto vazio ou repetido: %q", p.Key)
		}
		projects[p.Key] = true
	}
	ids := map[int]bool{}
	for _, it := range b.Ideas {
		if it.ID <= 0 || it.ID >= b.NextID || ids[it.ID] {
			return fmt.Errorf("id inválido ou repetido: %d", it.ID)
		}
		ids[it.ID] = true
		if !projects[it.Project] {
			return fmt.Errorf("ideia %d: projeto desconhecido %q", it.ID, it.Project)
		}
		if !slices.Contains(Stages, it.Stage) {
			return fmt.Errorf("ideia %d: etapa desconhecida %q", it.ID, it.Stage)
		}
	}
	return nil
}

// Clone returns a copy that shares nothing with b.
func (b *Board) Clone() *Board {
	c := *b
	c.Projects = append([]Project{}, b.Projects...)
	c.Ideas = append([]Idea{}, b.Ideas...)
	return &c
}

// Idea returns the idea with the given id.
func (b *Board) Idea(id int) (Idea, error) {
	i, err := b.index(id)
	if err != nil {
		return Idea{}, err
	}
	return b.Ideas[i], nil
}

// FindProject finds a project by key or name, ignoring case and accents.
func (b *Board) FindProject(ref string) (Project, error) {
	key := slug(ref)
	for _, p := range b.Projects {
		if p.Key == key || slug(p.Name) == key {
			return p, nil
		}
	}
	names := make([]string, len(b.Projects))
	for i, p := range b.Projects {
		names[i] = p.Name
	}
	return Project{}, NotFoundError{fmt.Sprintf("projeto %q não existe; há: %s", ref, strings.Join(names, ", "))}
}

// Add puts a new idea at the top of its column.
func (b *Board) Add(in NewIdea, now time.Time) (Idea, error) {
	title, err := cleanTitle(in.Title)
	if err != nil {
		return Idea{}, err
	}
	p, err := b.FindProject(in.Project)
	if err != nil {
		return Idea{}, err
	}
	if in.Stage == "" {
		in.Stage = StageIdeas
	}
	if err := checkStage(in.Stage); err != nil {
		return Idea{}, err
	}
	it := Idea{ID: b.NextID, Title: title, Notes: strings.TrimSpace(in.Notes), Project: p.Key, Stage: in.Stage, CreatedAt: now, UpdatedAt: now}
	b.NextID++
	b.Ideas = slices.Insert(b.Ideas, 0, it)
	return it, nil
}

// Update applies p to an idea.
func (b *Board) Update(id int, p Patch, now time.Time) (Idea, error) {
	i, err := b.index(id)
	if err != nil {
		return Idea{}, err
	}
	it := b.Ideas[i]
	if p.Title != nil {
		if it.Title, err = cleanTitle(*p.Title); err != nil {
			return Idea{}, err
		}
	}
	if p.Notes != nil {
		it.Notes = strings.TrimSpace(*p.Notes)
	}
	if p.Project != nil {
		proj, err := b.FindProject(*p.Project)
		if err != nil {
			return Idea{}, err
		}
		it.Project = proj.Key
	}
	if p.Discarded != nil {
		it.Discarded = *p.Discarded
	}
	it.UpdatedAt = now
	b.Ideas[i] = it
	return it, nil
}

// Move changes the column and position of an idea.
func (b *Board) Move(id int, m Move, now time.Time) (Idea, error) {
	i, err := b.index(id)
	if err != nil {
		return Idea{}, err
	}
	if err := checkStage(m.Stage); err != nil {
		return Idea{}, err
	}
	if m.Before != 0 && m.Last {
		return Idea{}, invalid("use before ou last, não os dois")
	}
	it := b.Ideas[i]
	if it.Discarded {
		return Idea{}, invalid("a ideia #%d está descartada; recupere antes de mover", id)
	}
	if m.Before == id {
		return Idea{}, invalid("before não pode ser a própria ideia")
	}
	if m.Before != 0 {
		target, err := b.Idea(m.Before)
		if err != nil {
			return Idea{}, err
		}
		if target.Stage != m.Stage {
			return Idea{}, invalid("a ideia #%d não está em %q", m.Before, m.Stage)
		}
	}
	if it.Stage != m.Stage {
		it.Stage, it.UpdatedAt = m.Stage, now
	}
	b.Ideas = slices.Delete(b.Ideas, i, i+1)
	at := 0
	switch {
	case m.Last:
		at = len(b.Ideas)
	case m.Before != 0:
		at, _ = b.index(m.Before)
	}
	b.Ideas = slices.Insert(b.Ideas, at, it)
	return it, nil
}

// AddProject creates a project.
func (b *Board) AddProject(name string) (Project, error) {
	name = strings.Join(strings.Fields(name), " ")
	key := slug(name)
	if key == "" {
		return Project{}, invalid("o nome do projeto precisa de letras ou números")
	}
	if utf8.RuneCountInString(name) > 30 {
		return Project{}, invalid("o nome do projeto passa de 30 caracteres")
	}
	if p, err := b.FindProject(name); err == nil {
		return Project{}, invalid("já existe o projeto %s", p.Name)
	}
	p := Project{Key: key, Name: name}
	b.Projects = append(b.Projects, p)
	return p, nil
}

// RemoveProject deletes a project that has no ideas, discarded ones included.
func (b *Board) RemoveProject(ref string) error {
	p, err := b.FindProject(ref)
	if err != nil {
		return err
	}
	for _, it := range b.Ideas {
		if it.Project == p.Key {
			return invalid("%s ainda tem ideias (contando as descartadas); mude o projeto delas antes", p.Name)
		}
	}
	b.Projects = slices.DeleteFunc(b.Projects, func(q Project) bool { return q.Key == p.Key })
	return nil
}

func (b *Board) index(id int) (int, error) {
	i := slices.IndexFunc(b.Ideas, func(it Idea) bool { return it.ID == id })
	if i < 0 {
		return 0, NotFoundError{fmt.Sprintf("a ideia #%d não existe", id)}
	}
	return i, nil
}

func checkStage(s Stage) error {
	if !slices.Contains(Stages, s) {
		return invalid("etapa %q não existe; use ideias, a-fazer, fazendo ou feito", s)
	}
	return nil
}

func cleanTitle(t string) (string, error) {
	t = strings.Join(strings.Fields(t), " ")
	if t == "" {
		return "", invalid("a ideia precisa de um título")
	}
	if utf8.RuneCountInString(t) > MaxTitle {
		return "", invalid("o título passa de %d caracteres; use as notas para o resto", MaxTitle)
	}
	return t, nil
}

var plain = strings.NewReplacer("á", "a", "à", "a", "â", "a", "ã", "a", "é", "e", "ê", "e", "í", "i", "ó", "o", "ô", "o", "õ", "o", "ú", "u", "ü", "u", "ç", "c")

func slug(s string) string {
	var out strings.Builder
	dash := false
	for _, r := range plain.Replace(strings.ToLower(s)) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			if dash && out.Len() > 0 {
				out.WriteByte('-')
			}
			dash = false
			out.WriteRune(r)
		} else {
			dash = true
		}
	}
	return out.String()
}
