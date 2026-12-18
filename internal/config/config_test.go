// Portado de github.com/rodrigodosanjosoliveira/pipeline-ai/internal/config/config_test.go @ 0eac73a (MIT).
// Alterações: casos originais mantidos, adaptados ao novo formato (TD-07, TD-09,
// TD-14) com comentário onde o comportamento mudou; novos casos para os campos e
// validações do .pipeline-claude.json (módulo repetido, TD-28; report_writers,
// TD-35); alvo de fuzz FuzzDecode.

package config

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
	"unicode"
)

func writeConfig(t *testing.T, dir, body string) string {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	path := filepath.Join(dir, FileName)
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
	return path
}

// validBody era "desktop" no original; a v1 não aceita esse tipo (TD-07, TD-51).
const validBody = `{
  "version": 1,
  "project_type": "api",
  "database": "postgres",
  "git_provider": "github",
  "protected_paths": ["internal/", "cmd/", "frontend/src/"],
  "editor_agents": ["dev-implementation", "test-writer"],
  "security_surface_paths": ["internal/auth/", "go.mod"]
}`

// baseFields é a configuração mínima válida usada pelos casos de validação.
func baseFields() map[string]any {
	return map[string]any{
		"version":         1,
		"project_type":    "api",
		"database":        "postgres",
		"git_provider":    "github",
		"protected_paths": []any{"internal/", "docs-ai/"},
	}
}

// bodyWith devolve a configuração mínima com as chaves de over sobrescritas.
// Valor nil remove a chave.
func bodyWith(t *testing.T, over map[string]any) string {
	t.Helper()
	m := baseFields()
	for k, v := range over {
		if v == nil {
			delete(m, k)
			continue
		}
		m[k] = v
	}
	b, err := json.Marshal(m)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	return string(b)
}

func loadBody(t *testing.T, body string) *Config {
	t.Helper()
	dir := t.TempDir()
	writeConfig(t, dir, body)
	c, err := Load(dir)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	return c
}

func TestFindSobeAteAraiz(t *testing.T) {
	root := t.TempDir()
	writeConfig(t, root, validBody)
	deep := filepath.Join(root, "a", "b", "c")
	if err := os.MkdirAll(deep, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}

	got, err := Find(deep)
	if err != nil {
		t.Fatalf("Find: %v", err)
	}
	want := filepath.Join(root, FileName)
	if got != want {
		t.Errorf("Find = %q, quer %q", got, want)
	}
}

func TestFindSemConfig(t *testing.T) {
	// t.TempDir() fica sob /tmp; se existir um .pipeline-claude.json acima, o
	// teste perde o sentido. Checamos o tipo de erro, não a ausência absoluta.
	dir := t.TempDir()
	if _, err := Find(dir); err == nil {
		t.Skip("existe um " + FileName + " acima de " + dir + "; nada a testar")
	} else if !errors.Is(err, ErrNotFound) {
		t.Errorf("erro = %v, quer ErrNotFound", err)
	}
}

func TestLoadSemConfig(t *testing.T) {
	dir := t.TempDir()
	if _, err := Find(dir); err == nil {
		t.Skip("existe um " + FileName + " acima de " + dir + "; nada a testar")
	}
	if _, err := Load(dir); !errors.Is(err, ErrNotFound) {
		t.Errorf("Load erro = %v, quer ErrNotFound", err)
	}
}

// Diferente do original, que seguia subindo: um diretório com o nome do arquivo
// é configuração ilegível, e subir poderia carregar a configuração de outro
// projeto (falha fechada, TD-08).
func TestFindDiretorioComNomeDoArquivo(t *testing.T) {
	root := t.TempDir()
	writeConfig(t, root, validBody)
	sub := filepath.Join(root, "sub")
	if err := os.MkdirAll(filepath.Join(sub, FileName), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	_, err := Find(sub)
	if err == nil || errors.Is(err, ErrNotFound) {
		t.Fatalf("Find erro = %v, quer erro diferente de ErrNotFound", err)
	}
}

// Erro de acesso ao procurar o arquivo não pode virar "não encontrado" nem
// pular para a configuração de um diretório acima (falha fechada, TD-08).
func TestFindSemPermissao(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("permissão de diretório não se aplica neste ambiente")
	}
	root := t.TempDir()
	writeConfig(t, root, validBody)
	locked := filepath.Join(root, "trancado")
	deep := filepath.Join(locked, "a")
	if err := os.MkdirAll(deep, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.Chmod(locked, 0o000); err != nil {
		t.Fatalf("chmod: %v", err)
	}
	t.Cleanup(func() { _ = os.Chmod(locked, 0o755) })

	_, err := Find(deep)
	if err == nil || errors.Is(err, ErrNotFound) {
		t.Fatalf("Find erro = %v, quer erro de acesso", err)
	}
}

func TestLoadRoot(t *testing.T) {
	root := t.TempDir()
	writeConfig(t, root, validBody)
	deep := filepath.Join(root, "x", "y")
	if err := os.MkdirAll(deep, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	c, err := Load(deep)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if c.Root() != root {
		t.Errorf("Root = %q, quer %q", c.Root(), root)
	}
}

func TestLoadValidacao(t *testing.T) {
	tests := []struct {
		name    string
		body    string
		wantErr string // trecho esperado na mensagem; vazio = sem erro
	}{
		// Casos do original.
		{name: "config válida", body: validBody},
		{
			// Original: "config válida cli". A v1 não aceita cli (TD-07, TD-51).
			name:    "project_type cli fora da v1",
			body:    bodyWith(t, map[string]any{"project_type": "cli"}),
			wantErr: "project_type",
		},
		{
			name: "enabled_modules válidos",
			body: bodyWith(t, map[string]any{"enabled_modules": []any{"data-model", "release-ops"}}),
		},
		{
			name:    "enabled_modules com módulo inválido",
			body:    bodyWith(t, map[string]any{"enabled_modules": []any{"modulo-inexistente"}}),
			wantErr: "enabled_modules",
		},
		{
			name:    "enabled_modules com item vazio",
			body:    bodyWith(t, map[string]any{"enabled_modules": []any{""}}),
			wantErr: "enabled_modules",
		},
		{
			// Repetição não tem significado e os templates a recusam (TD-28).
			name:    "enabled_modules com módulo repetido",
			body:    bodyWith(t, map[string]any{"enabled_modules": []any{"data-model", "release-ops", "data-model"}}),
			wantErr: `enabled_modules[2] "data-model" repetido`,
		},
		{
			name:    "project_type ausente",
			body:    bodyWith(t, map[string]any{"project_type": nil}),
			wantErr: "project_type",
		},
		{
			name:    "project_type inválido",
			body:    bodyWith(t, map[string]any{"project_type": "mobile"}),
			wantErr: "project_type",
		},
		{
			name:    "protected_paths vazio",
			body:    bodyWith(t, map[string]any{"protected_paths": []any{}}),
			wantErr: "protected_paths",
		},
		{
			name:    "version futura",
			body:    bodyWith(t, map[string]any{"version": 99}),
			wantErr: "version",
		},
		{
			name:    "JSON malformado",
			body:    `{"version":1,`,
			wantErr: "JSON inválido",
		},

		// Original assumia version 1 quando ausente; agora é obrigatória (TD-14).
		{
			name:    "version ausente",
			body:    bodyWith(t, map[string]any{"version": nil}),
			wantErr: "version",
		},
		{
			name:    "campo desconhecido",
			body:    bodyWith(t, map[string]any{"protect_paths": []any{"x/"}}),
			wantErr: "protect_paths",
		},
		{
			name:    "campo desconhecido aninhado",
			body:    bodyWith(t, map[string]any{"report_schema": map[string]any{"section_level": 2, "extra": 1}}),
			wantErr: "extra",
		},
		{
			name:    "conteúdo depois do objeto",
			body:    bodyWith(t, nil) + ` {}`,
			wantErr: "JSON inválido",
		},
		{
			name:    "JSON não objeto",
			body:    `[1,2]`,
			wantErr: "JSON inválido",
		},
		{
			name:    "JSON null",
			body:    `null`,
			wantErr: "version",
		},
		{
			name:    "database ausente",
			body:    bodyWith(t, map[string]any{"database": nil}),
			wantErr: "database",
		},
		{
			name:    "database não suportado",
			body:    bodyWith(t, map[string]any{"database": "mysql"}),
			wantErr: "database",
		},
		{
			name: "project_type monorepo (TD-51)",
			body: bodyWith(t, map[string]any{"project_type": "monorepo"}),
		},
		{
			name: "database document (TD-51)",
			body: bodyWith(t, map[string]any{"database": "document"}),
		},
		{
			name: "monorepo sem banco (TD-51)",
			body: bodyWith(t, map[string]any{"project_type": "monorepo", "database": "none"}),
		},
		{
			// Valor exato, como os demais: sem caixa alternativa.
			name:    "project_type com outra caixa",
			body:    bodyWith(t, map[string]any{"project_type": "Monorepo"}),
			wantErr: `use "api" ou "monorepo"`,
		},
		{
			name:    "database vazio não vale como none",
			body:    bodyWith(t, map[string]any{"project_type": "monorepo", "database": ""}),
			wantErr: "database é obrigatório",
		},
		{
			name: "git_provider gitlab",
			body: bodyWith(t, map[string]any{"git_provider": "gitlab"}),
		},
		{
			name:    "git_provider ausente",
			body:    bodyWith(t, map[string]any{"git_provider": nil}),
			wantErr: "git_provider",
		},
		{
			name:    "git_provider não suportado",
			body:    bodyWith(t, map[string]any{"git_provider": "bitbucket"}),
			wantErr: "git_provider",
		},
		{
			name:    "protected_paths ausente",
			body:    bodyWith(t, map[string]any{"protected_paths": nil}),
			wantErr: "protected_paths",
		},

		// base_ref vai como argumento do git; hífen inicial viraria opção.
		{
			name:    "base_ref começando com hífen",
			body:    bodyWith(t, map[string]any{"base_ref": "--output=/tmp/x"}),
			wantErr: "base_ref",
		},
		{
			name:    "base_ref com espaço",
			body:    bodyWith(t, map[string]any{"base_ref": "origin/main extra"}),
			wantErr: "base_ref",
		},

		// Caminhos.
		{
			name:    "caminho absoluto",
			body:    bodyWith(t, map[string]any{"protected_paths": []any{"/etc/"}}),
			wantErr: "protected_paths",
		},
		{
			name:    "caminho com unidade do Windows",
			body:    bodyWith(t, map[string]any{"protected_paths": []any{"C:/x/"}}),
			wantErr: "protected_paths",
		},
		{
			name:    "caminho com barra invertida",
			body:    bodyWith(t, map[string]any{"protected_paths": []any{`internal\auth\`}}),
			wantErr: "protected_paths",
		},
		{
			name:    "caminho com .. escapando da raiz",
			body:    bodyWith(t, map[string]any{"protected_paths": []any{"internal/../../x/"}}),
			wantErr: "protected_paths",
		},
		{
			name:    "caminho que é só ..",
			body:    bodyWith(t, map[string]any{"security_surface_paths": []any{".."}}),
			wantErr: "security_surface_paths",
		},
		{
			name:    "caminho vazio",
			body:    bodyWith(t, map[string]any{"protected_paths": []any{""}}),
			wantErr: "protected_paths",
		},
		{
			name:    "caminho que é a raiz",
			body:    bodyWith(t, map[string]any{"protected_paths": []any{"./"}}),
			wantErr: "protected_paths",
		},
		{
			name:    "caminho com espaço nas pontas",
			body:    bodyWith(t, map[string]any{"protected_paths": []any{" internal/"}}),
			wantErr: "protected_paths",
		},
		{
			name: "caminho com .. interno que fica na raiz",
			body: bodyWith(t, map[string]any{"protected_paths": []any{"internal/../cmd/"}}),
		},
		{
			name:    "deliveries_dir escapando",
			body:    bodyWith(t, map[string]any{"deliveries_dir": "../fora"}),
			wantErr: "deliveries_dir",
		},
		{
			name:    "index_file absoluto",
			body:    bodyWith(t, map[string]any{"index_file": "/INDEX.md"}),
			wantErr: "index_file",
		},
		{
			name:    "index_file terminado em barra",
			body:    bodyWith(t, map[string]any{"index_file": "docs-ai/"}),
			wantErr: "index_file",
		},
		{
			name:    "report_template escapando",
			body:    bodyWith(t, map[string]any{"report_template": "../tpl.md"}),
			wantErr: "report_template",
		},
		{
			name:    "invariants_files escapando",
			body:    bodyWith(t, map[string]any{"invariants_files": []any{"docs/INV.md", "../x.md"}}),
			wantErr: "invariants_files",
		},

		// no_agent_paths ⊆ protected_paths por casamento de padrão.
		{
			name: "no_agent_paths dentro de protected_paths",
			body: bodyWith(t, map[string]any{"no_agent_paths": []any{"docs-ai/restrito/", "internal/x.go"}}),
		},
		{
			name: "no_agent_paths igual a protected_paths",
			body: bodyWith(t, map[string]any{"no_agent_paths": []any{"docs-ai/"}}),
		},
		{
			name: "no_agent_paths com caixa diferente",
			body: bodyWith(t, map[string]any{"no_agent_paths": []any{"Docs-AI/Restrito/"}}),
		},
		{
			name:    "no_agent_paths fora de protected_paths",
			body:    bodyWith(t, map[string]any{"no_agent_paths": []any{"scripts/"}}),
			wantErr: "no_agent_paths",
		},
		{
			name:    "no_agent_paths com prefixo parcial",
			body:    bodyWith(t, map[string]any{"no_agent_paths": []any{"internals/"}}),
			wantErr: "no_agent_paths",
		},
		{
			name:    "no_agent_paths mais amplo que protected_paths",
			body:    bodyWith(t, map[string]any{"protected_paths": []any{"docs-ai/restrito/"}, "no_agent_paths": []any{"docs-ai/"}}),
			wantErr: "no_agent_paths",
		},

		// Nomes.
		{
			name:    "editor_agents com maiúscula",
			body:    bodyWith(t, map[string]any{"editor_agents": []any{"Dev-Implementation"}}),
			wantErr: "editor_agents",
		},
		{
			name:    "editor_agents vazio",
			body:    bodyWith(t, map[string]any{"editor_agents": []any{""}}),
			wantErr: "editor_agents",
		},
		{
			name:    "editor_agents começando com dígito",
			body:    bodyWith(t, map[string]any{"editor_agents": []any{"1dev"}}),
			wantErr: "editor_agents",
		},
		// report_writers (TD-35).
		{
			name: "report_writers válido",
			body: bodyWith(t, map[string]any{"protected_paths": []any{"internal/"}, "no_agent_paths": []any{},
				"report_writers": []any{"code-reviewer", "qa-validation"}}),
		},
		{
			name:    "report_writers com maiúscula",
			body:    bodyWith(t, map[string]any{"report_writers": []any{"Code-Reviewer"}}),
			wantErr: "report_writers",
		},
		{
			name:    "report_writers repetido",
			body:    bodyWith(t, map[string]any{"report_writers": []any{"code-reviewer", "code-reviewer"}}),
			wantErr: `report_writers[1] "code-reviewer" repetido`,
		},
		{
			name:    "report_writers também em editor_agents",
			body:    bodyWith(t, map[string]any{"editor_agents": []any{"dev-implementation"}, "report_writers": []any{"dev-implementation"}}),
			wantErr: `"dev-implementation" está em editor_agents`,
		},
		{
			name: "report_writers com deliveries_dir protegido",
			body: bodyWith(t, map[string]any{"protected_paths": []any{"internal/", "docs-ai/"},
				"report_writers": []any{"code-reviewer"}}),
			wantErr: "deliveries_dir",
		},
		{
			name: "deliveries_dir protegido sem report_writers continua válido",
			body: bodyWith(t, map[string]any{"protected_paths": []any{"internal/", "docs-ai/"}}),
		},
		{
			name: "tenant-isolation no catálogo",
			body: bodyWith(t, map[string]any{"enabled_modules": []any{"tenant-isolation"}}),
		},
		{
			// O original aceitava caixa diferente em enabled_modules.
			name:    "enabled_modules com maiúscula",
			body:    bodyWith(t, map[string]any{"enabled_modules": []any{"Data-Model"}}),
			wantErr: "enabled_modules",
		},

		// delivery_id_pattern.
		{
			name: "delivery_id_pattern ancorado",
			body: bodyWith(t, map[string]any{"delivery_id_pattern": `^(FEAT|FIX)-[0-9]{3}$`}),
		},
		{
			name:    "delivery_id_pattern sem âncora final",
			body:    bodyWith(t, map[string]any{"delivery_id_pattern": `^FEAT-[0-9]+`}),
			wantErr: "delivery_id_pattern",
		},
		{
			name:    "delivery_id_pattern sem âncora inicial",
			body:    bodyWith(t, map[string]any{"delivery_id_pattern": `FEAT-[0-9]+$`}),
			wantErr: "delivery_id_pattern",
		},
		{
			name:    "delivery_id_pattern com alternância desancorada",
			body:    bodyWith(t, map[string]any{"delivery_id_pattern": `^FEAT-1|FIX-2$`}),
			wantErr: "delivery_id_pattern",
		},
		{
			name:    "delivery_id_pattern multilinha",
			body:    bodyWith(t, map[string]any{"delivery_id_pattern": `(?m)^FEAT-[0-9]+$`}),
			wantErr: "delivery_id_pattern",
		},
		{
			name:    "delivery_id_pattern não compila",
			body:    bodyWith(t, map[string]any{"delivery_id_pattern": `^FEAT-[0-9+$`}),
			wantErr: "delivery_id_pattern",
		},
		{
			name:    "delivery_prefixes com item vazio",
			body:    bodyWith(t, map[string]any{"delivery_prefixes": []any{"FEAT", ""}}),
			wantErr: "delivery_prefixes",
		},

		// auto_flags.
		{
			name: "auto_flags válido",
			body: bodyWith(t, map[string]any{"auto_flags": map[string]any{"require_release_ops": []any{"migrations/"}}}),
		},
		{
			name:    "auto_flags com chave fora do padrão",
			body:    bodyWith(t, map[string]any{"auto_flags": map[string]any{"release_ops": []any{"migrations/"}}}),
			wantErr: "auto_flags",
		},
		{
			name:    "auto_flags com chave em maiúscula",
			body:    bodyWith(t, map[string]any{"auto_flags": map[string]any{"require_Security": []any{"x/"}}}),
			wantErr: "auto_flags",
		},
		{
			name:    "auto_flags sem padrões",
			body:    bodyWith(t, map[string]any{"auto_flags": map[string]any{"require_security": []any{}}}),
			wantErr: "auto_flags",
		},
		{
			name:    "auto_flags com caminho escapando",
			body:    bodyWith(t, map[string]any{"auto_flags": map[string]any{"require_security": []any{"../x/"}}}),
			wantErr: "auto_flags",
		},

		// hook_log (TD-45).
		{
			name: "hook_log relativo",
			body: bodyWith(t, map[string]any{"hook_log": ".pipeline-claude/hook-log.jsonl"}),
		},
		{
			name:    "hook_log absoluto",
			body:    bodyWith(t, map[string]any{"hook_log": "/var/log/hook.jsonl"}),
			wantErr: "hook_log",
		},
		{
			name:    "hook_log saindo da raiz",
			body:    bodyWith(t, map[string]any{"hook_log": "logs/../../hook.jsonl"}),
			wantErr: "hook_log",
		},
		{
			name:    "hook_log diretório",
			body:    bodyWith(t, map[string]any{"hook_log": ".pipeline-claude/"}),
			wantErr: "hook_log",
		},
		{
			name:    "hook_log na raiz inteira",
			body:    bodyWith(t, map[string]any{"hook_log": "."}),
			wantErr: "hook_log",
		},

		// security_surface_imports (TD-44).
		{
			name: "security_surface_imports válido",
			body: bodyWith(t, map[string]any{"security_surface_imports": []any{"database/sql", "github.com/jackc/pgx"}}),
		},
		{
			name:    "security_surface_imports vazio",
			body:    bodyWith(t, map[string]any{"security_surface_imports": []any{}}),
			wantErr: "security_surface_imports",
		},
		{
			name:    "security_surface_imports com item vazio",
			body:    bodyWith(t, map[string]any{"security_surface_imports": []any{"os/exec", " "}}),
			wantErr: "security_surface_imports[1]",
		},
		{
			name:    "security_surface_imports com barra no fim",
			body:    bodyWith(t, map[string]any{"security_surface_imports": []any{"github.com/lib/pq/"}}),
			wantErr: "security_surface_imports[0]",
		},
		{
			name:    "security_surface_imports com espaço",
			body:    bodyWith(t, map[string]any{"security_surface_imports": []any{"os/exec "}}),
			wantErr: "security_surface_imports[0]",
		},

		// sensors.
		{
			name: "sensors válidos",
			body: bodyWith(t, map[string]any{"sensors": []any{
				map[string]any{"name": "lint", "cmd": []any{"make", "lint"}},
				map[string]any{"name": "test_unit", "cmd": []any{"go", "test", "./..."}},
			}}),
		},
		{
			name: "sensors com nome repetido",
			body: bodyWith(t, map[string]any{"sensors": []any{
				map[string]any{"name": "lint", "cmd": []any{"make", "lint"}},
				map[string]any{"name": "lint", "cmd": []any{"golangci-lint", "run"}},
			}}),
			wantErr: "sensors",
		},
		{
			name: "sensors com nome inválido",
			body: bodyWith(t, map[string]any{"sensors": []any{
				map[string]any{"name": "lint-go", "cmd": []any{"make", "lint"}},
			}}),
			wantErr: "sensors",
		},
		{
			name: "sensors sem cmd",
			body: bodyWith(t, map[string]any{"sensors": []any{
				map[string]any{"name": "lint"},
			}}),
			wantErr: "sensors",
		},
		{
			name: "sensors com cmd vazio",
			body: bodyWith(t, map[string]any{"sensors": []any{
				map[string]any{"name": "lint", "cmd": []any{""}},
			}}),
			wantErr: "sensors",
		},
		{
			name: "sensors com campo desconhecido",
			body: bodyWith(t, map[string]any{"sensors": []any{
				map[string]any{"name": "lint", "cmd": []any{"make"}, "shell": true},
			}}),
			wantErr: "shell",
		},
		{
			name: "sensor com format go-test-json e skips",
			body: bodyWith(t, map[string]any{"sensors": []any{
				map[string]any{"name": "test", "cmd": []any{"go", "test", "-json", "./..."}, "format": "go-test-json"},
				map[string]any{"name": "test_db", "cmd": []any{"go", "test", "-json", "./..."}, "format": "go-test-json", "skips": "fail"},
				map[string]any{"name": "test_aviso", "cmd": []any{"go", "test", "-json", "./..."}, "format": "go-test-json", "skips": "warn"},
			}}),
		},
		{
			name: "sensor com format desconhecido",
			body: bodyWith(t, map[string]any{"sensors": []any{
				map[string]any{"name": "test", "cmd": []any{"go", "test", "./..."}, "format": "tap"},
			}}),
			wantErr: `format "tap"`,
		},
		{
			name: "sensor com skips desconhecido",
			body: bodyWith(t, map[string]any{"sensors": []any{
				map[string]any{"name": "test", "cmd": []any{"go", "test", "-json", "./..."}, "format": "go-test-json", "skips": "ignore"},
			}}),
			wantErr: `skips "ignore"`,
		},
		{
			name:    "handoff_contract true (TD-55)",
			body:    bodyWith(t, map[string]any{"handoff_contract": true}),
			wantErr: "",
		},
		{
			name:    "handoff_contract de tipo errado",
			body:    bodyWith(t, map[string]any{"handoff_contract": "sim"}),
			wantErr: "handoff_contract",
		},
		// agent_models (TD-59): subagente gerenciado → modelo.
		{
			name: "agent_models com apelido, inherit e ID completo",
			body: bodyWith(t, map[string]any{"agent_models": map[string]any{
				"git-delivery": "haiku", "code-reviewer": "opus", "dev-implementation": "inherit",
				"test-writer": "claude-sonnet-5-5", "docs-update": "fable", "pm-triage": "sonnet",
			}}),
		},
		{
			name: "agent_models com ID de provedor e janela de contexto",
			body: bodyWith(t, map[string]any{"agent_models": map[string]any{
				"security-review": "us.anthropic.claude-opus-5-5-v1:0", "qa-validation": "claude-opus-5-5[1m]",
			}}),
		},
		{
			name: "agent_models de módulo ligado",
			body: bodyWith(t, map[string]any{
				"enabled_modules": []any{"data-model"},
				"agent_models":    map[string]any{"data-model": "opus"},
			}),
		},
		{
			name:    "agent_models de módulo desligado",
			body:    bodyWith(t, map[string]any{"agent_models": map[string]any{"data-model": "opus"}}),
			wantErr: `agent_models: subagente "data-model" é do módulo que não está em enabled_modules`,
		},
		{
			name:    "agent_models de subagente desconhecido",
			body:    bodyWith(t, map[string]any{"agent_models": map[string]any{"revisor": "opus"}}),
			wantErr: `agent_models: subagente "revisor" não é gerenciado pelo toolkit`,
		},
		{
			name:    "agent_models com chave inválida",
			body:    bodyWith(t, map[string]any{"agent_models": map[string]any{"Code-Reviewer": "opus"}}),
			wantErr: `agent_models: subagente "Code-Reviewer" inválido`,
		},
		{
			name:    "agent_models com modelo vazio",
			body:    bodyWith(t, map[string]any{"agent_models": map[string]any{"code-reviewer": ""}}),
			wantErr: `agent_models["code-reviewer"]: modelo "" inválido`,
		},
		{
			name:    "agent_models com quebra de linha no modelo",
			body:    bodyWith(t, map[string]any{"agent_models": map[string]any{"code-reviewer": "opus\ntools: Bash"}}),
			wantErr: `agent_models["code-reviewer"]: modelo`,
		},
		{
			name:    "agent_models com espaço no modelo",
			body:    bodyWith(t, map[string]any{"agent_models": map[string]any{"code-reviewer": "opus # barato"}}),
			wantErr: `agent_models["code-reviewer"]: modelo`,
		},
		{
			name:    "agent_models com modelo terminado em dois-pontos",
			body:    bodyWith(t, map[string]any{"agent_models": map[string]any{"code-reviewer": "opus:"}}),
			wantErr: `agent_models["code-reviewer"]: modelo "opus:" inválido`,
		},
		{
			name: "agent_models com uma letra",
			body: bodyWith(t, map[string]any{"agent_models": map[string]any{"code-reviewer": "x"}}),
		},
		{
			name:    "agent_models com modelo em maiúscula",
			body:    bodyWith(t, map[string]any{"agent_models": map[string]any{"code-reviewer": "Opus"}}),
			wantErr: `agent_models["code-reviewer"]: modelo "Opus" inválido`,
		},
		{
			name:    "agent_models com modelo longo demais",
			body:    bodyWith(t, map[string]any{"agent_models": map[string]any{"code-reviewer": "claude-" + strings.Repeat("a", 200)}}),
			wantErr: `agent_models["code-reviewer"]: modelo`,
		},
		{
			name:    "agent_models de tipo errado",
			body:    bodyWith(t, map[string]any{"agent_models": []any{"opus"}}),
			wantErr: "agent_models",
		},
		{
			name: "sensor com skips sem format",
			body: bodyWith(t, map[string]any{"sensors": []any{
				map[string]any{"name": "test", "cmd": []any{"go", "test", "./..."}, "skips": "fail"},
			}}),
			wantErr: "skips só vale com format",
		},
		{
			name: "sensor com timeout e on_demand (TD-47)",
			body: bodyWith(t, map[string]any{"sensors": []any{
				map[string]any{"name": "lento", "cmd": []any{"make", "lento"}, "timeout": "40m", "on_demand": true},
				map[string]any{"name": "prazo", "cmd": []any{"make", "prazo"}, "timeout": "90s"},
				map[string]any{"name": "teto", "cmd": []any{"make", "teto"}, "timeout": "24h"},
				map[string]any{"name": "sob_pedido", "cmd": []any{"make", "x"}, "on_demand": true},
			}}),
		},
		{
			name: "sensor com timeout ilegível",
			body: bodyWith(t, map[string]any{"sensors": []any{
				map[string]any{"name": "lento", "cmd": []any{"make"}, "timeout": "40 minutos"},
			}}),
			wantErr: `timeout "40 minutos"`,
		},
		{
			name: "sensor com timeout sem unidade",
			body: bodyWith(t, map[string]any{"sensors": []any{
				map[string]any{"name": "lento", "cmd": []any{"make"}, "timeout": "2400"},
			}}),
			wantErr: `timeout "2400"`,
		},
		{
			name: "sensor com timeout zero",
			body: bodyWith(t, map[string]any{"sensors": []any{
				map[string]any{"name": "lento", "cmd": []any{"make"}, "timeout": "0s"},
			}}),
			wantErr: `timeout "0s"`,
		},
		{
			name: "sensor com timeout negativo",
			body: bodyWith(t, map[string]any{"sensors": []any{
				map[string]any{"name": "lento", "cmd": []any{"make"}, "timeout": "-5m"},
			}}),
			wantErr: `timeout "-5m"`,
		},
		{
			name: "sensor com timeout acima de 24h",
			body: bodyWith(t, map[string]any{"sensors": []any{
				map[string]any{"name": "lento", "cmd": []any{"make"}, "timeout": "24h1s"},
			}}),
			wantErr: `timeout "24h1s"`,
		},
		{
			name: "sensor com timeout de tipo errado",
			body: bodyWith(t, map[string]any{"sensors": []any{
				map[string]any{"name": "lento", "cmd": []any{"make"}, "timeout": 2400},
			}}),
			wantErr: "timeout",
		},
		{
			name: "sensor com on_demand de tipo errado",
			body: bodyWith(t, map[string]any{"sensors": []any{
				map[string]any{"name": "lento", "cmd": []any{"make"}, "on_demand": "sim"},
			}}),
			wantErr: "on_demand",
		},
		{
			name: "sensor com format de tipo errado",
			body: bodyWith(t, map[string]any{"sensors": []any{
				map[string]any{"name": "test", "cmd": []any{"go", "test", "./..."}, "format": true},
			}}),
			wantErr: "format",
		},

		// report_schema.
		{
			name:    "report_schema com section_level zero",
			body:    bodyWith(t, map[string]any{"report_schema": map[string]any{"section_level": 0}}),
			wantErr: "report_schema",
		},
		{
			name:    "report_schema com section_level 7",
			body:    bodyWith(t, map[string]any{"report_schema": map[string]any{"section_level": 7}}),
			wantErr: "report_schema",
		},
		{
			name: "report_schema com flag fora do padrão",
			body: bodyWith(t, map[string]any{"report_schema": map[string]any{
				"section_level": 2,
				"flag_sections": map[string]any{"security": map[string]any{"section": "Security"}},
			}}),
			wantErr: "report_schema",
		},
		{
			name: "report_schema com flag_front de chave inválida",
			body: bodyWith(t, map[string]any{"report_schema": map[string]any{
				"section_level": 2,
				"flag_front":    map[string]any{"Arquitetura Change": []any{"aprovacao"}},
			}}),
			wantErr: "flag_front",
		},
		{
			name: "report_schema com flag_front de campo inválido",
			body: bodyWith(t, map[string]any{"report_schema": map[string]any{
				"section_level": 2,
				"flag_front":    map[string]any{"arquitetura_change": []any{"Aprovação PM"}},
			}}),
			wantErr: "flag_front",
		},
		{
			name: "report_schema com flag_front sem campos",
			body: bodyWith(t, map[string]any{"report_schema": map[string]any{
				"section_level": 2,
				"flag_front":    map[string]any{"arquitetura_change": []any{}},
			}}),
			wantErr: "flag_front",
		},
		{
			name: "report_schema com flag sem seção",
			body: bodyWith(t, map[string]any{"report_schema": map[string]any{
				"section_level": 2,
				"flag_sections": map[string]any{"require_security": map[string]any{"fields": []any{"Resultado"}}},
			}}),
			wantErr: "report_schema",
		},

		// Mesmas regras que report.Check aplica ao esquema: uma config que o
		// Load aceita não pode falhar no Check. Nome "vazio" é o que fica vazio
		// depois de tirar espaços, ":" e "." (normalização de título do report).
		{
			name:    "report_schema com front_required em branco",
			body:    bodyWith(t, map[string]any{"report_schema": map[string]any{"section_level": 2, "front_required": []any{"delivery_id", "  "}}}),
			wantErr: "front_required[1]",
		},
		{
			name:    "report_schema com sections_required só pontuação",
			body:    bodyWith(t, map[string]any{"report_schema": map[string]any{"section_level": 2, "sections_required": []any{"Dev", " : "}}}),
			wantErr: "sections_required[1]",
		},
		{
			name: "report_schema com fields_required de seção vazia",
			body: bodyWith(t, map[string]any{"report_schema": map[string]any{"section_level": 2,
				"fields_required": map[string]any{".": []any{"Resultado"}}}}),
			wantErr: "fields_required",
		},
		{
			name: "report_schema com campo vazio em fields_required",
			body: bodyWith(t, map[string]any{"report_schema": map[string]any{"section_level": 2,
				"fields_required": map[string]any{"QA": []any{"Resultado", ""}}}}),
			wantErr: "fields_required",
		},
		{
			name: "report_schema com flag de seção só pontuação",
			body: bodyWith(t, map[string]any{"report_schema": map[string]any{"section_level": 2,
				"flag_sections": map[string]any{"require_security": map[string]any{"section": ":"}}}}),
			wantErr: "flag_sections",
		},
		{
			name: "report_schema com campo vazio em flag_sections",
			body: bodyWith(t, map[string]any{"report_schema": map[string]any{"section_level": 2,
				"flag_sections": map[string]any{"require_security": map[string]any{"section": "Security", "fields": []any{" "}}}}}),
			wantErr: "flag_sections",
		},
		{
			name:    "report_schema com checklist_section só pontuação",
			body:    bodyWith(t, map[string]any{"report_schema": map[string]any{"section_level": 2, "checklist_section": " .: "}}),
			wantErr: "checklist_section",
		},
		{
			name: "report_schema sem checklist_section desliga a checagem",
			body: bodyWith(t, map[string]any{"report_schema": map[string]any{"section_level": 2, "checklist_section": ""}}),
		},
		{
			name:    "report_schema com forbid_markers vazio",
			body:    bodyWith(t, map[string]any{"report_schema": map[string]any{"section_level": 2, "forbid_markers": []any{"TODO", ""}}}),
			wantErr: "forbid_markers[1]",
		},
		{
			name:    "report_schema com forbid_markers com espaço nas pontas",
			body:    bodyWith(t, map[string]any{"report_schema": map[string]any{"section_level": 2, "forbid_markers": []any{" TODO"}}}),
			wantErr: "forbid_markers[0]",
		},
		{
			name: "report_schema com nomes acentuados e pontuação interna",
			body: bodyWith(t, map[string]any{"report_schema": map[string]any{"section_level": 2,
				"sections_required": []any{"Revisão: Segurança."},
				"fields_required":   map[string]any{"Revisão: Segurança.": []any{"Evidências (código/teste)"}}}}),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			writeConfig(t, dir, tt.body)
			_, err := Load(dir)
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("erro inesperado: %v", err)
				}
				return
			}
			if err == nil {
				t.Fatalf("esperava erro contendo %q, obteve nil", tt.wantErr)
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("erro = %q, quer trecho %q", err, tt.wantErr)
			}
		})
	}
}

func TestDefaults(t *testing.T) {
	c := loadBody(t, validBody)
	if c.DeliveriesDir != "docs-ai/deliveries" {
		t.Errorf("DeliveriesDir = %q", c.DeliveriesDir)
	}
	if c.BaseRef != "origin/main" {
		t.Errorf("BaseRef = %q", c.BaseRef)
	}
	if c.IndexFile != "docs-ai/deliveries/INDEX.md" {
		t.Errorf("IndexFile = %q", c.IndexFile)
	}
	if c.ReportSchema == nil {
		t.Fatal("ReportSchema = nil, quer o esquema padrão")
	}
	if !reflect.DeepEqual(*c.ReportSchema, DefaultReportSchema()) {
		t.Errorf("ReportSchema = %+v, quer padrão %+v", *c.ReportSchema, DefaultReportSchema())
	}
}

// TestHookLogNormalizado: hook_log é guardado limpo; IsHookLog casa o próprio
// arquivo, sem diferenciar caixa, e nada mais.
func TestHookLogNormalizado(t *testing.T) {
	c := loadBody(t, bodyWith(t, map[string]any{"hook_log": "./.pipeline-claude/x/../hook-log.jsonl"}))
	if c.HookLog != ".pipeline-claude/hook-log.jsonl" {
		t.Errorf("HookLog = %q", c.HookLog)
	}
	for rel, want := range map[string]bool{
		".pipeline-claude/hook-log.jsonl":   true,
		".pipeline-claude/HOOK-LOG.jsonl":   true,
		".pipeline-claude/./hook-log.jsonl": true,
		".pipeline-claude/outro.jsonl":      false,
		".pipeline-claude":                  false,
		"hook-log.jsonl":                    false,
	} {
		if got := c.IsHookLog(rel); got != want {
			t.Errorf("IsHookLog(%q) = %v, quer %v", rel, got, want)
		}
	}
	if loadBody(t, validBody).IsHookLog(".pipeline-claude/hook-log.jsonl") {
		t.Error("sem hook_log, nada é o log")
	}
}

// TestSensitiveImports: sem security_surface_imports vale a lista padrão; com
// ele, a lista dele substitui a padrão (TD-44). O casamento é por prefixo de
// caminho de import.
func TestSensitiveImports(t *testing.T) {
	def := loadBody(t, validBody)
	want := []string{"database/sql", "os/exec", "github.com/jackc/pgx", "github.com/lib/pq"}
	if got := def.SensitiveImports(); !reflect.DeepEqual(got, want) {
		t.Errorf("padrão = %v, quer %v", got, want)
	}
	custom := loadBody(t, bodyWith(t, map[string]any{"security_surface_imports": []any{"net/http"}}))
	if got := custom.SensitiveImports(); !reflect.DeepEqual(got, []string{"net/http"}) {
		t.Errorf("configurado = %v", got)
	}

	cases := []struct {
		imp  string
		want string
	}{
		{"database/sql", "database/sql"},
		{"database/sql/driver", "database/sql"},
		{"github.com/jackc/pgx/v5", "github.com/jackc/pgx"},
		{"github.com/jackc/pgx/v5/pgxpool", "github.com/jackc/pgx"},
		{"github.com/lib/pq", "github.com/lib/pq"},
		{"github.com/lib/pqx", ""},
		{"github.com/jackc/pgxlisten", ""},
		{"os", ""},
		{"os/execabs", ""},
		{"golang.org/x/sys/execabs", ""},
	}
	for _, tc := range cases {
		if got := def.SensitiveImport(tc.imp); got != tc.want {
			t.Errorf("SensitiveImport(%q) = %q, quer %q", tc.imp, got, tc.want)
		}
	}
}

// TestDefaultsSensorSkips: com format, skips ausente vale warn (TD-43); sem
// format, os dois ficam vazios.
func TestDefaultsSensorSkips(t *testing.T) {
	c := loadBody(t, bodyWith(t, map[string]any{"sensors": []any{
		map[string]any{"name": "test", "cmd": []any{"go", "test", "-json", "./..."}, "format": "go-test-json"},
		map[string]any{"name": "vet", "cmd": []any{"go", "vet", "./..."}},
	}}))
	if got := c.Sensors[0]; got.Format != SensorFormatGoTestJSON || got.Skips != SkipsWarn {
		t.Errorf("test: format=%q skips=%q, quer %q e %q", got.Format, got.Skips, SensorFormatGoTestJSON, SkipsWarn)
	}
	if got := c.Sensors[1]; got.Format != "" || got.Skips != "" {
		t.Errorf("vet: format=%q skips=%q, quer vazios", got.Format, got.Skips)
	}
}

// TestSensorTimeoutDuration: timeout ausente vale 0 (o chamador decide o
// padrão); presente, a duração lida (TD-47). on_demand ausente é false.
func TestSensorTimeoutDuration(t *testing.T) {
	c := loadBody(t, bodyWith(t, map[string]any{"sensors": []any{
		map[string]any{"name": "lento", "cmd": []any{"make"}, "timeout": "40m", "on_demand": true},
		map[string]any{"name": "vet", "cmd": []any{"go", "vet", "./..."}},
	}}))
	if got := c.Sensors[0].TimeoutDuration(); got != 40*time.Minute {
		t.Errorf("lento: TimeoutDuration() = %s, quer 40m", got)
	}
	if !c.Sensors[0].OnDemand {
		t.Errorf("lento: OnDemand = false, quer true")
	}
	if got := c.Sensors[1].TimeoutDuration(); got != 0 {
		t.Errorf("vet: TimeoutDuration() = %s, quer 0", got)
	}
	if c.Sensors[1].OnDemand {
		t.Errorf("vet: OnDemand = true, quer false")
	}
}

func TestDefaultsIndexSegueDeliveriesDir(t *testing.T) {
	c := loadBody(t, bodyWith(t, map[string]any{"deliveries_dir": "entregas/"}))
	if c.DeliveriesDir != "entregas" {
		t.Errorf("DeliveriesDir = %q, quer %q", c.DeliveriesDir, "entregas")
	}
	if c.IndexFile != "entregas/INDEX.md" {
		t.Errorf("IndexFile = %q, quer %q", c.IndexFile, "entregas/INDEX.md")
	}
}

func TestDefaultsNaoSobrescrevem(t *testing.T) {
	c := loadBody(t, bodyWith(t, map[string]any{
		"base_ref":       "origin/develop",
		"deliveries_dir": "entregas",
		"index_file":     "docs/INDICE.md",
	}))
	if c.BaseRef != "origin/develop" || c.DeliveriesDir != "entregas" || c.IndexFile != "docs/INDICE.md" {
		t.Errorf("valores informados sobrescritos: base_ref=%q deliveries_dir=%q index_file=%q",
			c.BaseRef, c.DeliveriesDir, c.IndexFile)
	}
}

func TestDefaultReportSchema(t *testing.T) {
	s := DefaultReportSchema()
	if s.SectionLevel != 2 {
		t.Errorf("SectionLevel = %d, quer 2", s.SectionLevel)
	}
	wantSections := []string{"PM/Triage", "Architecture/Guardrails", "Dev", "QA", "Docs", "Final Checklist"}
	if !reflect.DeepEqual(s.SectionsRequired, wantSections) {
		t.Errorf("SectionsRequired = %v", s.SectionsRequired)
	}
	if !reflect.DeepEqual(s.FrontRequired, []string{"delivery_id", "status"}) {
		t.Errorf("FrontRequired = %v", s.FrontRequired)
	}
	if got := s.FieldsRequired["Dev"]; len(got) != 4 {
		t.Errorf("FieldsRequired[Dev] = %v", got)
	}
	if fs, ok := s.FlagSections["require_security"]; !ok || fs.Section != "Security" {
		t.Errorf("FlagSections[require_security] = %+v", fs)
	}
	if fs, ok := s.FlagSections["require_release_ops"]; !ok || fs.Section != "Release/Ops" {
		t.Errorf("FlagSections[require_release_ops] = %+v", fs)
	}
	if s.ChecklistSection != "Final Checklist" {
		t.Errorf("ChecklistSection = %q", s.ChecklistSection)
	}
	if len(s.PlaceholderValues) != 7 || s.PlaceholderValues[0] != "" {
		t.Errorf("PlaceholderValues = %q", s.PlaceholderValues)
	}
	if !reflect.DeepEqual(s.ForbidMarkers, []string{"TODO", "TBD", "FIXME", "XXX"}) {
		t.Errorf("ForbidMarkers = %v", s.ForbidMarkers)
	}

	// Cada chamada devolve cópia independente.
	s.SectionsRequired[0] = "alterado"
	s.FieldsRequired["Dev"][0] = "alterado"
	again := DefaultReportSchema()
	if again.SectionsRequired[0] != "PM/Triage" || again.FieldsRequired["Dev"][0] != "Arquivos alterados" {
		t.Error("DefaultReportSchema compartilha estado entre chamadas")
	}
}

func TestReportSchemaInformadoSubstituiPadrao(t *testing.T) {
	c := loadBody(t, bodyWith(t, map[string]any{"report_schema": map[string]any{
		"section_level":     3,
		"sections_required": []any{"Resumo"},
	}}))
	if c.ReportSchema.SectionLevel != 3 {
		t.Errorf("SectionLevel = %d", c.ReportSchema.SectionLevel)
	}
	if !reflect.DeepEqual(c.ReportSchema.SectionsRequired, []string{"Resumo"}) {
		t.Errorf("SectionsRequired = %v", c.ReportSchema.SectionsRequired)
	}
	if len(c.ReportSchema.FrontRequired) != 0 {
		t.Errorf("FrontRequired = %v, quer vazio (sem mistura com o padrão)", c.ReportSchema.FrontRequired)
	}
}

func TestReportSchemaFlagFront(t *testing.T) {
	// flag_front: flag do front matter que exige outros campos dele (TD-30).
	c := loadBody(t, bodyWith(t, map[string]any{"report_schema": map[string]any{
		"section_level": 2,
		"flag_front":    map[string]any{"arquitetura_change": []any{"aprovacao"}},
	}}))
	if got := c.ReportSchema.FlagFront; !reflect.DeepEqual(got, map[string][]string{"arquitetura_change": {"aprovacao"}}) {
		t.Errorf("FlagFront = %v", got)
	}
	if DefaultReportSchema().FlagFront != nil {
		t.Error("esquema padrão com flag_front")
	}
}

func TestCaminhosNormalizados(t *testing.T) {
	c := loadBody(t, bodyWith(t, map[string]any{
		"protected_paths":        []any{"./internal//", "internal/../cmd/"},
		"security_surface_paths": []any{"./go.mod"},
	}))
	if !reflect.DeepEqual(c.ProtectedPaths, []string{"internal/", "cmd/"}) {
		t.Errorf("ProtectedPaths = %q", c.ProtectedPaths)
	}
	if !reflect.DeepEqual(c.SecuritySurfacePaths, []string{"go.mod"}) {
		t.Errorf("SecuritySurfacePaths = %q", c.SecuritySurfacePaths)
	}
}

// Original recebia caminho absoluto e resolvia contra a raiz. A resolução
// (relativo à raiz, symlinks, fora da raiz) passou para o hook (TD-09); aqui o
// caminho já chega relativo à raiz, com "/" ou separador do sistema.
func TestIsProtected(t *testing.T) {
	c := loadBody(t, validBody)

	tests := []struct {
		name string
		path string
		want bool
	}{
		{"dentro de internal", "internal/auth/token.go", true},
		{"dentro de cmd", "cmd/app/main.go", true},
		{"dentro do frontend", "frontend/src/App.tsx", true},
		{"fora dos protegidos", "docs-ai/nota.md", false},
		{"raiz do projeto", "README.md", false},
		{"prefixo parcial não casa", "internals/x.go", false},
		{"fora da raiz", "../outro/internal/x.go", false},
		// Novos.
		{"o próprio diretório", "internal", true},
		{"caixa diferente", "Internal/Auth/Token.go", true}, // TD-09
		{"tudo em maiúscula", "CMD/APP/MAIN.GO", true},      // TD-09
		{"separador do sistema", filepath.Join("internal", "x.go"), true},
		{"com ./ inicial", "./internal/x.go", true},
		{"com .. interno", "docs/../internal/x.go", true},
		{"com .. saindo de dentro", "internal/../README.md", false},
		{"vazio", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := c.IsProtected(tt.path); got != tt.want {
				t.Errorf("IsProtected(%q) = %v, quer %v", tt.path, got, tt.want)
			}
		})
	}
}

func TestIsProtectedPadraoSemBarraFinal(t *testing.T) {
	c := loadBody(t, bodyWith(t, map[string]any{"protected_paths": []any{"go.mod", "migrations"}}))
	tests := []struct {
		path string
		want bool
	}{
		{"go.mod", true},
		{"GO.MOD", true},
		{"go.mod/x", true}, // casa também como diretório
		{"go.modx", false},
		{"migrations/001.sql", true},
		{"migrations", true},
		{"migrations_old/001.sql", false},
	}
	for _, tt := range tests {
		if got := c.IsProtected(tt.path); got != tt.want {
			t.Errorf("IsProtected(%q) = %v, quer %v", tt.path, got, tt.want)
		}
	}
}

func TestIsNoAgent(t *testing.T) {
	c := loadBody(t, bodyWith(t, map[string]any{"no_agent_paths": []any{"docs-ai/restrito/"}}))
	tests := []struct {
		path string
		want bool
	}{
		{"docs-ai/restrito/x.md", true},
		{"Docs-AI/Restrito/X.md", true}, // TD-09
		{"docs-ai/restrito", true},
		{"docs-ai/outro.md", false},
		{"docs-ai/restritos/x.md", false},
		{"internal/x.go", false},
	}
	for _, tt := range tests {
		if got := c.IsNoAgent(tt.path); got != tt.want {
			t.Errorf("IsNoAgent(%q) = %v, quer %v", tt.path, got, tt.want)
		}
	}
}

func TestIsNoAgentSemPadroes(t *testing.T) {
	c := loadBody(t, validBody)
	if c.IsNoAgent("internal/x.go") {
		t.Error("IsNoAgent = true sem no_agent_paths configurado")
	}
}

func TestIsEditorAgent(t *testing.T) {
	c := loadBody(t, validBody)

	tests := []struct {
		name  string
		agent string
		want  bool
	}{
		{"agent autorizado", "dev-implementation", true},
		{"outro autorizado", "test-writer", true},
		{"case-insensitive", "Dev-Implementation", true},
		{"com espaços", "  test-writer  ", true},
		{"agent não autorizado", "pm-triage", false},
		{"sessão principal", "", false},
		{"só espaços", "   ", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := c.IsEditorAgent(tt.agent); got != tt.want {
				t.Errorf("IsEditorAgent(%q) = %v, quer %v", tt.agent, got, tt.want)
			}
		})
	}
}

func TestIsSecuritySurface(t *testing.T) {
	c := loadBody(t, validBody)

	tests := []struct {
		name string
		path string
		want bool
	}{
		{"diretório de auth", "internal/auth/jwt.go", true},
		{"arquivo exato go.mod", "go.mod", true},
		{"fora da superfície", "internal/ui/render.go", false},
		{"go.sum não listado", "go.sum", false},
		{"caixa diferente", "Internal/AUTH/jwt.go", true}, // TD-09
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := c.IsSecuritySurface(tt.path); got != tt.want {
				t.Errorf("IsSecuritySurface(%q) = %v, quer %v", tt.path, got, tt.want)
			}
		})
	}
}

func TestFlagsTriggeredBy(t *testing.T) {
	c := loadBody(t, bodyWith(t, map[string]any{"auto_flags": map[string]any{
		"require_release_ops": []any{"migrations/", "deploy/"},
		"require_security":    []any{"internal/auth/", "migrations/"},
		"require_data_model":  []any{"internal/model/"},
	}}))

	tests := []struct {
		path string
		want []string
	}{
		{"migrations/001.sql", []string{"require_release_ops", "require_security"}},
		{"Migrations/001.SQL", []string{"require_release_ops", "require_security"}}, // TD-09
		{"internal/auth/x.go", []string{"require_security"}},
		{"internal/model/user.go", []string{"require_data_model"}},
		{"deploy", []string{"require_release_ops"}},
		{"README.md", nil},
	}
	for _, tt := range tests {
		got := c.FlagsTriggeredBy(tt.path)
		if !reflect.DeepEqual(got, tt.want) {
			t.Errorf("FlagsTriggeredBy(%q) = %v, quer %v", tt.path, got, tt.want)
		}
	}
}

func TestIsModuleEnabled(t *testing.T) {
	c := loadBody(t, bodyWith(t, map[string]any{
		"enabled_modules": []any{"data-model", "release-ops", "query-performance"},
	}))

	tests := []struct {
		name   string
		module string
		want   bool
	}{
		{"módulo ativo", "data-model", true},
		{"outro ativo", "release-ops", true},
		{"case-insensitive", "Query-Performance", true},
		{"com espaços", "  data-model  ", true},
		{"módulo válido mas não ativo", "migration-reviewer", false},
		{"módulo inexistente", "desconhecido", false},
		{"string vazia", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := c.IsModuleEnabled(tt.module); got != tt.want {
				t.Errorf("IsModuleEnabled(%q) = %v, quer %v", tt.module, got, tt.want)
			}
		})
	}
}

func TestIsModuleEnabledSemModulos(t *testing.T) {
	c := loadBody(t, validBody)
	if c.IsModuleEnabled("data-model") {
		t.Errorf("IsModuleEnabled devolveu true sem enabled_modules configurado")
	}
}

func TestErroCitaArquivo(t *testing.T) {
	dir := t.TempDir()
	path := writeConfig(t, dir, bodyWith(t, map[string]any{"database": "mysql"}))
	_, err := Load(dir)
	if err == nil || !strings.Contains(err.Error(), path) {
		t.Errorf("erro = %v, quer caminho %q na mensagem", err, path)
	}
}

func FuzzDecode(f *testing.F) {
	f.Add([]byte(validBody))
	f.Add([]byte(`{"version":1,"project_type":"api","database":"postgres","git_provider":"gitlab",` +
		`"protected_paths":["internal/","docs-ai/"],"no_agent_paths":["docs-ai/restrito/"],` +
		`"auto_flags":{"require_security":["internal/auth/"]},"delivery_id_pattern":"^F-[0-9]+$",` +
		`"sensors":[{"name":"lint","cmd":["make","lint"]}],"report_schema":{"section_level":2}}`))
	f.Add([]byte(`{"version":1,"project_type":"monorepo","database":"none","git_provider":"github","protected_paths":["api/"]}`))
	f.Add([]byte(`{"version":1,`))
	f.Add([]byte(`null`))
	f.Add([]byte(`{"protected_paths":["../x"]}`))
	f.Add([]byte(`{"delivery_id_pattern":"^a|b$"}`))
	f.Add([]byte(`{"version":1,"project_type":"api","database":"postgres","git_provider":"github",` +
		`"protected_paths":["internal/"],"agent_models":{"git-delivery":"haiku","code-reviewer":"claude-opus-5-5"}}`))

	f.Fuzz(func(t *testing.T, data []byte) {
		c1, err1 := decode(data)
		c2, err2 := decode(data)
		if (err1 == nil) != (err2 == nil) {
			t.Fatalf("decode não determinístico: %v × %v", err1, err2)
		}
		if err1 != nil {
			if err1.Error() != err2.Error() {
				t.Fatalf("mensagem não determinística: %q × %q", err1, err2)
			}
			return
		}
		if !reflect.DeepEqual(c1, c2) {
			t.Fatal("decode não determinístico")
		}
		if c1.Version != 1 || !slices.Contains([]string{"api", "monorepo"}, c1.ProjectType) ||
			!slices.Contains([]string{"postgres", "document", "none"}, c1.Database) {
			t.Fatalf("config aceita fora da v1: %+v", c1)
		}
		if len(c1.ProtectedPaths) == 0 || c1.ReportSchema == nil {
			t.Fatalf("config aceita sem protected_paths ou report_schema: %+v", c1)
		}
		for _, p := range c1.ProtectedPaths {
			if strings.HasPrefix(p, "/") || p == ".." || strings.HasPrefix(p, "../") || strings.Contains(p, `\`) {
				t.Fatalf("protected_paths aceitou %q", p)
			}
		}
		for _, n := range c1.NoAgentPaths {
			if !c1.IsProtected(strings.TrimSuffix(n, "/")) {
				t.Fatalf("no_agent_paths %q fora de protected_paths", n)
			}
		}
		// TD-59: o modelo vai para o frontmatter YAML do subagente; nada que
		// abra outra linha, comentário ou valor composto passa.
		for agent, model := range c1.AgentModels {
			if !slices.Contains(CoreAgents, agent) && !c1.IsModuleEnabled(agent) {
				t.Fatalf("agent_models aceitou subagente %q fora do projeto", agent)
			}
			if model == "" || strings.ContainsFunc(model, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsControl(r) }) ||
				strings.ContainsAny(model, "#'\"{},&*!|>%@`") || strings.HasSuffix(model, ":") {
				t.Fatalf("agent_models[%q] aceitou %q", agent, model)
			}
		}
	})
}

// TestParse confere que Parse aplica as mesmas regras de Load sem ler arquivo:
// o adopt valida a config renderizada antes de gravá-la.
func TestParse(t *testing.T) {
	cases := []struct {
		name    string
		body    string
		wantErr string
	}{
		{"válida", validBody, ""},
		{"JSON inválido", "{", "JSON inválido"},
		{"campo desconhecido", bodyWith(t, map[string]any{"extra": 1}), "unknown field"},
		{"módulo repetido", bodyWith(t, map[string]any{"enabled_modules": []any{"data-model", "data-model"}}), "repetido"},
		{"sem version", bodyWith(t, map[string]any{"version": nil}), "version"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c, err := Parse([]byte(tc.body))
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("Parse: erro %v, quer %q", err, tc.wantErr)
				}
				if _, lerr := Load(filepath.Dir(writeConfig(t, t.TempDir(), tc.body))); lerr == nil {
					t.Errorf("Load aceitou o que Parse reprovou")
				}
				return
			}
			if err != nil {
				t.Fatalf("Parse: %v", err)
			}
			want := loadBody(t, tc.body)
			if c.Root() != "" {
				t.Errorf("Root = %q, quer vazio", c.Root())
			}
			if !reflect.DeepEqual(c.ProtectedPaths, want.ProtectedPaths) || c.GitProvider != want.GitProvider ||
				!reflect.DeepEqual(c.EditorAgents, want.EditorAgents) {
				t.Errorf("Parse = %+v, Load = %+v", c, want)
			}
		})
	}
}

func TestReportWriters(t *testing.T) {
	c := loadBody(t, bodyWith(t, map[string]any{"protected_paths": []any{"internal/"}, "no_agent_paths": []any{},
		"report_writers": []any{"code-reviewer"}}))
	for agent, want := range map[string]bool{"code-reviewer": true, "Code-Reviewer": true, " code-reviewer ": true, "": false, "qa-validation": false} {
		if got := c.IsReportWriter(agent); got != want {
			t.Errorf("IsReportWriter(%q) = %v, quero %v", agent, got, want)
		}
	}
	for rel, want := range map[string]bool{
		"docs-ai/deliveries/FEAT-001/report.md": true,
		"docs-ai/deliveries/INDEX.md":           true,
		"Docs-AI/Deliveries/x.md":               true,
		"docs-ai/deliveries":                    false,
		"docs-ai/deliveries-extra/x.md":         false,
		"docs-ai/deliveries/../README.md":       false,
		"README.md":                             false,
		"":                                      false,
	} {
		if got := c.InDeliveries(rel); got != want {
			t.Errorf("InDeliveries(%q) = %v, quero %v", rel, got, want)
		}
	}
}
