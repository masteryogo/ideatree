# ideatree

[English](https://github.com/masteryogo/ideatree/blob/main/README.md) · **Português (Brasil)**

[![npm version](https://img.shields.io/npm/v/%40masteryogo%2Fideatree?color=22C55E)](https://www.npmjs.com/package/@masteryogo/ideatree)
[![Release](https://github.com/masteryogo/ideatree/actions/workflows/release.yml/badge.svg)](https://github.com/masteryogo/ideatree/actions/workflows/release.yml)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](https://github.com/masteryogo/ideatree)

Ferramenta de **ideação em árvore no terminal** no modelo **MCP Server + TUI em modo Watch**, compartilhando `.ideas/tree.json` como fonte única de verdade.

Você continua conversando no seu agente de código preferido (**Antigravity**, **Claude Code** ou **Codex**) enquanto a árvore de ideias, críticas e decisões é mantida em `.ideas/tree.json` — e, **opcionalmente**, acompanha e manipula tudo em tempo real na TUI no painel ao lado, sem precisar instalar Go nem clonar repositório.

![ideatree — Arquitetura MCP + TUI Watch](https://raw.githubusercontent.com/masteryogo/ideatree/main/docs/image.png)

> **Abrir a TUI não é obrigatório:** depois de conectar o MCP, o próprio agente de código inicia e encerra o `ideatree mcp` automaticamente em segundo plano. Você já pode usar a árvore, os modos cognitivos, os gatilhos e o `export_spec` só pelo chat — e abrir o `ideatree watch` apenas quando quiser visualizar ou intervir pelo teclado.

## Por que existe

Chats lineares são ótimos para respostas diretas, mas ruins para pensar de verdade: ideias boas morrem no scroll e o modelo tende a concordar rápido demais. O **ideatree** impõe uma mecânica de pensamento sem trocar seu agente de código:

- **Pensamento em árvore, não em lista:** ramifique caminhos, pode ramos ruins e mude o foco sem poluir o contexto.
- **Modos de atrito controlado:** alterne entre *Divergente*, *Advogado do Diabo* e *Convergente* conforme a fase da ideia.
- **Scratchpad vivo:** decisões marcadas como `accepted` ficam registradas e viram um `SPEC.md` limpo em um comando ou atalho.
- **Zero lock-in:** seu agente de código continua cuidando do modelo, da autenticação e do contexto do repositório; o `ideatree` cuida só do grafo e da UX.

---

## Instalação rápida (via npm / npx)

Não precisa de Go nem de `git clone`. Os binários nativos são entregues automaticamente via `optionalDependencies` por plataforma (`win32-x64`, `darwin-arm64`, `darwin-x64`, `linux-x64`, `linux-arm64`), sem script `postinstall`.

### 1. Conectar o MCP Server no seu agente de código

**Antigravity (CLI e App)** — adicione em `~/.gemini/config/mcp_config.json`:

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

**Claude Code:**

```bash
claude mcp add ideatree -- npx -y @masteryogo/ideatree mcp
```

**Codex CLI** — adicione em `~/.codex/config.toml`:

```toml
[mcp_servers.ideatree]
command = "npx"
args = ["-y", "@masteryogo/ideatree", "mcp"]
```

### 2. Abrir a TUI em modo Watch *(opcional)*

Você **não precisa** abrir a TUI para usar o `ideatree` no seu agente de código — o MCP já funciona sozinho. Abra o modo Watch apenas quando quiser enxergar a árvore ao vivo e podar/focar pelo teclado (inclusive no meio de uma sessão já iniciada):

Direto via `npx` (sem instalar nada antes):

```bash
npx -y @masteryogo/ideatree watch
```

Ou instale globalmente para abertura instantânea no dia a dia:

```bash
npm install -g @masteryogo/ideatree
ideatree watch
```

---

## Fluxo de uso

**Só pelo chat (sem abrir nada no terminal):**
1. Abra seu agente de código na pasta do projeto e peça para iniciar uma sessão no `ideatree` (ex.: *"usa o ideatree para explorar ideias sobre X"*).
2. O agente cria e manipula `.ideas/tree.json` automaticamente (ramifica, troca modos cognitivos, aceita/poda nós e gera `SPEC.md`).

**Com a TUI em modo Watch no painel lateral *(opcional)*:**
1. Abra um split no terminal (Windows Terminal / tmux) na pasta do projeto e rode:
   ```bash
   ideatree watch
   ```
2. No outro painel, converse normalmente no seu agente de código (ou inicialize a sessão manualmente):
   ```bash
   ideatree init "Meu novo projeto" --summary "Contexto inicial"
   ```
3. Navegue na árvore pela TUI (`Enter` para trocar o foco, `a` para aceitar, `x` para podar, `m` para trocar o modo) e continue conversando no agente — ele lê o novo estado automaticamente via `get_context()`.
4. Quando o escopo fechar, aperte `e` na TUI (ou rode `ideatree export` / peça `export_spec` no chat) para compilar as decisões aceitas em `SPEC.md`.

---

## Modos cognitivos e gatilhos

| Modo | Postura aplicada ao agente de código |
| :--- | :--- |
| `divergent` | Gera volume (3–5 ramificações distintas por turno) e alternativas ortogonais sem filtrar cedo demais |
| `devil_advocate` | Ataca premissas, caça complexidade escondida e registra furos como nós `critique` antes de propor soluções |
| `convergent` | Corta gordura, promove decisões finais para `accepted`, poda caminhos secundários e prepara o `SPEC.md` |

Gatilhos de desbloqueio aceitos em `set_mode(mode, trigger)`:
- `invert_premise` — inverte a premissa central do nó ativo
- `cut_scope_80` — elimina 80% do escopo mantendo só o núcleo de valor
- `premortem` — lista causas concretas de falha assumindo fracasso em 6 meses
- `first_principles` — reduz o problema às restrições técnicas irredutíveis

---

## Tools MCP

| Tool | Descrição |
| :--- | :--- |
| `init_session` | Cria `.ideas/tree.json` com o nó raiz `n1` |
| `get_context` | Retorna nó ativo, caminho até a raiz, filhos diretos, scratchpad de aceitos e regras do modo atual |
| `add_nodes` | Insere vários nós (`idea`, `decision`, `critique`, `question`) em lote |
| `update_node` | Altera status (`open`, `accepted`, `pruned`), tipo, título ou resumo |
| `set_active_node` | Move o foco ativo da sessão |
| `set_mode` | Alterna o modo cognitivo e opcionalmente dispara um gatilho de desbloqueio |
| `export_spec` | Compila nós `accepted` (ignorando ramos `pruned`), riscos abertos e caminhos descartados em `SPEC.md` |

> Todas as tools aceitam `project_dir` opcional para operar em workspaces específicos quando o servidor MCP roda globalmente.

---

## Atalhos da TUI (`ideatree watch`)

| Tecla | Ação |
| :--- | :--- |
| `j` / `k` ou `↑` / `↓` | Navega pelos nós |
| `g` / `G` | Vai para o primeiro / último nó |
| `Enter` | Define o nó selecionado como `active_node_id` |
| `a` | Marca como `accepted` (promove ao Scratchpad) |
| `x` | Poda o ramo (`pruned`) |
| `o` | Reabre o nó (`open`) |
| `m` | Alterna o modo cognitivo (`Divergente` → `Advogado do Diabo` → `Convergente`) |
| `e` | Exporta `SPEC.md` |
| `r` | Recarrega manualmente do disco |
| `q` | Sai da TUI |

---

## Desenvolvimento e Release

Compilar e testar localmente (requer Go):

```powershell
go vet ./...
go test -count=1 ./...
go build -o ideatree.exe ./cmd/ideatree
```

Gerar todos os pacotes npm localmente em `dist/npm/`:

```powershell
node scripts/build-npm-packages.mjs --version 0.1.0
```

Publicar uma nova versão via GitHub Actions (`.github/workflows/release.yml`):

1. Configure o secret `NPM_TOKEN` no repositório com um **Granular Access Token** (`Read and write` + **Bypass 2FA** habilitado).
2. Crie e envie uma tag semver:
   ```powershell
   git tag v0.1.1
   git push origin v0.1.1
   ```
