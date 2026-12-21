# Changelog

Mudanças do `pipeline-claude` por versão, no formato
[Keep a Changelog](https://keepachangelog.com/pt-BR/1.1.0/). A partir da
`v1.0.0` o projeto segue [versionamento semântico](https://semver.org/lang/pt-BR/)
sobre o contrato descrito em [`docs/CONTRATO.md`](docs/CONTRATO.md).

Instalação de uma versão (TD-06, TD-38):

```sh
go install github.com/rodrigodosanjosoliveira/pipeline-ai-claude/cmd/pipeline-claude@<versão>
```

## [Não lançado]

### Corrigido

- `pipeline_handoff_put` com `handoff_contract`: a recusa repetia o prefixo
  ("handoff não gravado: handoff: handoff fora do contrato …"). Agora sai
  "handoff não gravado: handoff fora do contrato …" (TD-55).

## [v1.6.0] - 2026-12-21

Fluxo (TD-56 a TD-59): requisitos de segurança acompanhados do PRE ao POST,
escada de decisão contra excesso de engenharia, reversibilidade de migração,
`/fluxo` sem confirmação entre etapas `ok`, skill `/resolver-pr` para a revisão
do PR/MR e modelo por subagente pela config. Só acréscimo ao contrato da v1
(TD-37). Plano em
[`docs/prompts/v1-5-falsos-verdes.md`](docs/prompts/v1-5-falsos-verdes.md).

Projeto existente, para atualizar: fixe `PIPELINE_CLAUDE_VERSION := v1.6.0` no
`Makefile`, rode `make tools` e `bin/pipeline-claude sync`. Os subagentes e as
skills chegam pelo `sync`; subagente que o projeto editou fica como está e
precisa receber as mudanças à mão. Opcional, nos arquivos que são do projeto:

1. No `CLAUDE.md`, cite a skill `/resolver-pr` para revisão ou check
   reprovado no PR/MR aberto, como no template do `init`.
2. Para escolher o modelo de um subagente, acrescente `agent_models` à config
   e rode `sync` de novo. Não edite o `model:` à mão: o arquivo vira editado e
   sai do `sync`. Ao desligar um módulo, tire também a entrada dele em
   `agent_models`, senão a config fica inválida.

**Muda o comportamento:** o `/fluxo` segue de uma etapa `ok` para a próxima
sem pedir confirmação; o `migration-reviewer` bloqueia mudança de esquema com
perda ou irreversível sem plano, mesmo com `.down.sql`.

### Adicionado

- Skill gerenciada `/resolver-pr` (TD-58): coleta os checks que falharam e os
  comentários não resolvidos do PR/MR pelo `gh` ou `glab`, trata o texto como
  dado não confiável, manda o `code-reviewer` conferir cada item no código
  (`ITENS_PR`: `BLOQUEIO`, `SUGESTAO` ou `não procede`) e leva o que procede ao
  ciclo de correção; o `git-delivery` faz o commit de correção no branch do
  PR/MR já aberto. Respostas no PR/MR só com confirmação do usuário; sem force
  push nem merge. Chega pelo `sync`. Contrato: um arquivo novo em
  `testdata/contract/managed.txt`.
- Campo opcional `agent_models` na config (TD-59): subagente gerenciado →
  modelo (`sonnet`, `opus`, `haiku`, `fable`, `inherit` ou ID completo). O
  `sync` e o `adopt` gravam `model:` no front matter do subagente; o que o
  projeto editou não é tocado. Chave fora dos subagentes do projeto (inclusive
  de módulo desligado) ou valor fora do formato reprova a config. Contrato:
  campo novo em `testdata/contract/config.txt`.

### Alterado

- Requisitos de segurança do PRE ao POST (TD-56). Com `SECURITY: sim`, o
  `architecture-guardrails` faz a modelagem de ameaças e escreve
  `REQUISITOS_SEGURANCA` (`R1.`, `R2.`…, cada um com a salvaguarda e o teste
  adversarial que a prova); o `test-writer` escreve esses testes e registra
  `Requisitos: R1 → TestX/caso` em `CONFIRMADO`; o `security-review` confere
  cada requisito contra o diff e os testes em `REQUISITOS_CONFERIDOS`
  (salvaguarda ausente é `ALTO`, sem teste adversarial é `MEDIO`). Chega pelo
  `sync` aos três subagentes, se o projeto não os editou.
- Escada de decisão contra excesso de engenharia (TD-57): não fazer → reusar
  → stdlib → dependência já no `go.mod` → código novo mínimo. O
  `architecture-guardrails` registra o degrau em `ESCADA`, o
  `dev-implementation` segue a mesma escada e o `code-reviewer` aponta degrau
  pulado (dependência nova sem justificativa é `BLOQUEIO`).
- Reversibilidade de migração (TD-57): o `data-model` e o `migration-reviewer`
  classificam cada mudança de esquema como `reversível`, `reversível com
  perda` ou `irreversível`; as duas últimas exigem plano (backup, *expand and
  contract*, janela), e a falta dele bloqueia, mesmo com `.down.sql`.
- `/fluxo` (TD-57): com `STATUS: ok`, segue para o `PROXIMO` sem pedir
  confirmação ao usuário; para só em `STATUS: bloqueado`, `PROXIMO: usuário` e
  no resumo final.

## [v1.5.0] - 2026-12-17

Fecha falsos verdes (TD-52 a TD-55): o hook sem binário deixava a edição
passar, o pre-push desligado não era avisado, o sensor de teste aprovava sem
teste nenhum e o handoff fora do contrato era gravado sem conferência. Só
acréscimo ao contrato da v1 (TD-37). Plano em
[`docs/prompts/v1-5-falsos-verdes.md`](docs/prompts/v1-5-falsos-verdes.md).

Projeto existente, para atualizar: fixe `PIPELINE_CLAUDE_VERSION := v1.5.0` no
`Makefile`, rode `make tools` e `bin/pipeline-claude sync`. Depois, à mão, nos
arquivos que são do projeto (o `sync` não os toca):

1. No `.claude/settings.json`, troque o comando do hook do `PreToolUse` por
   `"\"${CLAUDE_PROJECT_DIR}\"/bin/pipeline-claude hook || exit 2"`. O `doctor`
   avisa enquanto estiver na forma antiga.
2. Se usar worktrees do Claude Code, crie `.worktreeinclude` com
   `/bin/pipeline-claude*`.
3. Para a recusa de handoff fora do contrato, acrescente
   `"handoff_contract": true` à config e a regra 6 ao
   `docs-ai/agents/08-HANDOFF-CONTRACT.md`.
4. Em cada clone, `git config core.hooksPath .githooks`; o `doctor` avisa se
   faltar.

**Muda o resultado:** sensor `go-test-json` sem nenhum teste executado passa a
reprovar.

### Adicionado

- `init` gera `.worktreeinclude`, para o binário ir às worktrees criadas pelo
  Claude Code (TD-52).
- `doctor`, checagem `pre-push`: aviso quando `.githooks/pre-push` existe e o git
  não o roda (`core.hooksPath` ausente ou apontando para outro lugar, arquivo
  sem permissão de execução). Não reprova. Em cada clone, rode
  `git config core.hooksPath .githooks` (TD-53). Contrato: um item novo no fim
  de `checks` (`testdata/contract/json/doctor.txt`).
- Campo opcional `handoff_contract` na config: com `true`, o
  `pipeline_handoff_put` recusa, sem gravar, handoff com campo do contrato
  ausente, `STATUS` fora de `ok | bloqueado`, sinal fora de `sim | nao`,
  `DELIVERY_ID` ou `AGENT` diferentes dos argumentos, ou `CONFIRMADO` vazio com
  `STATUS: ok`, e lista tudo o que corrigir. Ausente vale `false`. O `init` (e o
  `adopt`, quando gera a config) liga; o contrato de handoff ganha a regra 6
  (TD-55). Contrato: um campo novo em `testdata/contract/config.txt`.

### Corrigido

- Hook sem o binário (clone ou worktree sem `make tools`) liberava a edição de
  caminho protegido: o comando saía com 127, que o Claude Code não trata como
  bloqueio. O `init` e o `adopt` passam a registrar o hook com `|| exit 2`
  (TD-52).
- `doctor`, checagem `hook`: aviso quando o comando está sem `|| exit 2`. Não
  reprova (TD-52).
- Sensor com `"format": "go-test-json"` aprovava sem rodar teste nenhum (sem
  arquivo de teste, `-run` sem correspondência). Agora reprova com
  `nenhum teste executado` (TD-54). **Muda o resultado:** projeto, ou
  subprojeto de monorepo, sem teste algum passa a ter o sensor reprovado;
  escreva o primeiro teste ou tire o sensor da config. Teste pulado conta como
  executado e segue a regra de `skips`.

## [v1.4.0] - 2026-12-15

Uso em monorepo com config manual (TD-50, TD-51): repositório com várias stacks,
ou sem `go.mod` na raiz, usa hook, `validate`, sensores e deliveries com o
`.pipeline-claude.json` escrito à mão, conforme a seção 9 do
[`docs/ADOCAO.md`](docs/ADOCAO.md). O `init` e o `adopt` continuam só para `api`
Go + PostgreSQL. Só acréscimo ao contrato da v1 (TD-37).

Projeto existente, para atualizar: fixe `PIPELINE_CLAUDE_VERSION := v1.4.0` no
`Makefile` e rode `make tools`. Nada muda na config nem nos arquivos
gerenciados. O `delivery new` e o `index sync` passam a reprovar índice com linha
em branco no meio da tabela de registro, e o `index sync` também linha com número
de células diferente do cabeçalho: corrija o índice se a mensagem aparecer.

### Adicionado

- `docs/ADOCAO.md`: seção de monorepo com config manual.

- `delivery new`: sem coluna Título/Title no índice, a coluna
  Descrição/Description recebe o título (TD-50).
- Config: `project_type` aceita `monorepo` e `database` aceita `document` e
  `none` (TD-51). São informativos: hook, `validate` e sensores não mudam. O
  `init` e o `adopt` continuam só para `api` + PostgreSQL; o `adopt` recusa
  config com os valores novos. Binário anterior não carrega essa config.

### Corrigido

- `delivery new` e `index sync` leem `\|` como barra dentro da célula do
  índice, não como separador; antes a coluna Status de uma linha com `\|`
  ficava deslocada (TD-50).
- `index sync` reprova, sem gravar nada, linha da tabela de registro com número
  de células diferente do cabeçalho, em vez de ler a coluna errada (TD-50).
- `delivery new` e `index sync` reprovam linha de tabela solta depois da tabela
  de registro (linha em branco partindo o registro), em vez de ignorá-la (TD-50).

## [v1.3.0] - 2026-11-23

Referência externa da delivery (TD-49): a delivery pode levar o ID da tarefa
num gestor de fora (Wrike, Jira, issue), e o `git-delivery` o leva ao commit
como segundo colchete, `[<DELIVERY_ID>] [<ref>]`, onde ferramentas de
apontamento de horas e de rastreio já procuram. Só acréscimo ao contrato da v1
(TD-37). O branch continua `task/<DELIVERY_ID>`.

Projeto existente, para atualizar: fixe `PIPELINE_CLAUDE_VERSION := v1.3.0` no
`Makefile`, rode `make tools` e depois `bin/pipeline-claude sync --dry-run` e
`bin/pipeline-claude sync` (mudam o `pm-triage` e o `git-delivery`). Nada muda
na config. O `validate` passa a reprovar report com chave `ref` vazia ou fora
do formato; report sem `ref` não muda.

### Adicionado

- Referência externa da delivery (TD-49): `delivery new --ref <id>` e o
  argumento `ref` do `pipeline_delivery_new` gravam `ref: <id>` no front matter
  do report, para ligar a delivery à tarefa num gestor de fora (Wrike, Jira,
  issue). Formato: até 64 caracteres ASCII (letras, dígitos, `.`, `_` e `-`,
  com `#` opcional na frente). O `report_template` não pode já ter a chave
  `ref`. Contrato: uma flag nova na CLI e um argumento novo no MCP
  (`testdata/contract/cli.txt` e `testdata/contract/mcp.json`).

### Alterado

- `validate` reprova report com `ref` vazia ou fora do formato. Report sem
  `ref` não muda.
- Subagentes gerenciados (TD-49), atualizados pelo `sync`: o `pm-triage` passa
  a `ref` ao `pipeline_delivery_new` só quando a demanda cita a tarefa externa,
  sem inventar o ID; o `git-delivery` lê `ref:` do report e commita
  `[<DELIVERY_ID>] [<ref>]`, com `Referência externa: <ref>` no PR/MR, e deixa
  explícito que `{TASK_CODE}` é o `DELIVERY_ID` (a `ref` nunca entra no
  branch).

## [v1.2.1] - 2026-11-09

O `doctor` passa a conferir os sensores que os subagentes do próprio projeto
pedem pelo nome (TD-48). Sem mudança de contrato (TD-37).

Projeto existente, para atualizar: fixe `PIPELINE_CLAUDE_VERSION := v1.2.1` no
`Makefile` e rode `make tools`. Nenhum arquivo gerenciado mudou; nada muda na
config. Depois, `bin/pipeline-claude doctor` pode avisar sensor pedido por um
subagente e ausente de `sensors`: declare-o ou corrija o nome no subagente.

### Alterado

- `doctor`, checagem `sensores` (TD-48): passa a conferir também os sensores
  que o texto de cada `.claude/agents/*.md` pede pelo nome (`pipeline_sensors`
  com `names: [...]`), inclusive em subagente liberado ou fora do lock. Sensor
  pedido e ausente da config é aviso; se não for do template, a ação pede para
  declará-lo com o comando do projeto ou corrigir o nome no subagente.

## [v1.2.0] - 2026-11-09

Sensor lento com prazo próprio e execução só pelo nome (TD-47). Só acréscimo
ao contrato da v1 (TD-37): dois campos opcionais em `sensors[]`.

Projeto existente, para atualizar: fixe `PIPELINE_CLAUDE_VERSION := v1.2.0` no
`Makefile`, rode `make tools` e depois `bin/pipeline-claude sync --dry-run` e
`bin/pipeline-claude sync`. Nada muda na config obrigatoriamente; sensor que
leva mais de 10 min ganha `"timeout"` e, se não deve rodar em toda validação,
`"on_demand": true`.

### Adicionado

- Sensor lento (TD-47): campos opcionais `timeout` (prazo próprio do sensor,
  formato de `time.ParseDuration`, maior que zero e até 24 h) e `on_demand`
  (fora da execução sem nomes; roda só pelo nome). O prazo da chamada
  (`sensors --timeout` informado ou `timeout_seconds` do `pipeline_sensors`)
  vence o da config; sem os dois, continua 10 min. Config só com sensores
  `on_demand` e chamada sem nomes reprova (exit 1). Contrato: dois campos
  opcionais novos em `sensors[]` (`testdata/contract/config.txt`).

### Alterado

- `sensors` sem `--timeout` deixa de impor 10 min a sensor com `timeout` na
  config; o padrão da flag continua 10 min para os demais.

## [v1.1.0] - 2026-11-07

Versão estável da v1.1. O código é o da `v1.1.0-rc.2`. A `v1.1.0-rc.1` foi
validada no projeto de demonstração
[`biblioteca-bairro`](https://github.com/rodrigodosanjosoliveira/biblioteca-bairro)
com uma delivery de código com migração pelo fluxo completo (DEL-011). Ela
provou os handoffs em arquivo, o `index sync`, os testes pulados no sensor e
no QA, a checagem `imports` e um `deny` real no log do hook. Os dois atritos
que enfraqueciam a versão foram corrigidos na `v1.1.0-rc.2`. Só acréscimos ao
contrato da v1.0 (TD-37).

Projeto existente, para atualizar: fixe `PIPELINE_CLAUDE_VERSION := v1.1.0` no
`Makefile`, rode `make tools` e depois `bin/pipeline-claude sync --dry-run` e
`bin/pipeline-claude sync`. Vindo da `v1.0.0`, faça também as trocas à mão da
config descritas na `v1.1.0-rc.1`.

Limitações conhecidas: as três da `v1.1.0-rc.2` (o `hook_log` só vê as
ferramentas de edição; o QA sem shell fica `parcial` sem a suíte com banco; os
agentes sobem banco descartável), e seguem sem validação em projeto real o
`adopt`, o provedor GitLab e os subagentes `release-ops` e `tenant-isolation`.

### Alterado

- README passa ao estado "v1.1 estável".

## [v1.1.0-rc.2] - 2026-11-06

Ajustes da validação da `v1.1.0-rc.1` na demo (DEL-011, uma delivery de código
com migração pelo fluxo completo). Só acréscimos ao contrato da v1.0 (TD-37).

Projeto na `v1.1.0-rc.1`, para atualizar:

1. Fixe `PIPELINE_CLAUDE_VERSION := v1.1.0-rc.2` no `Makefile` e rode
   `make tools`.
2. `bin/pipeline-claude sync --dry-run` e depois `bin/pipeline-claude sync`:
   três subagentes editores mudam (ver "Alterado"). Nada muda na config.

Projeto na `v1.0.0`: siga também os passos da `v1.1.0-rc.1`.

Limites conhecidos, observados na demo e mantidos nesta versão:

1. O hook só vê as ferramentas de edição. O `hook_log` registra só o que passa
   por elas, e no uso normal um `deny` quase não aparece: a sessão principal
   recusa antes de tentar, e os editores têm permissão (TD-29, TD-45).
2. O `qa-validation` não tem shell. Com o sensor de teste rodando sem a
   variável do banco, o resultado fica `parcial` até alguém rodar a suíte com
   banco e o QA conferir a evidência.
3. Subagentes com Bash podem subir um banco descartável (por exemplo, com
   `docker run`) para rodar os testes de banco; na demo, todos o apagaram no
   fim.

### Alterado

- Resumo do sensor com `"format": "go-test-json"` (TD-43): as falhas vêm antes
  dos testes pulados, e os pulados saem agrupados por pacote e motivo, com o
  motivo sem o `arquivo_test.go:NN:` do `t.Skip`. Primeiro vêm todos os
  grupos, numerados (`1. <pacote>, N pulados: <motivo>`), depois os nomes dos
  testes de cada grupo (`nomes dos pulados:`). A linha `--- SKIP` de cada
  teste sai do resumo. Na demo, a lista de 188 pulados era cortada no meio de
  uma linha e escondia pacotes inteiros; agora o corte em 8 KiB, quando
  acontece, só tira nomes e cai no fim de uma linha. Contagens, `skipped` e o
  JSON não mudam.
- `test-writer`, `dev-implementation` e `query-performance` (chegam pelo
  `sync`): gravam arquivo do projeto só com `Edit`, `Write` ou `MultiEdit`,
  nunca pelo Bash (`sed -i`, `perl -pi`, `python`, `cat >`, `tee`), e não
  desfazem alteração com `git checkout` ou `git restore`. Na DEL-011, os
  editores gravaram quase tudo pelo Bash, que não passa pelo hook, pelo
  `hook_log` nem pelo `fmt-hook`. É instrução, não garantia: o Bash continua
  com eles (TD-29).

## [v1.1.0-rc.1] - 2026-11-06

Primeiro candidato da v1.1: traz os itens do feedback da validação da
`v1.0.0-rc.4` na demo (DEL-008) que ficaram fora da `v1.0.0` (TD-41 a TD-46).
Só acréscimos ao contrato da v1.0 (TD-37).

Projeto existente, para atualizar:

1. Fixe `PIPELINE_CLAUDE_VERSION := v1.1.0-rc.1` no `Makefile` e rode
   `make tools`.
2. `bin/pipeline-claude sync --dry-run` e depois `bin/pipeline-claude sync`:
   subagentes e `/fluxo` chegam por aqui (ver "Alterado"). Arquivo editado no
   projeto não é sobrescrito; o plano mostra o que ficou para trás.
3. À mão, porque a config não é gerenciada:
   - sensor `test` com `"format": "go-test-json"` e `"skips": "warn"` (ver
     "Alterado"), para os testes pulados aparecerem;
   - `"hook_log": ".pipeline-claude/hook-log.jsonl"` no `.pipeline-claude.json`
     e `/.pipeline-claude/` no `.gitignore`, para registrar as decisões do hook;
   - `security_surface_imports`, só se a lista padrão de imports sensíveis não
     servir ao projeto.
4. `bin/pipeline-claude doctor`: a checagem `imports` aponta pacote com import
   sensível fora de `security_surface_paths`.

### Adicionado

- Ferramentas MCP `pipeline_handoff_put` e `pipeline_handoff_get` (TD-41): cada
  subagente grava o próprio handoff em
  `<deliveries_dir>/<ID>/handoffs/NN-<agente>.md`, com `NN` sequencial, e o
  próximo lê o anterior direto, sem a sessão principal reescrever resumos. O
  `put` só cria, nunca sobrescreve, e recusa sem gravar delivery inexistente,
  subagente sem arquivo em `.claude/agents/`, conteúdo vazio, com NUL ou acima
  de 64 KiB e caminho protegido. Os subagentes do fluxo passam a usá-las (ver
  "Alterado").
- Comando `pipeline-claude index sync [--base <ref>] [--dry-run] [--json]` e
  ferramenta MCP `pipeline_index_sync` (TD-42): marcam como `merged`, na
  coluna Status do índice e no `status` do front matter do report, cada
  delivery `draft` ou `em revisão` com commit `[<ID>]` na base. Não mexem em
  outro status e preservam o resto dos arquivos byte a byte, inclusive CRLF.
  Erro de git, índice sem coluna Status ou report que não dá para atualizar
  sai com 1 sem gravar nada. `--json`: `{"ok", "changes": [{"id", "from",
  "to", "commit"}]}`, com `error` quando falha.
- Sensor com testes pulados visíveis (TD-43): campos opcionais `format` (só
  `go-test-json`) e `skips` (`warn`, o padrão com `format`, ou `fail`; só vale
  com `format`). Com `format`, a saída do `go test -json` vira um resumo
  (pacotes; testes que passaram, falharam e pularam; cada teste pulado com a
  linha `--- SKIP` e o motivo; a saída dos que falharam). `skips: warn` mostra
  `AVISO: N teste(s) pulado(s)` e mantém o sensor verde; `skips: fail` reprova
  com teste pulado. Linha que não é evento JSON reprova o sensor. Cada sensor
  ganha a chave `skipped` (número) no `sensors --json` e no
  `pipeline_sensors`, com 0 em sensor sem `format`.
- Checagem `imports` no `doctor` (TD-44): avisa pacote Go que importa algo
  sensível num arquivo fora de `security_surface_paths`, pela mesma regra de
  cobertura do validador. Lê só os imports e ignora `_test.go`, `vendor/`,
  `testdata/` e diretórios que começam com `.` ou `_`. Lista padrão, por
  prefixo de caminho de import: `database/sql`, `os/exec`,
  `github.com/jackc/pgx` e `github.com/lib/pq`. O campo opcional
  `security_surface_imports` (lista não vazia) a substitui. Arquivo `.go`
  ilegível vira aviso com o caminho. É sempre aviso, nunca erro. No
  `doctor --json`, a checagem nova aparece entre `subagentes` e `binário`.
- Campo opcional `hook_log` (TD-45): caminho de arquivo relativo à raiz, que
  precisa ficar dentro dela. Com ele, o hook acrescenta uma linha JSON por
  decisão sobre Edit, Write, MultiEdit e NotebookEdit: `time` (UTC, RFC
  3339), `tool`, `path` (relativo à raiz; vazio fora dela), `agent`,
  `decision` (`allow` ou `deny`) e `rule` (`hook_log`, `no_agent_paths`,
  `protected_paths`, `report_writers`, `editor_agents`, `unprotected`,
  `outside_root` ou `unresolved_path`). Nunca grava o conteúdo da edição. O
  próprio log é bloqueado para edição por qualquer agente. Falha ao gravar o
  log bloqueia a ferramenta (exit 2).

### Alterado

- O `init` gera o sensor `test` como `["go", "test", "-json", "./..."]` com
  `"format": "go-test-json"` e `"skips": "warn"` (TD-43). A config não é
  gerenciada: num projeto existente, troque à mão em `.pipeline-claude.json`

  ```json
  {"name": "test", "cmd": ["go", "test", "./..."]}
  ```

  por

  ```json
  {"name": "test", "cmd": ["go", "test", "-json", "./..."], "format": "go-test-json", "skips": "warn"}
  ```

  e use `"skips": "fail"` se teste pulado deve reprovar (por exemplo, no CI com
  o banco disponível).
- O `init` gera `"hook_log": ".pipeline-claude/hook-log.jsonl"` e põe
  `/.pipeline-claude/` no `.gitignore` (TD-45). Num projeto existente, para
  registrar as decisões do hook, acrescente as duas linhas à mão.
- Subagentes e `/fluxo` (arquivos gerenciados: chegam pelo `sync`):
  - Os 15 subagentes da ordem do fluxo ganham `pipeline_handoff_put` e
    `pipeline_handoff_get` (TD-41). Cada um grava o próprio handoff e devolve
    à sessão principal só o caminho e as linhas `STATUS`, `PROXIMO` e
    `SINAIS`; o `git-delivery` grava o seu antes do commit, para os handoffs
    entrarem no commit da delivery. O `agent-auditor` ganha só o
    `pipeline_handoff_get`.
  - O `/fluxo` roda `git fetch` e `pipeline_index_sync` no lugar da conferência
    manual com `git log` (TD-42), passa ao próximo subagente o caminho do
    handoff anterior, não um resumo, e não escreve nem reescreve handoff.
  - O `docs-update` deixa de receber `MESCLADAS` e muda no índice só a linha da
    própria delivery, para `em revisão`. Insistir com `Edit` depois de uma
    recusa que não vem do hook vale só para o report da delivery; em outro
    arquivo, recusa bloqueia.
  - O `migration-reviewer` ganha `pipeline_sensors` e lê os testes pulados do
    sensor `test`; nenhum revisor só leitura ganha `Bash` (TD-46). O `doctor`
    passa a apontar o sensor `test` como pedido também pelo
    `migration-reviewer`, e a checagem `sensores` lista só os subagentes
    instalados no projeto.
  - O `qa-validation` cita o `skipped` do sensor de teste: teste pulado da
    camada de banco deixa o resultado `parcial`, com o motivo, não `ok`.
  - O `test-writer` valida os testes com mutantes simples contra uma
    implementação de referência, numa cópia descartável fora da árvore do
    projeto, e registra `Mutantes: N mortos, M sobreviventes` no handoff.

## [v1.0.0] - 2026-11-04

Primeira versão estável. O código é o da `v1.0.0-rc.5`, validada no projeto de
demonstração [`biblioteca-bairro`](https://github.com/rodrigodosanjosoliveira/biblioteca-bairro)
(TD-36, DEL-009) sem atrito novo. Limitações conhecidas, sem validação em
projeto real: `adopt`, provedor GitLab, os subagentes `release-ops` e
`tenant-isolation` e um bloqueio real do hook numa sessão.

### Alterado

- O contrato de [`docs/CONTRATO.md`](docs/CONTRATO.md) (TD-37) passa a seguir
  versionamento semântico: mudança incompatível só numa versão major.
- README deixa o estado "v1.0 em preparação".

## [v1.0.0-rc.5] - 2026-11-04

Quinto candidato da v1.0: corrige os atritos da validação da `v1.0.0-rc.4` na
demo (TD-36, DEL-008) que quebram o fluxo ou deixam a configuração
inconsistente sem aviso. Atenção: `validate` com report inexistente passa a sair
com 1 em vez de 2 (TD-40, em "Alterado").

### Adicionado

- `delivery new --scope <escopo> --flags <f1,f2>` e os argumentos `scope` e
  `flags` da ferramenta MCP `pipeline_delivery_new` (atrito da validação da
  `v1.0.0-rc.4`): o `pm-triage` não tem ferramenta de escrita, então o report
  nascia com `<preencher>` e `require_security: false` e só o `docs-update`, no
  fim, o corrigia. O escopo (uma linha, até 500 caracteres) entra no lugar de
  `<escopo>` do `report_template`; cada flag (chave de
  `report_schema.flag_sections`, como `require_security`) vai a `true` no front
  matter e a seção que ela exige é acrescentada, com os campos em
  `<preencher>`. Entrada inválida, flag desconhecida, escopo sem `<escopo>` no
  template e report que termina dentro de comentário sem fechar reprovam sem
  criar nada.
- A checagem `subagentes` do `doctor` avisa quando `editor_agents` ou
  `report_writers` citam um subagente sem arquivo em `.claude/agents/`
  (atrito da validação da `v1.0.0-rc.4`: `query-performance` estava em
  `editor_agents` sem o módulo habilitado e nada avisava). O aviso diz a lista e
  o nome; arquivo com front matter ilegível conta como presente e continua
  sendo erro pelo próprio front matter.

### Alterado

- O `pm-triage` avalia os sinais antes de criar a delivery e passa `scope` e
  `flags` à ferramenta. O template do report traz `- Escopo fechado: <escopo>`.
  Projetos criados antes mantêm o template deles (não é arquivo gerenciado):
  para gravar o escopo, troque o valor do campo por `<escopo>` em
  `docs-ai/deliveries/_template/report.md`; sem o marcador, o `pm-triage` cria
  a delivery sem escopo.
- `validate` com ID ou caminho de report inexistente sai com **1** (antes 2) e
  mostra `ERRO:` e `REPROVADO`, ou `findings` em `--json`, como os demais erros
  (TD-40; atrito da validação da `v1.0.0-rc.4`: a saída era só o erro de
  `stat`, sem prefixo, e o código não distinguia de chamada errada). Alvo vazio,
  ID `.`/`..`, alvo que não é arquivo e configuração ausente seguem em 2. Muda o
  código de saída desse caso antes da `v1.0.0`; quem testava `$? -eq 2` para
  "delivery inexistente" passa a testar 1.

### Corrigido

- O `.pipeline-claude.json` gerado pelo `init` só lista `query-performance` em
  `editor_agents` quando o módulo está em `--modules`. Antes listava sempre, e
  o novo aviso do `doctor` dispararia em todo projeto sem o módulo. Projetos
  existentes mantêm o arquivo deles: tire o nome da lista ou habilite o módulo
  em `enabled_modules` e rode `sync`.
- Erro de opção da CLI (opção desconhecida, sem valor, valor inválido) sai em
  português e com o prefixo do comando, como as demais mensagens, seguido da
  ajuda; antes vinha o texto em inglês do pacote `flag`. O código de saída
  continua 2. O `adopt` deixa de repetir o nome do comando no erro
  (`pipeline-claude adopt: adopt: ...`).
- `validate` com configuração ausente ou inválida usa o mesmo texto dos outros
  comandos (`configuração ausente ou inválida: ...`) e a dica do `doctor`.
  Código de saída 2, como antes.
- Skill `fluxo` descreve o ciclo de correção depois de um bloqueio de revisor
  (`test-writer` com o teste que reproduz o achado, `dev-implementation`, o
  mesmo revisor de novo) e quais revisores só leitura podem rodar em paralelo.
- `docs-update` preenche o report com `Edit` e distingue a recusa do hook do
  pipeline (começa por "BLOQUEADO pelo pipeline-claude") da recusa da camada
  de ferramentas do Claude Code, vista na validação da `v1.0.0-rc.4` num
  `Write` do report.
- Template do report e `docs-update` dizem que títulos de seção e rótulos de
  campo são fixos: o validador os procura exatamente como no template. O
  template do report não é gerenciado; projetos existentes copiam o aviso à
  mão se quiserem.

## [v1.0.0-rc.4] - 2026-10-29

Quarto candidato da v1.0: o fluxo de delivery passa a manter o status das
deliveries no índice, atrito da demo (TD-36) com a `v1.0.0-rc.3`.

### Corrigido

- Status das deliveries no índice: a skill `fluxo` confere, antes do
  `pm-triage`, quais deliveries em `draft` ou `em revisão` já têm commit na
  `base_ref` (`git log --fixed-strings --grep "[<ID>]"`) e o `docs-update`
  marca essas como `merged` e a delivery atual como `em revisão`, só na coluna
  Status. Antes, nenhum passo do fluxo mudava o status. Chega aos projetos pelo
  `sync`.

## [v1.0.0-rc.3] - 2026-10-29

Terceiro candidato da v1.0: corrige os atritos da revisão das primeiras
deliveries do projeto de demonstração (TD-36), feitas com a `v1.0.0-rc.2`.

### Adicionado

- `init` avisa (em stderr, sem mudar o código de saída) quando o último
  elemento do `--module`, sem o sufixo `/vN`, difere do nome do projeto:
  costuma ser erro de digitação.
- Template do report com a seção "Code Review" (`Resultado` e `Bloqueios e
  sugestoes`); o `code-reviewer` diz que a saída dele alimenta essa seção.

### Corrigido

- Checklist do template do report: o item dos sensores cita todos os do
  `.pipeline-claude.json`, não só `vet`, `test` e `build`.

## [v1.0.0-rc.2] - 2026-10-28

Segundo candidato da v1.0, usado pelo projeto de demonstração (TD-36): corrige
os atritos do ensaio com a `v1.0.0-rc.1`. A revisão das primeiras deliveries da
demo levou à `v1.0.0-rc.3`.

### Corrigido

- CI gerado pelo `init`: o job de gates roda no Go estável (`go-version:
  stable` no GitHub, `golang:1` no GitLab), não no Go do `go.mod`. Com a linha
  do `go.mod` sem correção de segurança, o sensor `vuln` reprovava o primeiro
  push pela biblioteca padrão do toolchain. A validação da delivery continua no
  Go do `go.mod`.
- `.gitignore` gerado ignora `/<nome>`, o binário que o sensor `build`
  (`go build ./...`) grava na raiz do projeto.
- `pre-push` gerenciado aceita o primeiro push que cria a `main` num remoto
  onde ela ainda não existe (repositório vazio), sem `--no-verify`; push para
  uma `main` que já existe continua bloqueado. Chega aos projetos pelo `sync`.

## [v1.0.0-rc.1] - 2026-10-28

Primeiro candidato da v1.0 (TD-38). O ensaio do projeto de demonstração com
ela levou à `v1.0.0-rc.2`.

### Adicionado

- Contrato estável da v1.0 congelado por testes (TD-37): campos do
  `.pipeline-claude.json` e do `.pipeline-claude.lock`, comandos, opções e
  códigos de saída da CLI, chaves e tipos das saídas `--json`, ferramentas e
  recursos MCP e destinos da área gerenciada, em `testdata/contract/`.
- `init` gera o CI do projeto pelo provedor: `.github/workflows/delivery.yml`
  com `--provider github` e `.gitlab-ci.yml` com `--provider gitlab`, com o job
  de gates (`make tools` e `pipeline-claude sensors`) e a validação da delivery
  em PR/MR de branch `task/<ID>`. O `adopt` continua sem criar CI.
- `.gitignore` do projeto novo ignora `.claude/settings.local.json` (aceite do
  servidor MCP e permissões locais do Claude Code).
- `CHANGELOG.md` e [`docs/CONTRATO.md`](docs/CONTRATO.md): o que é estável a
  partir da v1.0 e a política de versão.

### Corrigido

- `doctor` lê `Makefile` e `go.mod` com fim de linha CRLF: a versão fixada do
  toolkit e a versão do Go deixam de sair como ausentes no Windows.

### Alterado

- CI do toolkit roda os testes também em macOS e Windows (TD-39); o
  repositório fixa fim de linha LF (`.gitattributes`).

## [v0.3.0] - 2026-10-28

### Adicionado

- `report_writers` no `.pipeline-claude.json` (TD-35): revisor que escreve a
  própria seção do report pode editar só dentro de `deliveries_dir`; o hook
  bloqueia o resto. O `doctor` aceita Edit e Write nesses revisores, mas não
  Bash.
- [`docs/CI.md`](docs/CI.md): receitas para validar a delivery no GitLab CI e
  no GitHub Actions.

## [v0.2.0] - 2026-10-27

### Adicionado

- Comando `adopt` (TD-31 a TD-33): instala a pipeline num projeto Go que já
  existe. Só cria o que falta, nunca altera arquivo existente, registra no lock
  como `released` o que já existia diferente do template e imprime o trecho a
  acrescentar em cada arquivo existente; `--dry-run` mostra o plano.
- `doctor` confere as ferramentas de cada subagente em `.claude/agents/`,
  gerenciado ou do projeto (TD-34): revisor com escrita ou Bash é apontado.
- Guia de adoção em [`docs/ADOCAO.md`](docs/ADOCAO.md).

## [v0.1.0] - 2026-10-27

Primeira versão instalável (Fases 0 a 3).

### Adicionado

- `hook` (`PreToolUse`): bloqueia edição de caminho protegido fora dos agentes
  autorizados, com falha fechada (payload ilegível, config inválida ou erro de
  git bloqueiam).
- `fmt-hook` (`PostToolUse`): formata o `.go` editado com `go/format`, sem
  depender de `gofmt` no PATH.
- `validate`: confere o report de delivery contra o `report_schema` do projeto,
  o índice de deliveries e o diff completo da branch; `flag_front` exige campo
  do front matter quando a flag é verdadeira (TD-30).
- `sensors`: roda os gates do projeto por argv, sem shell, com timeout e saída
  limitada; `--json` para automação.
- `delivery new`: cria o report da próxima delivery com ID sequencial e registra
  no índice, sem sobrescrever.
- `doctor`: diagnóstico do ambiente e do projeto (Go, binário fixado, hooks
  registrados, arquivos gerenciados, sensores pedidos).
- `mcp`: servidor MCP por stdio com `pipeline_doctor`, `pipeline_validate`,
  `pipeline_sensors`, `pipeline_delivery_new` e `pipeline_diff` (diff de
  revisão só leitura, TD-29), e os recursos de configuração efetiva, índice de
  deliveries e invariantes do projeto.
- `init`: projeto novo `api` Go + PostgreSQL com subagentes, skills, hooks, MCP,
  pre-push, gates e documentação de delivery, gerado por staging e com o lock
  `.pipeline-claude.lock`; `--git` inicia o repositório.
- `sync`: atualiza os arquivos gerenciados pelo lock sem sobrescrever edição
  local; `--dry-run` e `--release <caminho>`.
- Revisores gerados só leitura: diff e sensores chegam pelo MCP (TD-29).
- `enabled_modules` recusa módulo repetido (TD-28).

[Não lançado]: https://github.com/rodrigodosanjosoliveira/pipeline-ai-claude/compare/v1.6.0...HEAD
[v1.6.0]: https://github.com/rodrigodosanjosoliveira/pipeline-ai-claude/compare/v1.5.0...v1.6.0
[v1.5.0]: https://github.com/rodrigodosanjosoliveira/pipeline-ai-claude/compare/v1.4.0...v1.5.0
[v1.4.0]: https://github.com/rodrigodosanjosoliveira/pipeline-ai-claude/compare/v1.3.0...v1.4.0
[v1.3.0]: https://github.com/rodrigodosanjosoliveira/pipeline-ai-claude/compare/v1.2.1...v1.3.0
[v1.2.1]: https://github.com/rodrigodosanjosoliveira/pipeline-ai-claude/compare/v1.2.0...v1.2.1
[v1.2.0]: https://github.com/rodrigodosanjosoliveira/pipeline-ai-claude/compare/v1.1.0...v1.2.0
[v1.1.0]: https://github.com/rodrigodosanjosoliveira/pipeline-ai-claude/compare/v1.1.0-rc.2...v1.1.0
[v1.1.0-rc.2]: https://github.com/rodrigodosanjosoliveira/pipeline-ai-claude/compare/v1.1.0-rc.1...v1.1.0-rc.2
[v1.1.0-rc.1]: https://github.com/rodrigodosanjosoliveira/pipeline-ai-claude/compare/v1.0.0...v1.1.0-rc.1
[v1.0.0]: https://github.com/rodrigodosanjosoliveira/pipeline-ai-claude/compare/v1.0.0-rc.5...v1.0.0
[v1.0.0-rc.5]: https://github.com/rodrigodosanjosoliveira/pipeline-ai-claude/compare/v1.0.0-rc.4...v1.0.0-rc.5
[v1.0.0-rc.4]: https://github.com/rodrigodosanjosoliveira/pipeline-ai-claude/compare/v1.0.0-rc.3...v1.0.0-rc.4
[v1.0.0-rc.3]: https://github.com/rodrigodosanjosoliveira/pipeline-ai-claude/compare/v1.0.0-rc.2...v1.0.0-rc.3
[v1.0.0-rc.2]: https://github.com/rodrigodosanjosoliveira/pipeline-ai-claude/compare/v1.0.0-rc.1...v1.0.0-rc.2
[v1.0.0-rc.1]: https://github.com/rodrigodosanjosoliveira/pipeline-ai-claude/compare/v0.3.0...v1.0.0-rc.1
[v0.3.0]: https://github.com/rodrigodosanjosoliveira/pipeline-ai-claude/compare/v0.2.0...v0.3.0
[v0.2.0]: https://github.com/rodrigodosanjosoliveira/pipeline-ai-claude/compare/v0.1.0...v0.2.0
[v0.1.0]: https://github.com/rodrigodosanjosoliveira/pipeline-ai-claude/releases/tag/v0.1.0
