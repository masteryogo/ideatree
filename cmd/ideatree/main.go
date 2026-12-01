package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"ideatree/internal/exporter"
	"ideatree/internal/mcpserver"
	"ideatree/internal/store"
	"ideatree/internal/tui"
)

var version = "0.1.0"

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	cmd := os.Args[1]
	args := os.Args[2:]

	var err error
	switch cmd {
	case "mcp":
		err = runMCP(args)
	case "watch":
		err = runWatch(args)
	case "init":
		err = runInit(args)
	case "export":
		err = runExport(args)
	case "version", "--version", "-v":
		fmt.Printf("ideatree %s\n", version)
		return
	case "help", "--help", "-h":
		printUsage()
		return
	default:
		fmt.Fprintf(os.Stderr, "Comando desconhecido: %s\n\n", cmd)
		printUsage()
		os.Exit(1)
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "erro: %v\n", err)
		os.Exit(1)
	}
}

func resolvePaths(dirFlag, fileFlag string) (workDir string, treePath string, err error) {
	if dirFlag == "" {
		workDir, err = os.Getwd()
		if err != nil {
			return "", "", err
		}
	} else {
		workDir, err = filepath.Abs(dirFlag)
		if err != nil {
			return "", "", err
		}
	}

	if fileFlag != "" {
		if filepath.IsAbs(fileFlag) {
			treePath = fileFlag
		} else {
			treePath = filepath.Join(workDir, fileFlag)
		}
	} else {
		treePath = store.DefaultPath(workDir)
	}
	return workDir, treePath, nil
}

func runMCP(args []string) error {
	fs := flag.NewFlagSet("mcp", flag.ContinueOnError)
	dirFlag := fs.String("dir", "", "Diretorio raiz do projeto (padrao: diretorio atual)")
	fileFlag := fs.String("file", "", "Caminho customizado para tree.json (padrao: .ideas/tree.json)")
	if err := fs.Parse(args); err != nil {
		return err
	}

	workDir, treePath, err := resolvePaths(*dirFlag, *fileFlag)
	if err != nil {
		return err
	}

	srv := mcpserver.New(store.New(treePath), workDir)
	return srv.ServeStdio()
}

func runWatch(args []string) error {
	fs := flag.NewFlagSet("watch", flag.ContinueOnError)
	dirFlag := fs.String("dir", "", "Diretorio raiz do projeto (padrao: diretorio atual)")
	fileFlag := fs.String("file", "", "Caminho customizado para tree.json (padrao: .ideas/tree.json)")
	if err := fs.Parse(args); err != nil {
		return err
	}

	workDir, treePath, err := resolvePaths(*dirFlag, *fileFlag)
	if err != nil {
		return err
	}

	return tui.Run(store.New(treePath), workDir)
}

func runInit(args []string) error {
	fs := flag.NewFlagSet("init", flag.ContinueOnError)
	dirFlag := fs.String("dir", "", "Diretorio raiz do projeto (padrao: diretorio atual)")
	fileFlag := fs.String("file", "", "Caminho customizado para tree.json (padrao: .ideas/tree.json)")
	summaryFlag := fs.String("summary", "", "Resumo inicial do no raiz")
	forceFlag := fs.Bool("force", false, "Sobrescreve uma sessao existente")

	// Allow flags either before or after the positional topic (e.g. `ideatree init "Tema" --summary "..."`).
	reordered := reorderFlagsFirst(args, map[string]bool{
		"-dir": true, "--dir": true,
		"-file": true, "--file": true,
		"-summary": true, "--summary": true,
	}, map[string]bool{
		"-force": true, "--force": true,
	})
	if err := fs.Parse(reordered); err != nil {
		return err
	}

	topic := strings.TrimSpace(strings.Join(fs.Args(), " "))
	if topic == "" {
		return fmt.Errorf("informe o tema: ideatree init \"Seu tema aqui\"")
	}

	_, treePath, err := resolvePaths(*dirFlag, *fileFlag)
	if err != nil {
		return err
	}

	st := store.New(treePath)
	tree, err := st.Init(topic, *summaryFlag, *forceFlag)
	if err != nil {
		return err
	}

	fmt.Printf("Sessao criada em %s (tema: %q, rev: %d)\n", st.Path(), tree.Topic, tree.Rev)
	return nil
}

func reorderFlagsFirst(args []string, valueFlags map[string]bool, boolFlags map[string]bool) []string {
	var flagsPart []string
	var posPart []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			posPart = append(posPart, args[i:]...)
			break
		}
		if boolFlags[a] || hasPrefixMatch(a, boolFlags) {
			flagsPart = append(flagsPart, a)
			continue
		}
		if valueFlags[a] {
			flagsPart = append(flagsPart, a)
			if i+1 < len(args) {
				i++
				flagsPart = append(flagsPart, args[i])
			}
			continue
		}
		if hasPrefixMatch(a, valueFlags) {
			flagsPart = append(flagsPart, a)
			continue
		}
		posPart = append(posPart, a)
	}
	return append(flagsPart, posPart...)
}

func hasPrefixMatch(arg string, flagSet map[string]bool) bool {
	eq := strings.IndexByte(arg, '=')
	if eq <= 0 {
		return false
	}
	return flagSet[arg[:eq]]
}

func runExport(args []string) error {
	fs := flag.NewFlagSet("export", flag.ContinueOnError)
	dirFlag := fs.String("dir", "", "Diretorio raiz do projeto (padrao: diretorio atual)")
	fileFlag := fs.String("file", "", "Caminho customizado para tree.json (padrao: .ideas/tree.json)")
	outFlag := fs.String("out", "SPEC.md", "Arquivo de saida Markdown (padrao: SPEC.md)")
	if err := fs.Parse(args); err != nil {
		return err
	}

	workDir, treePath, err := resolvePaths(*dirFlag, *fileFlag)
	if err != nil {
		return err
	}

	st := store.New(treePath)
	tree, err := st.Load()
	if err != nil {
		return err
	}

	outPath := *outFlag
	if !filepath.IsAbs(outPath) {
		outPath = filepath.Join(workDir, outPath)
	}

	res, err := exporter.WriteSpec(tree, outPath)
	if err != nil {
		return err
	}

	fmt.Printf("Exportado %s (%d aceitos, %d riscos abertos, %d descartados)\n",
		res.OutputPath, res.AcceptedCount, res.OpenRisks, res.PrunedCount)
	return nil
}

func printUsage() {
	fmt.Print(`ideatree — Pensamento em arvore no terminal (MCP Server + TUI Watch Mode)

Uso:
  ideatree init "Tema" [--summary "..."] [--force]   Cria .ideas/tree.json
  ideatree mcp [--dir DIR] [--file PATH]             Inicia o servidor MCP via stdio
  ideatree watch [--dir DIR] [--file PATH]           Abre a TUI observando .ideas/tree.json
  ideatree export [--out SPEC.md] [--dir DIR]        Compila nos accepted em SPEC.md
  ideatree version                                   Mostra a versao
`)
}
