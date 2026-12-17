package delivery

import (
	"fmt"
	"regexp"
	"strings"
)

// handoffFields são os campos de primeiro nível do contrato de handoff
// (docs-ai/agents/08-HANDOFF-CONTRACT.md), na ordem do bloco (TD-55).
var handoffFields = []string{
	"DELIVERY_ID", "TASK_CODE", "AGENT", "STATUS",
	"CONFIRMADO", "ASSUNCOES", "ARQUIVOS", "RISCOS", "SINAIS",
	"PROXIMO", "MOTIVO",
}

// handoffSingle são os campos de uma linha: valor obrigatório, sem repetição.
var handoffSingle = map[string]bool{
	"DELIVERY_ID": true, "TASK_CODE": true, "AGENT": true,
	"STATUS": true, "PROXIMO": true, "MOTIVO": true,
}

// handoffSignals são as chaves dentro de SINAIS, cada uma com sim ou nao.
var handoffSignals = []string{"SECURITY", "SUPPLY_CHAIN", "MIGRATION", "PERFORMANCE"}

var (
	// handoffFieldRe é um campo de primeiro nível: na coluna 0, em maiúsculas,
	// com qualificador opcional entre parênteses ("ARQUIVOS (staged):").
	handoffFieldRe = regexp.MustCompile(`^([A-Z][A-Z_]*)(?:[ \t]*\([^)\n]*\))?:(.*)$`)
	// handoffSignalRe é uma chave indentada dentro de SINAIS.
	handoffSignalRe = regexp.MustCompile(`^[ \t]+([A-Z][A-Z_]*):(.*)$`)
)

// checkHandoffContract confere content contra o contrato de handoff e devolve
// todos os problemas num erro só, para o subagente corrigir de uma vez:
// campos ausentes ou vazios, campo de uma linha repetido, STATUS fora de
// ok|bloqueado, DELIVERY_ID e AGENT diferentes dos argumentos, sinal ausente ou
// fora de sim|nao e, com STATUS ok, CONFIRMADO sem item. Campo a mais, texto
// em volta do bloco e cerca de código são aceitos (TD-55).
func checkHandoffContract(id, agent, content string) error {
	values := map[string][]string{}
	signals := map[string]string{}
	confirmed := 0
	current := ""
	for _, line := range strings.Split(content, "\n") {
		line = strings.TrimSuffix(line, "\r")
		if m := handoffFieldRe.FindStringSubmatch(line); m != nil {
			current = m[1]
			v := strings.TrimSpace(m[2])
			values[current] = append(values[current], v)
			if current == "CONFIRMADO" && v != "" {
				confirmed++
			}
			continue
		}
		switch current {
		case "SINAIS":
			if m := handoffSignalRe.FindStringSubmatch(line); m != nil {
				if _, seen := signals[m[1]]; !seen {
					signals[m[1]] = firstWord(m[2])
				}
			}
		case "CONFIRMADO":
			if t := strings.TrimSpace(line); t != "" && t != "-" && !strings.HasPrefix(t, "```") {
				confirmed++
			}
		}
	}

	var problems, missing []string
	for _, f := range handoffFields {
		vs, ok := values[f]
		switch {
		case !ok:
			missing = append(missing, f)
		case !handoffSingle[f]:
		case len(vs) > 1:
			problems = append(problems, f+" repetido")
		case vs[0] == "":
			problems = append(problems, f+" vazio")
		}
	}
	if len(missing) > 0 {
		problems = append([]string{"falta " + strings.Join(missing, ", ")}, problems...)
	}
	status := strings.ToLower(single(values, "STATUS"))
	if v := single(values, "STATUS"); v != "" && status != "ok" && status != "bloqueado" {
		problems = append(problems, fmt.Sprintf("STATUS %q inválido (use ok ou bloqueado)", v))
	}
	if v := single(values, "DELIVERY_ID"); v != "" && v != id {
		problems = append(problems, fmt.Sprintf("DELIVERY_ID %q diferente da delivery %s", v, id))
	}
	if v := single(values, "AGENT"); v != "" && v != agent {
		problems = append(problems, fmt.Sprintf("AGENT %q diferente do agent %s", v, agent))
	}
	if _, ok := values["SINAIS"]; ok {
		var absent []string
		for _, k := range handoffSignals {
			v, ok := signals[k]
			switch lv := strings.ToLower(v); {
			case !ok:
				absent = append(absent, k)
			case lv != "sim" && lv != "nao":
				problems = append(problems, fmt.Sprintf("%s %q inválido (use sim ou nao)", k, v))
			}
		}
		if len(absent) > 0 {
			problems = append(problems, "SINAIS sem "+strings.Join(absent, ", "))
		}
	}
	if _, ok := values["CONFIRMADO"]; ok && confirmed == 0 && status == "ok" {
		problems = append(problems, "CONFIRMADO vazio com STATUS: ok (traga a evidência: caminho, comando ou saída)")
	}
	if len(problems) == 0 {
		return nil
	}
	return fmt.Errorf("handoff fora do contrato (docs-ai/agents/08-HANDOFF-CONTRACT.md): %s", strings.Join(problems, "; "))
}

// single devolve o valor de um campo de uma linha que aparece uma vez só;
// ausente ou repetido devolve "".
func single(values map[string][]string, field string) string {
	if vs := values[field]; len(vs) == 1 {
		return vs[0]
	}
	return ""
}

// firstWord devolve o valor até o primeiro espaço, sem pontuação colada no
// fim: "nao — motivo" e "sim. Motivo" viram "nao" e "sim".
func firstWord(s string) string {
	if f := strings.Fields(s); len(f) > 0 {
		return strings.TrimRight(f[0], ".,;:")
	}
	return ""
}
