package delivery

import (
	"fmt"
	"strings"
	"testing"
)

// validHandoff é o bloco do contrato (08-HANDOFF-CONTRACT.md) preenchido.
const validHandoff = "DELIVERY_ID: DEL-001\n" +
	"TASK_CODE: TASK-001\n" +
	"AGENT: code-reviewer\n" +
	"STATUS: ok\n" +
	"\n" +
	"CONFIRMADO:\n" +
	"  - internal/emprestimo/multa.go: multa por dia de atraso, go test ok\n" +
	"\n" +
	"ASSUNCOES:\n" +
	"\n" +
	"ARQUIVOS:\n" +
	"  - internal/emprestimo/multa.go — revisado\n" +
	"\n" +
	"RISCOS:\n" +
	"  - multa sem teto\n" +
	"\n" +
	"SINAIS:\n" +
	"  SECURITY: nao — sem auth\n" +
	"  SUPPLY_CHAIN: nao — sem dependência\n" +
	"  MIGRATION: nao — sem tabela\n" +
	"  PERFORMANCE: nao — sem consulta\n" +
	"\n" +
	"PROXIMO: qa-validation\n" +
	"MOTIVO: revisão sem bloqueio\n"

func TestCheckHandoffContract(t *testing.T) {
	repl := func(old, new string) string {
		if !strings.Contains(validHandoff, old) {
			panic("trecho ausente: " + old)
		}
		return strings.Replace(validHandoff, old, new, 1)
	}
	cases := []struct {
		name    string
		content string
		want    []string // nil: aceito
	}{
		{"bloco completo", validHandoff, nil},
		{"dentro de cerca de código", "```\n" + validHandoff + "```\n", nil},
		{"com CRLF", strings.ReplaceAll(validHandoff, "\n", "\r\n"), nil},
		{"campo extra antes de CONFIRMADO", repl("CONFIRMADO:\n", "NAO_FAZER:\n  - mexer no cadastro\n\nCONFIRMADO:\n"), nil},
		{"bloqueado sem item em CONFIRMADO", strings.Replace(repl("STATUS: ok\n", "STATUS: bloqueado\n"), "  - internal/emprestimo/multa.go: multa por dia de atraso, go test ok\n", "", 1), nil},
		{"CONFIRMADO na mesma linha", repl("CONFIRMADO:\n  - internal", "CONFIRMADO: internal"), nil},
		{"SIM e Nao em maiúscula", repl("SECURITY: nao", "SECURITY: SIM"), nil},
		// Formas vistas nos handoffs reais da demo, que seguem o contrato.
		{"campo com qualificador entre parênteses", repl("CONFIRMADO:\n", "CONFIRMADO (critérios do handoff 04):\n"), nil},
		{"ARQUIVOS com qualificador", repl("ARQUIVOS:\n", "ARQUIVOS (staged, conferidos no git status):\n"), nil},
		{"sinal com ponto colado", repl("SECURITY: nao — sem auth", "SECURITY: sim. Toca a autenticação"), nil},
		{"sinal com vírgula colada", repl("MIGRATION: nao", "MIGRATION: nao,"), nil},
		{"texto em volta", "Resumo da revisão.\n\n" + validHandoff + "\nFim.\n", nil},

		{"STATUS concluido", repl("STATUS: ok", "STATUS: concluido"), []string{`STATUS "concluido" inválido (use ok ou bloqueado)`}},
		{"STATUS copiado do modelo", repl("STATUS: ok", "STATUS: ok | bloqueado"), []string{`STATUS "ok | bloqueado" inválido`}},
		{"STATUS repetido", validHandoff + "STATUS: bloqueado\n", []string{"STATUS repetido"}},
		{"sem CONFIRMADO", repl("CONFIRMADO:\n  - internal/emprestimo/multa.go: multa por dia de atraso, go test ok\n", ""), []string{"falta CONFIRMADO"}},
		{"ok com CONFIRMADO vazio", repl("  - internal/emprestimo/multa.go: multa por dia de atraso, go test ok\n", ""), []string{"CONFIRMADO vazio com STATUS: ok"}},
		{"sem vários campos", "STATUS: ok\nPROXIMO: qa-validation\n", []string{"falta DELIVERY_ID, TASK_CODE, AGENT, CONFIRMADO, ASSUNCOES, ARQUIVOS, RISCOS, SINAIS, MOTIVO"}},
		{"campo indentado não conta", repl("TASK_CODE: TASK-001", "  TASK_CODE: TASK-001"), []string{"falta TASK_CODE"}},
		{"campo em negrito não conta", repl("TASK_CODE: TASK-001", "**TASK_CODE:** TASK-001"), []string{"falta TASK_CODE"}},
		{"MOTIVO vazio", repl("MOTIVO: revisão sem bloqueio", "MOTIVO:"), []string{"MOTIVO vazio"}},
		{"DELIVERY_ID de outra delivery", repl("DELIVERY_ID: DEL-001", "DELIVERY_ID: DEL-002"), []string{`DELIVERY_ID "DEL-002" diferente da delivery DEL-001`}},
		{"AGENT de outro subagente", repl("AGENT: code-reviewer", "AGENT: dev-implementation"), []string{`AGENT "dev-implementation" diferente do agent code-reviewer`}},
		{"sinal ausente", repl("  MIGRATION: nao — sem tabela\n", ""), []string{"SINAIS sem MIGRATION"}},
		{"sinal fora de SINAIS não conta", repl("  MIGRATION: nao — sem tabela\n", "") + "  MIGRATION: nao\n", []string{"SINAIS sem MIGRATION"}},
		{"parênteses sem dois-pontos depois não é campo", repl("TASK_CODE: TASK-001", "TASK_CODE (x) TASK-001"), []string{"falta TASK_CODE"}},
		{"CONFIRMACAO não vale por CONFIRMADO", repl("CONFIRMADO:\n", "CONFIRMACAO DOS ACHADOS:\n"), []string{"falta CONFIRMADO"}},
		{"sinal com valor inválido", repl("PERFORMANCE: nao", "PERFORMANCE: talvez"), []string{`PERFORMANCE "talvez" inválido (use sim ou nao)`}},
		{"sinal copiado do modelo", repl("SECURITY: nao", "SECURITY: sim|nao"), []string{`SECURITY "sim|nao" inválido`}},
		{
			"todos os problemas de uma vez",
			repl("STATUS: ok", "STATUS: concluido")[len("DELIVERY_ID: DEL-001\n"):],
			[]string{"falta DELIVERY_ID", `STATUS "concluido" inválido`},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := checkHandoffContract("DEL-001", "code-reviewer", c.content)
			if c.want == nil {
				if err != nil {
					t.Fatalf("recusou bloco válido: %v", err)
				}
				return
			}
			if err == nil {
				t.Fatalf("aceitou; quer erro com %q", c.want)
			}
			if !strings.Contains(err.Error(), "fora do contrato") {
				t.Errorf("erro sem \"fora do contrato\": %v", err)
			}
			for _, w := range c.want {
				if !strings.Contains(err.Error(), w) {
					t.Errorf("erro = %v\nquer trecho %q", err, w)
				}
			}
		})
	}
}

func TestPutHandoffContrato(t *testing.T) {
	contract := `"delivery_id_pattern": "^DEL-[0-9]{3}$", "delivery_prefixes": ["DEL"], "handoff_contract": true`
	cases := []struct {
		name, fields, content string
		ok                    bool
	}{
		{"ligado aceita o bloco", contract, validHandoff, true},
		{"ligado recusa fora do contrato", contract, "STATUS: concluido\n", false},
		{"desligado aceita qualquer texto", `"delivery_id_pattern": "^DEL-[0-9]{3}$", "delivery_prefixes": ["DEL"]`, "STATUS: concluido\n", true},
		{"false explícito aceita qualquer texto", `"delivery_id_pattern": "^DEL-[0-9]{3}$", "delivery_prefixes": ["DEL"], "handoff_contract": false`, "STATUS: concluido\n", true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			cfg := project(t, c.fields, handoffFiles())
			before := snapshot(t, cfg.Root())
			_, err := PutHandoff(cfg, "DEL-001", "code-reviewer", c.content)
			if c.ok && err != nil {
				t.Fatalf("recusou: %v", err)
			}
			if !c.ok {
				if err == nil || !strings.Contains(err.Error(), "fora do contrato") {
					t.Fatalf("erro = %v, quer \"fora do contrato\"", err)
				}
				// A mensagem começa uma vez só por "handoff" (o MCP ainda põe
				// "handoff não gravado: " na frente).
				if !strings.HasPrefix(err.Error(), "handoff fora do contrato") {
					t.Errorf("erro = %q, quer começar por \"handoff fora do contrato\", sem prefixo repetido", err)
				}
				if after := snapshot(t, cfg.Root()); fmt.Sprint(after) != fmt.Sprint(before) {
					t.Errorf("recusa gravou algo no projeto")
				}
			}
		})
	}
}

func FuzzCheckHandoffContract(f *testing.F) {
	f.Add(validHandoff)
	f.Add("STATUS:\nSTATUS:\nSINAIS:\n  SECURITY:\n")
	f.Add("SINAIS:\n\t:\n  A:")
	f.Add("\r\n\r")
	f.Fuzz(func(t *testing.T, content string) {
		err := checkHandoffContract("DEL-001", "code-reviewer", content)
		if err != nil && !strings.Contains(err.Error(), "fora do contrato") {
			t.Fatalf("erro sem \"fora do contrato\": %v", err)
		}
	})
}
