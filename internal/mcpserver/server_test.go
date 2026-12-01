package mcpserver

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mark3labs/mcp-go/mcp"

	"ideatree/internal/store"
)

func callToolJSON(t *testing.T, srv *Server, name string, args map[string]any) map[string]any {
	t.Helper()
	payload := map[string]any{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "tools/call",
		"params": map[string]any{
			"name":      name,
			"arguments": args,
		},
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("marshal request: %v", err)
	}

	resp := srv.MCPServer().HandleMessage(context.Background(), raw)
	respBytes, err := json.Marshal(resp)
	if err != nil {
		t.Fatalf("marshal response: %v", err)
	}

	var rpcResp struct {
		Result mcp.CallToolResult `json:"result"`
		Error  any                `json:"error"`
	}
	if err := json.Unmarshal(respBytes, &rpcResp); err != nil {
		t.Fatalf("unmarshal rpc response: %v (raw=%s)", err, string(respBytes))
	}
	if rpcResp.Error != nil {
		t.Fatalf("unexpected JSON-RPC error for %s: %v", name, rpcResp.Error)
	}
	if rpcResp.Result.IsError {
		t.Fatalf("tool %s returned error: %+v", name, rpcResp.Result.Content)
	}
	if len(rpcResp.Result.Content) == 0 {
		t.Fatalf("tool %s returned empty content", name)
	}

	tc, ok := rpcResp.Result.Content[0].(mcp.TextContent)
	if !ok {
		// Handle unmarshaled map/struct shape
		b, _ := json.Marshal(rpcResp.Result.Content[0])
		var parsed struct {
			Text string `json:"text"`
		}
		_ = json.Unmarshal(b, &parsed)
		tc.Text = parsed.Text
	}

	var out map[string]any
	if err := json.Unmarshal([]byte(tc.Text), &out); err != nil {
		t.Fatalf("unmarshal tool %s JSON output: %v (text=%s)", name, err, tc.Text)
	}
	return out
}

func TestMCPServerFullIdeationWorkflow(t *testing.T) {
	dir := t.TempDir()
	st := store.New(store.DefaultPath(dir))
	srv := New(st, dir)

	// 1. init_session
	initOut := callToolJSON(t, srv, "init_session", map[string]any{
		"topic":        "Ideatree CLI",
		"root_summary": "Arvore de ideacao no terminal",
	})
	if initOut["rev"].(float64) != 1 {
		t.Fatalf("expected rev 1, got %v", initOut["rev"])
	}

	// 2. add_nodes in batch
	addOut := callToolJSON(t, srv, "add_nodes", map[string]any{
		"parent_id": "n1",
		"nodes": []map[string]any{
			{"type": "idea", "title": "Watch Mode TUI", "summary": "Observa tree.json via fsnotify"},
			{"type": "decision", "title": "Go single binary", "summary": "Bubble Tea + mcp-go", "status": "accepted"},
			{"type": "idea", "title": "Web App", "summary": "Descartar"},
		},
		"set_active_last": false,
	})
	if addOut["rev"].(float64) != 2 {
		t.Fatalf("expected rev 2, got %v", addOut["rev"])
	}

	// 3. update_node (prune n4)
	callToolJSON(t, srv, "update_node", map[string]any{
		"id":     "n4",
		"status": "pruned",
	})

	// 4. set_active_node -> n3
	callToolJSON(t, srv, "set_active_node", map[string]any{
		"id": "n3",
	})

	// 5. set_mode -> devil_advocate + premortem trigger
	modeOut := callToolJSON(t, srv, "set_mode", map[string]any{
		"mode":    "devil_advocate",
		"trigger": "premortem",
	})
	guidance := modeOut["guidance"].(string)
	if !strings.Contains(guidance, "Advogado do Diabo") || !strings.Contains(guidance, "premortem") {
		t.Fatalf("unexpected guidance: %s", guidance)
	}

	// 6. get_context reflects everything
	ctxOut := callToolJSON(t, srv, "get_context", map[string]any{})
	if ctxOut["mode"] != "devil_advocate" {
		t.Fatalf("expected devil_advocate, got %v", ctxOut["mode"])
	}
	active := ctxOut["active_node"].(map[string]any)
	if active["id"] != "n3" {
		t.Fatalf("expected active node n3, got %v", active["id"])
	}

	// 7. export_spec generates SPEC.md
	expOut := callToolJSON(t, srv, "export_spec", map[string]any{})
	specPath := expOut["output_path"].(string)
	if filepath.Base(specPath) != "SPEC.md" {
		t.Fatalf("expected SPEC.md, got %s", specPath)
	}
	specData, err := os.ReadFile(specPath)
	if err != nil {
		t.Fatalf("read exported SPEC.md: %v", err)
	}
	if !strings.Contains(string(specData), "Go single binary") {
		t.Fatalf("expected accepted decision in SPEC.md: %s", string(specData))
	}
	if !strings.Contains(string(specData), "~~Web App~~") {
		t.Fatalf("expected pruned branch in SPEC.md: %s", string(specData))
	}
}

func TestMCPServerProjectDirIsolation(t *testing.T) {
	defaultDir := t.TempDir()
	otherDir := t.TempDir()

	srv := New(store.New(store.DefaultPath(defaultDir)), defaultDir)

	callToolJSON(t, srv, "init_session", map[string]any{
		"topic":       "Outro Projeto",
		"project_dir": otherDir,
	})
	callToolJSON(t, srv, "add_nodes", map[string]any{
		"project_dir": otherDir,
		"nodes": []map[string]any{
			{"type": "decision", "title": "Isolado", "status": "accepted"},
		},
	})
	ctxOut := callToolJSON(t, srv, "get_context", map[string]any{
		"project_dir": otherDir,
	})
	if ctxOut["topic"] != "Outro Projeto" {
		t.Fatalf("expected Outro Projeto, got %v", ctxOut["topic"])
	}
	if _, err := os.Stat(store.DefaultPath(defaultDir)); !os.IsNotExist(err) {
		t.Fatalf("expected defaultDir to remain untouched")
	}
}
