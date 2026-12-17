package doctor

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// gitEnv é o healthyEnv com o git de verdade, sem a config do usuário.
func gitEnv(t *testing.T) env {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git ausente")
	}
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	e := healthyEnv().env()
	fake := e.output
	e.output = func(ctx context.Context, name string, args ...string) ([]byte, error) {
		if name == "git" {
			return defaultEnv().output(ctx, name, args...)
		}
		return fake(ctx, name, args...)
	}
	return e
}

func git(t *testing.T, dir string, args ...string) {
	t.Helper()
	if out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func TestCheckPrePush(t *testing.T) {
	const hook = ".githooks/pre-push"
	tests := []struct {
		name    string
		setup   func(t *testing.T, root string)
		status  Status
		mention string
	}{
		{"ativo", func(t *testing.T, root string) {
			git(t, root, "init", "-q")
			git(t, root, "config", "core.hooksPath", ".githooks")
		}, StatusOK, ".githooks"},
		{"ativo com barra e ponto", func(t *testing.T, root string) {
			git(t, root, "init", "-q")
			git(t, root, "config", "core.hooksPath", "./.githooks/")
		}, StatusOK, ""},
		{"ativo por caminho absoluto", func(t *testing.T, root string) {
			git(t, root, "init", "-q")
			git(t, root, "config", "core.hooksPath", filepath.ToSlash(filepath.Join(root, ".githooks")))
		}, StatusOK, ""},
		{"hooksPath ausente", func(t *testing.T, root string) {
			git(t, root, "init", "-q")
		}, StatusWarn, "git config core.hooksPath .githooks"},
		{"hooksPath de outra ferramenta", func(t *testing.T, root string) {
			git(t, root, "init", "-q")
			git(t, root, "config", "core.hooksPath", ".husky")
		}, StatusWarn, ".husky"},
		{"pre-push em .git/hooks não conta", func(t *testing.T, root string) {
			git(t, root, "init", "-q")
			p := filepath.Join(root, ".git", "hooks")
			if err := os.MkdirAll(p, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(p, "pre-push"), []byte("#!/bin/sh\n"), 0o755); err != nil {
				t.Fatal(err)
			}
		}, StatusWarn, "core.hooksPath"},
		{"fora de repositório git", func(t *testing.T, root string) {}, StatusWarn, "não verificado"},
		{"projeto sem o pre-push", func(t *testing.T, root string) {
			git(t, root, "init", "-q")
			if err := os.RemoveAll(filepath.Join(root, ".githooks")); err != nil {
				t.Fatal(err)
			}
		}, StatusOK, "sem " + hook},
		{"pre-push é diretório", func(t *testing.T, root string) {
			git(t, root, "init", "-q")
			git(t, root, "config", "core.hooksPath", ".githooks")
			p := filepath.Join(root, ".githooks", "pre-push")
			if err := os.Remove(p); err != nil {
				t.Fatal(err)
			}
			if err := os.Mkdir(p, 0o755); err != nil {
				t.Fatal(err)
			}
		}, StatusWarn, "não é arquivo regular"},
		{"pre-push sem permissão de execução", func(t *testing.T, root string) {
			if runtime.GOOS == "windows" {
				t.Skip("sem permissão de execução Unix no Windows (TD-39)")
			}
			git(t, root, "init", "-q")
			git(t, root, "config", "core.hooksPath", ".githooks")
			if err := os.Chmod(filepath.Join(root, ".githooks", "pre-push"), 0o644); err != nil {
				t.Fatal(err)
			}
		}, StatusWarn, "chmod +x"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := gitEnv(t)
			root := project(t, map[string]string{hook: "#!/bin/sh\n"})
			tt.setup(t, root)
			c := find(t, collect(root, e), checkPrePush)
			if c.Status != tt.status {
				t.Errorf("status = %s, quer %s (%s)", c.Status, tt.status, c.Message)
			}
			if !strings.Contains(c.Message+" "+c.Action, tt.mention) {
				t.Errorf("check não menciona %q: %+v", tt.mention, c)
			}
			if c.Status != StatusOK && c.Action == "" {
				t.Error("check sem ação corretiva")
			}
		})
	}
}

// O git resolve core.hooksPath relativo à raiz do repositório, não à do
// projeto: num monorepo, ".githooks" é o da raiz.
func TestCheckPrePushSubdiretorio(t *testing.T) {
	e := gitEnv(t)
	root := project(t, map[string]string{"servico/.githooks/pre-push": "#!/bin/sh\n", "servico/" + "go.mod": "module x\n\ngo 1.24\n"})
	sub := filepath.Join(root, "servico")
	if err := os.Rename(filepath.Join(root, ".pipeline-claude.json"), filepath.Join(sub, ".pipeline-claude.json")); err != nil {
		t.Fatal(err)
	}
	git(t, root, "init", "-q")
	git(t, root, "config", "core.hooksPath", ".githooks")
	c := find(t, collect(sub, e), checkPrePush)
	if c.Status != StatusWarn || !strings.Contains(c.Action, "git config core.hooksPath servico/.githooks") {
		t.Errorf("hooksPath da raiz do repositório: %+v", c)
	}
	git(t, root, "config", "core.hooksPath", "servico/.githooks")
	if c := find(t, collect(sub, e), checkPrePush); c.Status != StatusOK {
		t.Errorf("hooksPath do projeto: %+v", c)
	}
}

// O claude --worktree grava core.hooksPath com o caminho absoluto do
// repositório principal: na worktree roda o pre-push de lá. Se o conteúdo é o
// mesmo, está ativo; se difere, o do projeto não é o que roda.
func TestCheckPrePushWorktree(t *testing.T) {
	e := gitEnv(t)
	root := project(t, map[string]string{".githooks/pre-push": "#!/bin/sh\nexit 1\n"})
	git(t, root, "init", "-q")
	git(t, root, "add", "-A")
	git(t, root, "-c", "user.name=t", "-c", "user.email=t@example.com", "commit", "-qm", "inicial")
	git(t, root, "config", "core.hooksPath", filepath.ToSlash(filepath.Join(root, ".githooks")))
	wt := filepath.Join(t.TempDir(), "wt")
	git(t, root, "worktree", "add", "-q", wt)
	if c := find(t, collect(wt, e), checkPrePush); c.Status != StatusOK {
		t.Errorf("mesmo pre-push no repositório principal: %+v", c)
	}
	if err := os.WriteFile(filepath.Join(wt, ".githooks", "pre-push"), []byte("#!/bin/sh\nexit 2\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if c := find(t, collect(wt, e), checkPrePush); c.Status != StatusWarn {
		t.Errorf("pre-push diferente no repositório principal: %+v", c)
	}
}

// Falha do git que não seja "chave ausente" não vira "não configurado".
func TestCheckPrePushErroDoGit(t *testing.T) {
	e := gitEnv(t)
	root := project(t, map[string]string{".githooks/pre-push": "#!/bin/sh\n"})
	git(t, root, "init", "-q")
	real := e.output
	e.output = func(ctx context.Context, name string, args ...string) ([]byte, error) {
		if name == "git" && strings.Contains(strings.Join(args, " "), "core.hooksPath") {
			return nil, exec.ErrNotFound
		}
		return real(ctx, name, args...)
	}
	if c := find(t, collect(root, e), checkPrePush); c.Status != StatusWarn || !strings.Contains(c.Message, "não verificado") {
		t.Errorf("erro do git: %+v", c)
	}
}
