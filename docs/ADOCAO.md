# Adoção de projeto existente

Guia para instalar a pipeline do `pipeline-claude` num projeto Go que já existe,
com ou sem camada de agentes própria. Decisões em `DECISOES.md` (TD-31 a TD-34).

O `adopt` **só cria**: nunca altera arquivo que já existe. O que precisa entrar em
arquivo existente sai como instrução, com o trecho exato, e o `doctor` confere
depois.

## 1. Antes de começar

- Projeto Go (`go.mod` na raiz), `api` + PostgreSQL (TD-07). Config existente
  com outro `project_type` ou `database` é recusada (TD-51).
  Monorepo com várias stacks não usa o `adopt`: siga a seção 9.
- Working tree limpo (`git status --porcelain` vazio): a adoção vira um commit
  revisável, separado de qualquer trabalho em andamento. Faça numa branch
  própria.
- Binário do toolkit numa versão publicada, por exemplo
  `GOBIN=$(pwd)/bin go install github.com/rodrigodosanjosoliveira/pipeline-ai-claude/cmd/pipeline-claude@v0.1.0`.
  Com binário de desenvolvimento, passe `--toolkit-version vX.Y.Z`.

## 2. Ver o plano

```sh
bin/pipeline-claude adopt --dry-run
```

Cada arquivo aparece com uma ação:

| Ação | O que significa |
|---|---|
| `criar` | não existe; o `adopt` cria a partir do template |
| `manter` | existe e fica como está (igual ao template, ou arquivo do projeto) |
| `do-projeto` | subagente, skill ou pre-push que existe diferente do template: fica do projeto (`released` no lock) e o `sync` nunca o toca |

Subagentes customizados ficam como estão: o conhecimento do projeto (regras de
domínio, build tags, aprovações) não é trocado pelo template genérico.

## 3. Aplicar

```sh
bin/pipeline-claude adopt
```

Cria o que falta, `.pipeline-claude.json` (se não existir) e
`.pipeline-claude.lock`. Depois aplique as instruções impressas:

- **`.claude/settings.json` existente:** acrescente o hook `pipeline-claude hook`
  (PreToolUse), o `fmt-hook` (PostToolUse) e as regras de `permissions.deny`.
  Se já houver outro hook de bloqueio, decida se ele continua: com o
  `pipeline-claude hook`, os subagentes de `editor_agents` editam os caminhos
  protegidos e a sessão principal continua bloqueada, o que costuma substituir
  fluxos de "agente gera patch, humano aplica". Mantenha o `|| exit 2` no
  comando do hook: sem ele, um clone ou worktree sem o binário libera a edição
  (TD-52).
- **`Makefile`:** `PIPELINE_CLAUDE_VERSION` e o alvo `tools`.
- **`CLAUDE.md`:** a seção da pipeline; o resto do arquivo continua do projeto.
- **`.gitignore`:** `bin/`.
- **`.worktreeinclude`** (o `adopt` não instrui): com a linha
  `/bin/pipeline-claude*`, as worktrees criadas pelo Claude Code recebem o
  binário. Sem ele, o hook bloqueia toda edição nelas até o `make tools`.
- **`git config core.hooksPath .githooks`:** para o pre-push gerenciado rodar. É
  config local: cada clone precisa do comando, e o `doctor` avisa se faltar.

## 4. Ajustar a configuração

A config criada pelo `adopt` sai com os valores do template. Revise antes do
commit:

- **`protected_paths`:** os caminhos que só os editores alteram. Inclua os que
  o projeto já protegia.
- **`editor_agents`:** os subagentes que editam caminho protegido.
- **`report_writers`:** revisores que escrevem a própria seção do report
  (TD-35). Com eles listados, o hook os limita a `deliveries_dir` e o `doctor`
  aceita o Edit/Write deles; Bash continua fora. Exige `deliveries_dir` fora de
  `protected_paths`.
- **`delivery_prefixes` e `delivery_id_pattern`:** os prefixos que o índice
  já usa (por exemplo `^(ACV|EMP)-[0-9]{3}$`). Índice com mais de uma tabela
  funciona: a linha nova vai para a primeira tabela com coluna de ID.
- **`report_schema`:** seções e campos do report do projeto. Regra própria do
  tipo "flag X exige campo Y no front matter" vai em `flag_front` (TD-30);
  desligue `forbid_markers` se reports antigos usam TODO como texto.
- **`hook_log`:** opcional. Com `".pipeline-claude/hook-log.jsonl"` e
  `/.pipeline-claude/` no `.gitignore`, o hook registra cada decisão (TD-45)
  e uma delivery pode mostrar que ele foi exercitado de verdade.
- **`handoff_contract`:** opcional. Com `true`, o `pipeline_handoff_put` recusa
  handoff fora do contrato de `docs-ai/agents/08-HANDOFF-CONTRACT.md` e diz o
  que corrigir (TD-55). Projeto com contrato de handoff próprio deixa desligado.
- **`agent_models`:** opcional. Mapa de subagente gerenciado para modelo, como
  `{"git-delivery": "haiku", "code-reviewer": "opus"}`; o `sync` grava o
  `model:` no front matter (TD-59). Não mexa no `model:` à mão: o arquivo vira
  editado e sai do `sync`. Subagente próprio do projeto não entra aqui.
- **`sensors`:** comandos sem shell. Projeto com build tags ou checagens
  próprias usa os alvos do `make` (`["make", "vet"]`, `["make", "test"]`,
  `["make", "vuln"]`) ou um script do projeto como sensor. Os subagentes
  revisores pedem `vuln` e `mod_verify` pelo nome; o `doctor` avisa se faltarem.
  Para os testes, `["go", "test", "-json", "./..."]` com
  `"format": "go-test-json"` mostra os testes pulados e o motivo; com
  `"skips": "fail"`, teste pulado reprova (TD-43). Sem nenhum teste executado,
  o sensor reprova (TD-54). Sensor lento ganha prazo
  próprio (`"timeout": "40m"`) e, se não deve rodar em toda validação,
  `"on_demand": true`: fica fora de `pipeline-claude sensors` sem nomes e roda
  só quando pedido pelo nome (TD-47).

## 5. Conferir

```sh
make tools
bin/pipeline-claude doctor
bin/pipeline-claude sync --dry-run   # nada a fazer logo depois da adoção
```

- `configuração`, `hook`, `fmt-hook` e `sync` precisam dar ok.
- `subagentes` avisa revisor do projeto com ferramenta de escrita ou Bash
  (TD-29). Ajuste o `tools` do subagente ou inclua-o em `editor_agents`.
- `sensores` avisa sensor pedido pelos subagentes e ausente na config.
- `imports` avisa pacote que importa `database/sql`, `os/exec`, `pgx` ou `pq`
  fora de `security_surface_paths` (TD-44). Projeto existente costuma ter
  migração e `cmd/` assim: acrescente o diretório na superfície, ou troque a
  lista com `security_surface_imports`.

## 6. Paridade do validador

Se o projeto já tinha um validador de report, compare os vereditos antes de
trocar: monte, **fora de qualquer repositório**, uma pasta com a
`.pipeline-claude.json`, os reports (`<deliveries_dir>/<ID>/report.md`) e um
`expected.json` (`{"<ID>": "ok"|"fail"}`) com o veredito do validador antigo, e
rode no clone do toolkit:

```sh
PIPELINE_CLAUDE_PARITY_CORPUS=/caminho/do/corpus go test -run TestParityCorpus ./internal/validate/
```

Zero divergências: o `pipeline-claude validate` pode substituir o validador
antigo.

## 7. CI

Depois da adoção, valide o report de cada MR/PR no CI: receitas para GitLab e
GitHub em [`CI.md`](CI.md).

## 8. Commit

Revise o diff (só arquivos novos, mais as instruções que você aplicou) e faça o
commit da adoção. Daqui em diante, `bin/pipeline-claude sync` atualiza os
arquivos gerenciados quando a versão do toolkit mudar.

## 9. Monorepo com config manual

Repositório com várias stacks, ou sem `go.mod` na raiz, não passa pelo `init`
nem pelo `adopt`: os templates deles são de API Go + PostgreSQL (TD-51). Hook,
`validate`, `sensors`, `delivery new` e `index sync` não dependem da stack e
funcionam com a config escrita à mão, a partir da `v1.4.0`. O Go só é preciso
para instalar o binário.

O exemplo usa um repositório fictício: `servico/` (Go), `web/` (Node) e
`docs-ai/`.

### 9.1 Binário

Na raiz, com `bin/` no `.gitignore`:

```sh
GOBIN=$(pwd)/bin go install github.com/rodrigodosanjosoliveira/pipeline-ai-claude/cmd/pipeline-claude@v1.5.0
```

Se houver `Makefile` na raiz, declare `PIPELINE_CLAUDE_VERSION := v1.5.0` e um
alvo `tools` com esse comando: o `doctor` confere o binário contra a versão, e o
CI instala a mesma.

### 9.2 `.pipeline-claude.json`

```json
{
  "version": 1,
  "project_type": "monorepo",
  "database": "none",
  "git_provider": "github",
  "base_ref": "origin/main",
  "deliveries_dir": "docs-ai/deliveries",
  "delivery_prefixes": ["DEL"],
  "delivery_id_pattern": "^DEL-[0-9]{3,}$",
  "protected_paths": [
    "servico/",
    "web/src/",
    ".claude/",
    ".mcp.json",
    ".pipeline-claude.json"
  ],
  "no_agent_paths": [".claude/", ".mcp.json", ".pipeline-claude.json"],
  "editor_agents": ["dev-servico", "dev-web"],
  "security_surface_paths": ["servico/internal/auth/", "web/src/login/"],
  "auto_flags": {
    "require_security": ["servico/go.mod", "web/package-lock.json"]
  },
  "sensors": [
    {"name": "servico_test", "cmd": ["go", "-C", "servico", "test", "-json", "./..."], "format": "go-test-json"},
    {"name": "web_test", "cmd": ["npm", "--prefix", "web", "test"]},
    {"name": "vuln", "cmd": ["go", "-C", "servico", "run", "golang.org/x/vuln/cmd/govulncheck@v1.8.0", "./..."]},
    {"name": "mod_verify", "cmd": ["go", "-C", "servico", "mod", "verify"]}
  ]
}
```

- **`project_type` e `database`:** informativos. `database` aceita `postgres`,
  `document` (banco de documentos) ou `none`.
- **Caminhos:** sempre relativos à raiz do repositório, inclusive os de
  `protected_paths`, `security_surface_paths` e `auto_flags`.
- **`editor_agents`:** subagentes do próprio projeto, em `.claude/agents/`. Sem
  nenhum, ninguém edita `protected_paths` dentro da sessão.
- **`sensors`:** rodam na raiz e sem shell, então `cd servico && …` não
  funciona. Use a opção de diretório da ferramenta (`go -C`, `npm --prefix`,
  `make -C`) ou um script do projeto.
- **`vuln` e `mod_verify`:** o `doctor` avisa quando faltam. Em repositório sem
  Go, declare com esses nomes o equivalente da stack ou ignore o aviso.

### 9.3 Índice

O `delivery new` exige o índice (`<deliveries_dir>/INDEX.md`) com uma tabela com
coluna de ID:

```markdown
# Índice de deliveries

| ID | Título | Status | Data |
|---|---|---|---|
```

Índice que já existe serve, com duas condições (TD-50): nenhuma linha em branco
no meio da tabela de registro, e toda linha com o mesmo número de células do
cabeçalho. `|` dentro de uma célula se escreve `\|`. Sem coluna Título, o título
vai para a coluna Descrição.

### 9.4 Hook e MCP

Em `.claude/settings.json`, acrescentando ao que já existir:

```json
{
  "hooks": {
    "PreToolUse": [
      {
        "matcher": "Edit|Write|MultiEdit|NotebookEdit",
        "hooks": [
          {"type": "command", "command": "\"${CLAUDE_PROJECT_DIR}\"/bin/pipeline-claude hook || exit 2"}
        ]
      }
    ],
    "PostToolUse": [
      {
        "matcher": "Edit|Write|MultiEdit",
        "hooks": [
          {"type": "command", "command": "\"${CLAUDE_PROJECT_DIR}\"/bin/pipeline-claude fmt-hook"}
        ]
      }
    ]
  }
}
```

O `fmt-hook` só formata `.go`. Para os subagentes usarem as ferramentas do
pipeline, em `.mcp.json`:

```json
{
  "mcpServers": {
    "pipeline-claude": {
      "type": "stdio",
      "command": "${CLAUDE_PROJECT_DIR:-.}/bin/pipeline-claude",
      "args": ["mcp"]
    }
  }
}
```

### 9.5 Conferir

```sh
bin/pipeline-claude doctor
bin/pipeline-claude sensors
bin/pipeline-claude delivery new --title "Primeira entrega"
```

`configuração`, `hook` e `fmt-hook` precisam dar ok. Estes avisos são esperados e
não reprovam:

- **`go`:** sem `go.mod` na raiz, a versão mínima não é verificada.
- **`sync`:** não há `.pipeline-claude.lock`, porque nenhum arquivo é
  gerenciado. Ignore a sugestão de rodar `adopt`, que recusa esta config. Para
  atualizar o toolkit, troque a versão do binário.
- **`subagentes`:** aparece enquanto os subagentes de `editor_agents` não
  existirem em `.claude/agents/`. Crie-os à mão; a sugestão de rodar `sync` não
  vale aqui.

Confirme o bloqueio numa sessão nova do Claude Code: peça à sessão principal uma
edição em `servico/`, que deve ser recusada.

### 9.6 CI

As receitas de [`CI.md`](CI.md) valem com um ajuste no GitHub Actions: sem
`go.mod` na raiz, troque `go-version-file: go.mod` por
`go-version-file: servico/go.mod`, ou por `go-version: stable` se não houver Go
no repositório.
