# ideatree

Ferramenta de ideacao em arvore no terminal no modelo **MCP Server + TUI Watch Mode** compartilhando `.ideas/tree.json` como fonte unica de verdade.

```text
[ AI CLI (Antigravity / Claude / Codex) ]
          ▲  │ (MCP via stdio)
          │  ▼
     [ ideatree mcp ] ──(lock + replace atomico)──► [ .ideas/tree.json ] ◄──(fsnotify)── [ ideatree watch ]
                                                             ▲                                     │
                                                             └────(foco / aceite / poda / modo)────┘
```

## Instalacao rapida (via npm / npx — sem precisar de Go)

### 1. Configurar o MCP Server (zero instalacao previa)

Adicione no `mcp_config.json` da sua AI CLI (Antigravity, Claude Code ou Codex):

```json
{
  "mcpServers": {
    "ideatree": {
      "type": "stdio",
      "command": "npx",
      "args": ["-y", "@masteryogo/ideatree", "mcp"]
    }
  }
}
```

### 2. Abrir a TUI em modo Watch

Direto via `npx`:

```powershell
npx @masteryogo/ideatree watch
```

Ou instale globalmente para abertura instantanea:

```powershell
npm install -g @masteryogo/ideatree
ideatree watch
```

> Os binarios nativos sao distribuidos via `optionalDependencies` por plataforma (`win32-x64`, `darwin-arm64`, `darwin-x64`, `linux-x64`, `linux-arm64`) — sem `postinstall` e sem precisar do Go instalado.

## Uso basico

1. Em um painel do terminal (split do Windows Terminal ou tmux), abra o observador:

```powershell
ideatree watch
```

2. No outro painel, converse normalmente com sua AI CLI conectada ao MCP `ideatree` — ou inicialize manualmente:

```powershell
ideatree init "Meu novo projeto" --summary "Contexto inicial"
```

3. Compile as decisoes aceitas para `SPEC.md` (via atalho `e` na TUI, tool `export_spec`, ou CLI):

```powershell
ideatree export
```

## Tools MCP

| Tool | Descricao |
| :--- | :--- |
| `init_session` | Cria `.ideas/tree.json` com o no raiz `n1` |
| `get_context` | Retorna no ativo, caminho ate a raiz, filhos, scratchpad de aceitos e regras do modo atual |
| `add_nodes` | Insere varios nos (`idea`, `decision`, `critique`, `question`) em lote |
| `update_node` | Altera status (`open`, `accepted`, `pruned`), tipo, titulo ou resumo |
| `set_active_node` | Move o foco ativo da sessao |
| `set_mode` | Alterna modo (`divergent`, `devil_advocate`, `convergent`) e gatilhos (`invert_premise`, `cut_scope_80`, `premortem`, `first_principles`) |
| `export_spec` | Gera `SPEC.md` a partir dos nos `accepted` (ignorando ramos `pruned`) |

> Todas as tools aceitam `project_dir` opcional para trabalhar em workspaces especificos quando o servidor MCP roda globalmente.

## Atalhos da TUI (`ideatree watch`)

| Tecla | Acao |
| :--- | :--- |
| `j` / `k` ou `↑` / `↓` | Navega pelos nos |
| `g` / `G` | Vai para o primeiro / ultimo no |
| `Enter` | Define o no selecionado como `active_node_id` |
| `a` | Marca como `accepted` (promove ao Scratchpad) |
| `x` | Poda o ramo (`pruned`) |
| `o` | Reabre o no (`open`) |
| `m` | Alterna o modo cognitivo (`Divergente` → `Advogado do Diabo` → `Convergente`) |
| `e` | Exporta `SPEC.md` |
| `r` | Recarrega manualmente do disco |
| `q` | Sai da TUI |

## Desenvolvimento e Release

Compilar localmente (requer Go):

```powershell
go test -count=1 ./...
go build -o ideatree.exe ./cmd/ideatree
```

Gerar todos os pacotes npm localmente em `dist/npm/`:

```powershell
node scripts/build-npm-packages.mjs --version 0.1.0
```

Publicar uma nova versao via GitHub Actions (`.github/workflows/release.yml`):

1. Configure `NPM_TOKEN` nos Secrets do repositorio `masteryogo/ideatree` (ou npm Trusted Publishing).
2. Crie e envie uma tag semver:

```powershell
git tag v0.1.0
git push origin v0.1.0
```
