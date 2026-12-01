package mcpserver

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"sync"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"

	"ideatree/internal/exporter"
	"ideatree/internal/modes"
	"ideatree/internal/store"
)

const (
	ServerName    = "ideatree"
	ServerVersion = "0.1.0"
)

type Server struct {
	store   *store.Store
	workDir string
	mcpSrv  *server.MCPServer

	storesMu sync.Mutex
	stores   map[string]*store.Store
}

func New(st *store.Store, workDir string) *Server {
	s := &Server{
		store:   st,
		workDir: workDir,
		stores:  make(map[string]*store.Store),
	}

	mcpSrv := server.NewMCPServer(
		ServerName,
		ServerVersion,
		server.WithToolCapabilities(false),
		server.WithInstructions(modes.ServerInstructions()),
	)

	s.registerTools(mcpSrv)
	s.mcpSrv = mcpSrv
	return s
}

func (s *Server) resolveTarget(projectDir string) (*store.Store, string, error) {
	dir := strings.TrimSpace(projectDir)
	if dir == "" {
		return s.store, s.workDir, nil
	}
	absDir, err := filepath.Abs(dir)
	if err != nil {
		return nil, "", fmt.Errorf("invalid project_dir %q: %w", projectDir, err)
	}
	treePath := store.DefaultPath(absDir)
	if strings.EqualFold(filepath.Clean(treePath), filepath.Clean(s.store.Path())) {
		return s.store, absDir, nil
	}

	s.storesMu.Lock()
	defer s.storesMu.Unlock()
	key := strings.ToLower(filepath.Clean(treePath))
	if existing, ok := s.stores[key]; ok {
		return existing, absDir, nil
	}
	st := store.New(treePath)
	s.stores[key] = st
	return st, absDir, nil
}

func (s *Server) MCPServer() *server.MCPServer {
	return s.mcpSrv
}

func (s *Server) ServeStdio() error {
	return server.ServeStdio(s.mcpSrv)
}

func (s *Server) registerTools(mcpSrv *server.MCPServer) {
	projectDirOpt := mcp.WithString("project_dir", mcp.Description("Caminho absoluto da raiz do projeto onde fica .ideas/tree.json (padrao: diretorio atual do servidor)."))

	mcpSrv.AddTool(
		mcp.NewTool(
			"init_session",
			mcp.WithDescription("Inicializa uma nova sessao de ideacao em .ideas/tree.json com o no raiz n1."),
			mcp.WithString("topic", mcp.Required(), mcp.Description("Tema central da sessao de ideacao.")),
			mcp.WithString("root_summary", mcp.Description("Resumo inicial ou contexto do problema no no raiz.")),
			mcp.WithBoolean("force", mcp.Description("Se true, sobrescreve uma sessao existente.")),
			projectDirOpt,
		),
		s.handleInitSession,
	)

	mcpSrv.AddTool(
		mcp.NewTool(
			"get_context",
			mcp.WithDescription("Le .ideas/tree.json e retorna o no ativo, caminho ate a raiz, filhos diretos, scratchpad de nos accepted e instrucoes do modo cognitivo atual."),
			projectDirOpt,
		),
		s.handleGetContext,
	)

	mcpSrv.AddTool(
		mcp.NewTool(
			"add_nodes",
			mcp.WithDescription("Adiciona um ou mais nos filhos a um no pai em uma unica chamada atomica."),
			mcp.WithString("parent_id", mcp.Description("ID do no pai (padrao: active_node_id atual).")),
			mcp.WithArray(
				"nodes",
				mcp.Required(),
				mcp.Description("Lista de novos nos a adicionar."),
				mcp.Items(map[string]any{
					"type": "object",
					"properties": map[string]any{
						"type": map[string]any{
							"type":        "string",
							"enum":        []string{"idea", "decision", "critique", "question"},
							"description": "Tipo do no.",
						},
						"title": map[string]any{
							"type":        "string",
							"description": "Titulo curto e claro do no.",
						},
						"summary": map[string]any{
							"type":        "string",
							"description": "Resumo ou justificativa concisa.",
						},
						"status": map[string]any{
							"type":        "string",
							"enum":        []string{"open", "accepted", "pruned"},
							"description": "Status inicial (padrao: open).",
						},
					},
					"required": []string{"title"},
				}),
			),
			mcp.WithBoolean("set_active_last", mcp.Description("Se true, move active_node_id para o ultimo no criado.")),
			projectDirOpt,
		),
		s.handleAddNodes,
	)

	mcpSrv.AddTool(
		mcp.NewTool(
			"update_node",
			mcp.WithDescription("Atualiza status (open, accepted, pruned), tipo, titulo ou resumo de um no existente."),
			mcp.WithString("id", mcp.Required(), mcp.Description("ID do no a atualizar (ex: n2).")),
			mcp.WithString("status", mcp.Enum("open", "accepted", "pruned"), mcp.Description("Novo status do no.")),
			mcp.WithString("type", mcp.Enum("root", "idea", "decision", "critique", "question"), mcp.Description("Novo tipo do no.")),
			mcp.WithString("title", mcp.Description("Novo titulo do no.")),
			mcp.WithString("summary", mcp.Description("Novo resumo do no.")),
			projectDirOpt,
		),
		s.handleUpdateNode,
	)

	mcpSrv.AddTool(
		mcp.NewTool(
			"set_active_node",
			mcp.WithDescription("Move o foco (active_node_id) para outro no da arvore."),
			mcp.WithString("id", mcp.Required(), mcp.Description("ID do no que passara a ser o foco ativo.")),
			projectDirOpt,
		),
		s.handleSetActiveNode,
	)

	mcpSrv.AddTool(
		mcp.NewTool(
			"set_mode",
			mcp.WithDescription("Altera o modo cognitivo (divergent, devil_advocate, convergent) e opcionalmente dispara um gatilho de desbloqueio, retornando as regras de postura."),
			mcp.WithString("mode", mcp.Required(), mcp.Enum("divergent", "devil_advocate", "convergent"), mcp.Description("Modo cognitivo desejado.")),
			mcp.WithString("trigger", mcp.Enum("invert_premise", "cut_scope_80", "premortem", "first_principles"), mcp.Description("Gatilho opcional de desbloqueio criativo/critico.")),
			projectDirOpt,
		),
		s.handleSetMode,
	)

	mcpSrv.AddTool(
		mcp.NewTool(
			"export_spec",
			mcp.WithDescription("Compila os nos accepted (ignorando ramos pruned) em um SPEC.md limpo na raiz do projeto."),
			mcp.WithString("output_path", mcp.Description("Caminho de saida opcional (padrao: SPEC.md na raiz do projeto).")),
			projectDirOpt,
		),
		s.handleExportSpec,
	)
}

func (s *Server) handleInitSession(_ context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	topic, err := req.RequireString("topic")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	rootSummary := req.GetString("root_summary", "")
	force := req.GetBool("force", false)

	st, _, err := s.resolveTarget(req.GetString("project_dir", ""))
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	tree, err := st.Init(topic, rootSummary, force)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	guidance, _ := modes.PromptGuidance(tree.Mode, modes.TriggerNone)
	return jsonToolResult(map[string]any{
		"path":     st.Path(),
		"rev":      tree.Rev,
		"tree":     tree,
		"guidance": guidance,
	})
}

func (s *Server) handleGetContext(_ context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	st, _, err := s.resolveTarget(req.GetString("project_dir", ""))
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	tree, err := st.Load()
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return mcp.NewToolResultError("Nenhuma sessao encontrada em " + st.Path() + ". Chame init_session(topic) primeiro."), nil
		}
		return mcp.NewToolResultError(err.Error()), nil
	}

	guidance, _ := modes.PromptGuidance(tree.Mode, modes.TriggerNone)
	activeNode := tree.Nodes[tree.ActiveNodeID]
	pathToRoot := tree.PathToRoot(tree.ActiveNodeID)
	children := tree.Children(tree.ActiveNodeID)
	accepted := tree.AcceptedNodes()

	prunedTitles := make([]map[string]string, 0)
	for _, fn := range tree.FlattenDFS() {
		if fn.Node.Status == store.StatusPruned {
			prunedTitles = append(prunedTitles, map[string]string{
				"id":    fn.Node.ID,
				"title": fn.Node.Title,
			})
		}
	}

	return jsonToolResult(map[string]any{
		"path":                 st.Path(),
		"topic":                tree.Topic,
		"rev":                  tree.Rev,
		"mode":                 tree.Mode,
		"guidance":             guidance,
		"active_node":          activeNode,
		"active_branch_pruned": tree.IsEffectivelyPruned(tree.ActiveNodeID),
		"path_to_root":         pathToRoot,
		"active_node_children": children,
		"accepted_scratchpad":  accepted,
		"pruned_branches":      prunedTitles,
		"total_nodes":          len(tree.Nodes),
	})
}

type addNodesArgs struct {
	ParentID      string               `json:"parent_id"`
	Nodes         []store.NewNodeInput `json:"nodes"`
	SetActiveLast bool                 `json:"set_active_last"`
	ProjectDir    string               `json:"project_dir"`
}

func (s *Server) handleAddNodes(_ context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args addNodesArgs
	if err := req.BindArguments(&args); err != nil {
		return mcp.NewToolResultError("invalid arguments: " + err.Error()), nil
	}

	st, _, err := s.resolveTarget(args.ProjectDir)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	var created []*store.Node
	tree, err := st.Mutate(func(tr *store.Tree) error {
		parentID := strings.TrimSpace(args.ParentID)
		if parentID == "" {
			parentID = tr.ActiveNodeID
		}
		var addErr error
		created, addErr = tr.AddNodes(parentID, args.Nodes, args.SetActiveLast)
		return addErr
	})
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	return jsonToolResult(map[string]any{
		"rev":            tree.Rev,
		"active_node_id": tree.ActiveNodeID,
		"created":        created,
	})
}

func (s *Server) handleUpdateNode(_ context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	id, err := req.RequireString("id")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	st, _, err := s.resolveTarget(req.GetString("project_dir", ""))
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	rawArgs := req.GetArguments()
	var patch store.NodePatch

	if v, ok := rawArgs["status"].(string); ok && v != "" {
		stVal := store.NodeStatus(v)
		patch.Status = &stVal
	}
	if v, ok := rawArgs["type"].(string); ok && v != "" {
		nt := store.NodeType(v)
		patch.Type = &nt
	}
	if v, ok := rawArgs["title"].(string); ok {
		patch.Title = &v
	}
	if v, ok := rawArgs["summary"].(string); ok {
		patch.Summary = &v
	}

	var updated *store.Node
	tree, err := st.Mutate(func(tr *store.Tree) error {
		var updErr error
		updated, updErr = tr.UpdateNode(id, patch)
		return updErr
	})
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	return jsonToolResult(map[string]any{
		"rev":            tree.Rev,
		"updated_node":   updated,
		"active_node_id": tree.ActiveNodeID,
	})
}

func (s *Server) handleSetActiveNode(_ context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	id, err := req.RequireString("id")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	st, _, err := s.resolveTarget(req.GetString("project_dir", ""))
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	tree, err := st.Mutate(func(tr *store.Tree) error {
		return tr.SetActiveNode(id)
	})
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	return jsonToolResult(map[string]any{
		"rev":            tree.Rev,
		"active_node_id": tree.ActiveNodeID,
		"active_node":    tree.Nodes[tree.ActiveNodeID],
	})
}

func (s *Server) handleSetMode(_ context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	modeStr, err := req.RequireString("mode")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	trigger := modes.Trigger(strings.TrimSpace(req.GetString("trigger", "")))
	mode := store.Mode(modeStr)

	guidance, err := modes.PromptGuidance(mode, trigger)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	st, _, err := s.resolveTarget(req.GetString("project_dir", ""))
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	tree, err := st.Mutate(func(tr *store.Tree) error {
		return tr.SetMode(mode)
	})
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	return jsonToolResult(map[string]any{
		"rev":      tree.Rev,
		"mode":     tree.Mode,
		"trigger":  trigger,
		"guidance": guidance,
	})
}

func (s *Server) handleExportSpec(_ context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	st, workDir, err := s.resolveTarget(req.GetString("project_dir", ""))
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	tree, err := st.Load()
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	outputPath := strings.TrimSpace(req.GetString("output_path", ""))
	if outputPath == "" {
		outputPath = filepath.Join(workDir, "SPEC.md")
	} else if !filepath.IsAbs(outputPath) {
		outputPath = filepath.Join(workDir, outputPath)
	}

	res, err := exporter.WriteSpec(tree, outputPath)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	return jsonToolResult(map[string]any{
		"output_path":    res.OutputPath,
		"accepted_count": res.AcceptedCount,
		"open_risks":     res.OpenRisks,
		"pruned_count":   res.PrunedCount,
	})
}

func jsonToolResult(v any) (*mcp.CallToolResult, error) {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("marshal response: %v", err)), nil
	}
	return mcp.NewToolResultText(string(data)), nil
}
