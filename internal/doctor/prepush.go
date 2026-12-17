package doctor

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// prePushFile é o pre-push gerenciado (TD-26).
const prePushFile = ".githooks/pre-push"

// prePushCheck confere se o git roda o .githooks/pre-push do projeto (TD-53):
// core.hooksPath não vai no clone, e sem ele o push direto na main passa em
// silêncio. É aviso: o servidor continua protegendo a branch.
func prePushCheck(root string, e env) Check {
	const doubt = "não verificado: "
	file := filepath.Join(root, filepath.FromSlash(prePushFile))
	info, err := os.Stat(file)
	if errors.Is(err, fs.ErrNotExist) {
		return ok(checkPrePush, "projeto sem "+prePushFile+"; nada a ativar")
	}
	if err != nil {
		return bad(checkPrePush, StatusWarn, fmt.Sprintf("%s%v", doubt, err), "confira as permissões de "+prePushFile)
	}
	if !info.Mode().IsRegular() {
		return bad(checkPrePush, StatusWarn, prePushFile+" não é arquivo regular; o git não o roda", "remova-o e rode `pipeline-claude sync`")
	}

	ctx, cancel := context.WithTimeout(context.Background(), cmdTimeout)
	defer cancel()
	out, err := e.output(ctx, "git", "-C", root, "rev-parse", "--show-toplevel")
	if err != nil {
		return bad(checkPrePush, StatusWarn, doubt+"a raiz do projeto não está num repositório git acessível", "rode `git init -b main` e `git config core.hooksPath .githooks`")
	}
	top := filepath.FromSlash(strings.TrimRight(string(out), "\r\n"))

	action := "rode `git config core.hooksPath " + hooksPathFor(top, root) + "`"
	out, err = e.output(ctx, "git", "-C", root, "config", "--type=path", "--get", "core.hooksPath")
	var exit *exec.ExitError
	switch {
	case errors.As(err, &exit) && exit.ExitCode() == 1:
		return bad(checkPrePush, StatusWarn, "core.hooksPath não configurado; "+prePushFile+" não roda", action)
	case err != nil:
		return bad(checkPrePush, StatusWarn, fmt.Sprintf("%sgit config core.hooksPath falhou: %v", doubt, err), "confira a configuração do git")
	}
	value := strings.TrimRight(string(out), "\r\n")
	// O git resolve o caminho relativo a partir da raiz do repositório.
	current := filepath.FromSlash(value)
	if !filepath.IsAbs(current) {
		current = filepath.Join(top, current)
	}
	// O que roda é o pre-push de current. Pode ser o de outra worktree (o
	// claude --worktree grava o caminho absoluto do repositório principal).
	active := filepath.Join(current, "pre-push")
	activeInfo, err := os.Stat(active)
	if err != nil || !sameFile(file, active) {
		return bad(checkPrePush, StatusWarn, fmt.Sprintf("core.hooksPath é %q; %s não roda", value, prePushFile), action)
	}
	if runtime.GOOS != "windows" && activeInfo.Mode().Perm()&0o111 == 0 {
		return bad(checkPrePush, StatusWarn, prePushFile+" sem permissão de execução; o git o ignora", "rode `chmod +x "+prePushFile+"`")
	}
	return ok(checkPrePush, "ativo por core.hooksPath ("+value+")")
}

// hooksPathFor devolve o valor de core.hooksPath para o .githooks de root,
// relativo à raiz do repositório top.
func hooksPathFor(top, root string) string {
	realRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		realRoot = root
	}
	realTop, err := filepath.EvalSymlinks(top)
	if err != nil {
		realTop = top
	}
	rel, err := filepath.Rel(realTop, filepath.Join(realRoot, ".githooks"))
	if err != nil || !filepath.IsLocal(rel) {
		return ".githooks"
	}
	return filepath.ToSlash(rel)
}

// sameFile diz se a e b são o mesmo arquivo ou têm o mesmo conteúdo, sem contar
// CRLF (checkout no Windows, TD-39).
func sameFile(a, b string) bool {
	da, errA := os.ReadFile(a)
	db, errB := os.ReadFile(b)
	lf := func(d []byte) []byte { return bytes.ReplaceAll(d, []byte("\r\n"), []byte("\n")) }
	return errA == nil && errB == nil && bytes.Equal(lf(da), lf(db))
}
