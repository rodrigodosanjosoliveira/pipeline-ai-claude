# Adoção de projeto existente

Guia para instalar a pipeline do `pipeline-claude` num projeto Go que já existe,
com ou sem camada de agentes própria. Decisões em `DECISOES.md` (TD-31 a TD-34).

O `adopt` **só cria**: nunca altera arquivo que já existe. O que precisa entrar em
arquivo existente sai como instrução, com o trecho exato, e o `doctor` confere
depois.

## 1. Antes de começar

- Projeto Go (`go.mod` na raiz), `api` + PostgreSQL (TD-07). Config existente
  com outro `project_type` ou `database` é recusada (TD-51).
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
  fluxos de "agente gera patch, humano aplica".
- **`Makefile`:** `PIPELINE_CLAUDE_VERSION` e o alvo `tools`.
- **`CLAUDE.md`:** a seção da pipeline; o resto do arquivo continua do projeto.
- **`.gitignore`:** `bin/`.
- **`git config core.hooksPath .githooks`:** para o pre-push gerenciado rodar.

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
- **`sensors`:** comandos sem shell. Projeto com build tags ou checagens
  próprias usa os alvos do `make` (`["make", "vet"]`, `["make", "test"]`,
  `["make", "vuln"]`) ou um script do projeto como sensor. Os subagentes
  revisores pedem `vuln` e `mod_verify` pelo nome; o `doctor` avisa se faltarem.
  Para os testes, `["go", "test", "-json", "./..."]` com
  `"format": "go-test-json"` mostra os testes pulados e o motivo; com
  `"skips": "fail"`, teste pulado reprova (TD-43). Sensor lento ganha prazo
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
