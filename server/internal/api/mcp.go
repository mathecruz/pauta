package api

import (
	"context"
	"net/http"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/mathecruz/pauta/server/internal/board"
)

const mcpInstructions = `Pauta is the kanban of ideas for the user's own projects (Platformoon, Tallyo, Rente, Tastigo and any others they create). The user reads the board in Brazilian Portuguese: write titles and notes in the language they use with you.

When the user asks to note an idea, use add_ideas: a short title that makes sense on its own, with details in notes. If the conversation does not tell which project it belongs to, ask. Only note what they asked for.
Stages, with the name shown on screen: ideas (Ideias), todo (A fazer), doing (Fazendo), done (Feito). A new idea goes to ideas unless they name another stage.
Before changing an idea they mention by name, find its id with list_ideas; if more than one matches, ask which.
Discarding does not delete: restore_idea brings the idea back.
Open source issues belong in Kingfisher (kf), not here.`

type noInput struct{}

type listInput struct {
	Project   string      `json:"project,omitempty" jsonschema:"only this project (key or name)"`
	Stage     board.Stage `json:"stage,omitempty" jsonschema:"only this stage: ideas, todo, doing or done"`
	Text      string      `json:"text,omitempty" jsonschema:"words found in the title or notes"`
	Discarded bool        `json:"discarded,omitempty" jsonschema:"true lists only discarded ideas"`
}

type addInput struct {
	Ideas []board.NewIdea `json:"ideas" jsonschema:"one or more ideas; either all are added or none"`
}

type updateInput struct {
	ID      int     `json:"id" jsonschema:"idea number"`
	Title   *string `json:"title,omitempty" jsonschema:"new title"`
	Notes   *string `json:"notes,omitempty" jsonschema:"replaces the whole notes"`
	Project *string `json:"project,omitempty" jsonschema:"key or name of the other project"`
}

type moveInput struct {
	ID     int         `json:"id" jsonschema:"idea number"`
	Stage  board.Stage `json:"stage" jsonschema:"ideas, todo, doing or done"`
	Before int         `json:"before,omitempty" jsonschema:"places it before this idea, already in that stage; without before or last it goes to the top"`
	Last   bool        `json:"last,omitempty" jsonschema:"places it at the end of the stage"`
}

type idInput struct {
	ID int `json:"id" jsonschema:"idea number"`
}

type projectInput struct {
	Name string `json:"name" jsonschema:"project name"`
}

type ideasOutput struct {
	Ideas []board.Idea `json:"ideas"`
}

type ideaOutput struct {
	Idea board.Idea `json:"idea"`
}

type projectsOutput struct {
	Projects []board.Project `json:"projects"`
}

func (s *server) mcpHandler() http.Handler {
	srv := mcp.NewServer(&mcp.Implementation{Name: "pauta", Version: "1"}, &mcp.ServerOptions{Instructions: mcpInstructions})

	mcp.AddTool(srv, &mcp.Tool{Name: "list_ideas", Description: "Lists ideas in board order, with optional filters.", Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true}},
		func(_ context.Context, _ *mcp.CallToolRequest, in listInput) (*mcp.CallToolResult, ideasOutput, error) {
			ideas, err := list(s.store.Snapshot(), in)
			return nil, ideasOutput{ideas}, err
		})
	mcp.AddTool(srv, &mcp.Tool{Name: "list_projects", Description: "Lists the projects.", Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true}},
		func(context.Context, *mcp.CallToolRequest, noInput) (*mcp.CallToolResult, projectsOutput, error) {
			return nil, projectsOutput{s.store.Snapshot().Projects}, nil
		})
	mcp.AddTool(srv, &mcp.Tool{Name: "add_ideas", Description: "Adds one or more ideas to the board."},
		func(_ context.Context, _ *mcp.CallToolRequest, in addInput) (*mcp.CallToolResult, ideasOutput, error) {
			ideas, err := s.addAll(in.Ideas)
			return nil, ideasOutput{ideas}, err
		})
	mcp.AddTool(srv, &mcp.Tool{Name: "update_idea", Description: "Changes title, notes or project. Only the fields sent change."},
		func(_ context.Context, _ *mcp.CallToolRequest, in updateInput) (*mcp.CallToolResult, ideaOutput, error) {
			return s.patch(in.ID, board.Patch{Title: in.Title, Notes: in.Notes, Project: in.Project})
		})
	mcp.AddTool(srv, &mcp.Tool{Name: "move_idea", Description: "Moves an idea to a stage or changes its position."},
		func(_ context.Context, _ *mcp.CallToolRequest, in moveInput) (*mcp.CallToolResult, ideaOutput, error) {
			it, err := s.idea(func(b *board.Board) (board.Idea, error) {
				return b.Move(in.ID, board.Move{Stage: in.Stage, Before: in.Before, Last: in.Last}, s.now())
			})
			return nil, ideaOutput{it}, err
		})
	mcp.AddTool(srv, &mcp.Tool{Name: "discard_idea", Description: "Discards an idea: it leaves the board but can be restored."},
		func(_ context.Context, _ *mcp.CallToolRequest, in idInput) (*mcp.CallToolResult, ideaOutput, error) {
			return s.patch(in.ID, board.Patch{Discarded: new(true)})
		})
	mcp.AddTool(srv, &mcp.Tool{Name: "restore_idea", Description: "Restores a discarded idea."},
		func(_ context.Context, _ *mcp.CallToolRequest, in idInput) (*mcp.CallToolResult, ideaOutput, error) {
			return s.patch(in.ID, board.Patch{Discarded: new(false)})
		})
	mcp.AddTool(srv, &mcp.Tool{Name: "add_project", Description: "Creates a project."},
		func(_ context.Context, _ *mcp.CallToolRequest, in projectInput) (*mcp.CallToolResult, projectsOutput, error) {
			err := s.store.Change(func(b *board.Board) error { _, err := b.AddProject(in.Name); return err })
			return nil, projectsOutput{s.store.Snapshot().Projects}, err
		})
	mcp.AddTool(srv, &mcp.Tool{Name: "remove_project", Description: "Removes a project that has no ideas."},
		func(_ context.Context, _ *mcp.CallToolRequest, in projectInput) (*mcp.CallToolResult, projectsOutput, error) {
			err := s.store.Change(func(b *board.Board) error { return b.RemoveProject(in.Name) })
			return nil, projectsOutput{s.store.Snapshot().Projects}, err
		})

	// Stateless: a Claude session keeps working after the server restarts.
	return mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return srv }, &mcp.StreamableHTTPOptions{Stateless: true})
}

func (s *server) patch(id int, p board.Patch) (*mcp.CallToolResult, ideaOutput, error) {
	it, err := s.idea(func(b *board.Board) (board.Idea, error) { return b.Update(id, p, s.now()) })
	return nil, ideaOutput{it}, err
}

func (s *server) addAll(in []board.NewIdea) ([]board.Idea, error) {
	out := make([]board.Idea, len(in))
	err := s.store.Change(func(b *board.Board) (err error) {
		// Each new idea goes to the top, so the last goes in first to keep the given order.
		for i := len(in) - 1; i >= 0; i-- {
			if out[i], err = b.Add(in[i], s.now()); err != nil {
				return err
			}
		}
		return nil
	})
	return out, err
}

func list(b *board.Board, in listInput) ([]board.Idea, error) {
	project := ""
	if in.Project != "" {
		p, err := b.FindProject(in.Project)
		if err != nil {
			return nil, err
		}
		project = p.Key
	}
	words := strings.Fields(strings.ToLower(in.Text))
	out := []board.Idea{}
	for _, stage := range board.Stages {
		if in.Stage != "" && in.Stage != stage {
			continue
		}
		for _, it := range b.Ideas {
			if it.Stage == stage && it.Discarded == in.Discarded && (project == "" || it.Project == project) && hasAll(it, words) {
				out = append(out, it)
			}
		}
	}
	return out, nil
}

func hasAll(it board.Idea, words []string) bool {
	text := strings.ToLower(it.Title + "\n" + it.Notes)
	for _, w := range words {
		if !strings.Contains(text, w) {
			return false
		}
	}
	return true
}
