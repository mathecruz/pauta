package api

import (
	"context"
	"net/http"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/mathecruz/pauta/server/internal/board"
)

const mcpInstructions = `Pauta, o kanban de ideias dos projetos do usuário (Platformoon, Tallyo, Rente, Tastigo e outros que ele criar).

Quando o usuário pedir para anotar uma ideia, use add_ideas: título curto que se entenda sozinho, detalhes em notes. Se não der para saber o projeto pela conversa, pergunte. Só anote o que ele pediu.
Etapas: ideias, a-fazer, fazendo, feito. Ideia nova entra em ideias, a não ser que ele diga outra etapa.
Antes de mudar uma ideia citada por nome, ache o id com list_ideas; se mais de uma combinar, pergunte qual é.
Descartar não apaga: restore_idea traz de volta.
Issues de open source ficam no Kingfisher (kf), não aqui.`

type noInput struct{}

type listInput struct {
	Project   string      `json:"project,omitempty" jsonschema:"só deste projeto (chave ou nome)"`
	Stage     board.Stage `json:"stage,omitempty" jsonschema:"só desta etapa: ideias, a-fazer, fazendo ou feito"`
	Text      string      `json:"text,omitempty" jsonschema:"palavras que aparecem no título ou nas notas"`
	Discarded bool        `json:"discarded,omitempty" jsonschema:"true lista só as descartadas"`
}

type addInput struct {
	Ideas []board.NewIdea `json:"ideas" jsonschema:"uma ou mais ideias; ou entram todas, ou nenhuma"`
}

type updateInput struct {
	ID      int     `json:"id" jsonschema:"número da ideia"`
	Title   *string `json:"title,omitempty" jsonschema:"título novo"`
	Notes   *string `json:"notes,omitempty" jsonschema:"substitui as notas inteiras"`
	Project *string `json:"project,omitempty" jsonschema:"chave ou nome do outro projeto"`
}

type moveInput struct {
	ID     int         `json:"id" jsonschema:"número da ideia"`
	Stage  board.Stage `json:"stage" jsonschema:"ideias, a-fazer, fazendo ou feito"`
	Before int         `json:"before,omitempty" jsonschema:"põe antes desta ideia, que já está na etapa; sem before nem last, vai para o topo"`
	Last   bool        `json:"last,omitempty" jsonschema:"põe no fim da etapa"`
}

type idInput struct {
	ID int `json:"id" jsonschema:"número da ideia"`
}

type projectInput struct {
	Name string `json:"name" jsonschema:"nome do projeto"`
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

	mcp.AddTool(srv, &mcp.Tool{Name: "list_ideas", Description: "Lista as ideias na ordem do quadro, com filtros opcionais.", Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true}},
		func(_ context.Context, _ *mcp.CallToolRequest, in listInput) (*mcp.CallToolResult, ideasOutput, error) {
			ideas, err := list(s.store.Snapshot(), in)
			return nil, ideasOutput{ideas}, err
		})
	mcp.AddTool(srv, &mcp.Tool{Name: "list_projects", Description: "Lista os projetos.", Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true}},
		func(context.Context, *mcp.CallToolRequest, noInput) (*mcp.CallToolResult, projectsOutput, error) {
			return nil, projectsOutput{s.store.Snapshot().Projects}, nil
		})
	mcp.AddTool(srv, &mcp.Tool{Name: "add_ideas", Description: "Anota uma ou mais ideias no quadro."},
		func(_ context.Context, _ *mcp.CallToolRequest, in addInput) (*mcp.CallToolResult, ideasOutput, error) {
			ideas, err := s.addAll(in.Ideas)
			return nil, ideasOutput{ideas}, err
		})
	mcp.AddTool(srv, &mcp.Tool{Name: "update_idea", Description: "Muda título, notas ou projeto. Só os campos enviados mudam."},
		func(_ context.Context, _ *mcp.CallToolRequest, in updateInput) (*mcp.CallToolResult, ideaOutput, error) {
			return s.patch(in.ID, board.Patch{Title: in.Title, Notes: in.Notes, Project: in.Project})
		})
	mcp.AddTool(srv, &mcp.Tool{Name: "move_idea", Description: "Move uma ideia para uma etapa ou muda sua posição."},
		func(_ context.Context, _ *mcp.CallToolRequest, in moveInput) (*mcp.CallToolResult, ideaOutput, error) {
			it, err := s.idea(func(b *board.Board) (board.Idea, error) {
				return b.Move(in.ID, board.Move{Stage: in.Stage, Before: in.Before, Last: in.Last}, s.now())
			})
			return nil, ideaOutput{it}, err
		})
	mcp.AddTool(srv, &mcp.Tool{Name: "discard_idea", Description: "Descarta uma ideia: ela sai do quadro, mas pode ser recuperada."},
		func(_ context.Context, _ *mcp.CallToolRequest, in idInput) (*mcp.CallToolResult, ideaOutput, error) {
			return s.patch(in.ID, board.Patch{Discarded: new(true)})
		})
	mcp.AddTool(srv, &mcp.Tool{Name: "restore_idea", Description: "Traz de volta uma ideia descartada."},
		func(_ context.Context, _ *mcp.CallToolRequest, in idInput) (*mcp.CallToolResult, ideaOutput, error) {
			return s.patch(in.ID, board.Patch{Discarded: new(false)})
		})
	mcp.AddTool(srv, &mcp.Tool{Name: "add_project", Description: "Cria um projeto."},
		func(_ context.Context, _ *mcp.CallToolRequest, in projectInput) (*mcp.CallToolResult, projectsOutput, error) {
			err := s.store.Change(func(b *board.Board) error { _, err := b.AddProject(in.Name); return err })
			return nil, projectsOutput{s.store.Snapshot().Projects}, err
		})
	mcp.AddTool(srv, &mcp.Tool{Name: "remove_project", Description: "Remove um projeto que não tem nenhuma ideia."},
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
