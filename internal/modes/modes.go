package modes

import (
	"fmt"
	"strings"

	"ideatree/internal/store"
)

type Trigger string

const (
	TriggerNone            Trigger = ""
	TriggerInvertPremise   Trigger = "invert_premise"
	TriggerCutScope80      Trigger = "cut_scope_80"
	TriggerPremortem       Trigger = "premortem"
	TriggerFirstPrinciples Trigger = "first_principles"
)

func (t Trigger) Valid() bool {
	switch t {
	case TriggerNone, TriggerInvertPremise, TriggerCutScope80, TriggerPremortem, TriggerFirstPrinciples:
		return true
	default:
		return false
	}
}

type ModeSpec struct {
	ID          store.Mode `json:"id"`
	Label       string     `json:"label"`
	ShortDesc   string     `json:"short_desc"`
	Directives  []string   `json:"directives"`
}

func SpecFor(mode store.Mode) ModeSpec {
	switch mode {
	case store.ModeDevilAdvocate:
		return ModeSpec{
			ID:        store.ModeDevilAdvocate,
			Label:     "Advogado do Diabo",
			ShortDesc: "Atacar premissas, expor complexidade escondida e testar falhas.",
			Directives: []string{
				"Nao concorde rapidamente nem elogie a ideia atual.",
				"Antes de propor solucoes, ataque as premissas do no ativo e registre cada furo como no do tipo 'critique' via add_nodes.",
				"Procure complexidade escondida, atrito de UX, custo de manutencao, edge cases e dependencias frageis.",
				"Se uma premissa parecer fraca mas ainda incerta, registre um no do tipo 'question'.",
			},
		}
	case store.ModeConvergent:
		return ModeSpec{
			ID:        store.ModeConvergent,
			Label:     "Convergente",
			ShortDesc: "Cortar gordura, fechar decisoes e convergir para um MVP executavel.",
			Directives: []string{
				"Priorize decisoes concretas e corte escopo nao essencial.",
				"Promova nos fechados para status 'accepted' e pode caminhos descartados para 'pruned' via update_node.",
				"Registre definicoes finais como nos do tipo 'decision' com resumo curto e acionavel.",
				"Quando o escopo minimo estiver claro e sem bloqueios criticos, sugira chamar export_spec.",
			},
		}
	default:
		return ModeSpec{
			ID:        store.ModeDivergent,
			Label:     "Divergente",
			ShortDesc: "Gerar volume, conexoes improvaiveis e alternativas ortogonais sem filtro precoce.",
			Directives: []string{
				"Explore amplitude antes de escolher um unico caminho.",
				"Ramifique de 3 a 5 alternativas distintas no no ativo em uma unica chamada de add_nodes (tipos 'idea' ou 'question').",
				"Inclua pelo menos uma direcao nao obvia ou ortogonal ao caminho dominante.",
				"Evite podar ideias prematuramente neste modo; foque em abrir opcoes claras e contrastantes.",
			},
		}
	}
}

func TriggerInstruction(t Trigger) (string, error) {
	switch t {
	case TriggerNone:
		return "", nil
	case TriggerInvertPremise:
		return "GATILHO [invert_premise]: Assuma que a premissa central do no ativo esta invertida ou errada. Gere 3 ramificacoes alternativas partindo dessa inversao.", nil
	case TriggerCutScope80:
		return "GATILHO [cut_scope_80]: Corte 80% do escopo atual mantendo apenas o nucleo que entrega valor real. Proponha a versao radicalmente enxuta e aponte o que pode ser podado.", nil
	case TriggerPremortem:
		return "GATILHO [premortem]: Assuma que esta ideia fracassou em 6 meses. Liste de 3 a 4 causas concretas de falha como nos do tipo 'critique'.", nil
	case TriggerFirstPrinciples:
		return "GATILHO [first_principles]: Ignore solucoes convencionais. Quebre o problema nas restricoes tecnicas e de usuario irredutiveis e derive novos caminhos a partir delas.", nil
	default:
		return "", fmt.Errorf("unknown trigger %q (valid: invert_premise, cut_scope_80, premortem, first_principles)", t)
	}
}

func PromptGuidance(mode store.Mode, trigger Trigger) (string, error) {
	if !mode.Valid() {
		return "", fmt.Errorf("invalid mode %q", mode)
	}
	trigText, err := TriggerInstruction(trigger)
	if err != nil {
		return "", err
	}

	spec := SpecFor(mode)
	var b strings.Builder
	fmt.Fprintf(&b, "MODO ATIVO: %s (%s)\n", spec.Label, spec.ID)
	fmt.Fprintf(&b, "Objetivo: %s\n", spec.ShortDesc)
	b.WriteString("Regras de postura:\n")
	for _, d := range spec.Directives {
		fmt.Fprintf(&b, "- %s\n", d)
	}
	if trigText != "" {
		b.WriteString("\n")
		b.WriteString(trigText)
		b.WriteString("\n")
	}
	return b.String(), nil
}

func ServerInstructions() string {
	return strings.TrimSpace(`
Voce esta conectado ao servidor MCP 'ideatree', que mantem uma arvore de ideacao em .ideas/tree.json compartilhada em tempo real com a TUI (ideatree watch).

Fluxo obrigatorio durante uma sessao de ideacao:
1. Sempre chame get_context() antes de responder para ler o active_node_id, o modo cognitivo atual e podas/aceites que o usuario fez diretamente na TUI.
2. Quando estiver trabalhando em um projeto/workspace especifico, passe project_dir com o caminho absoluto da raiz desse projeto nas chamadas de tool (assim um unico servidor MCP global opera no .ideas/tree.json correto do projeto ativo).
3. Siga rigorosamente as diretrizes do modo cognitivo retornado por get_context() ou set_mode() (divergent, devil_advocate, convergent).
4. Persista toda nova ideia, critica, pergunta ou decisao no grafo usando add_nodes() ou update_node() em vez de deixar tudo apenas no texto linear do chat.
5. Respeite nos marcados como pruned (nao ressuscite ramos podados salvo pedido explicito).
6. Quando o usuario pedir para fechar ou consolidar o plano, use export_spec() para gerar o SPEC.md limpo.
`)
}
