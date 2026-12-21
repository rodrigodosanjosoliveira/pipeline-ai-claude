# Decisões do toolkit pipeline-ai-claude

Registro das decisões que definem o toolkit, com o motivo de cada uma. Marcações
`C-xx` identificam divergências deliberadas em relação ao pipeline-ai; a
divergência está descrita na própria decisão.

**Referência de leitura:** pipeline-ai `main` em `0eac73a` (v0.5.0 + tipo `cli`).

## Escopo e distribuição

### TD-01 — Projeto apartado do pipeline-ai
O toolkit não altera nem depende do pipeline-ai, que segue fixado no Antigravity.
Código pode ser portado (MIT) com registro de origem.
**Motivo:** os dois runtimes evoluem em ritmos e protocolos diferentes; uma base
compartilhada obrigaria cada mudança a quebrar ou contornar o outro lado.

### TD-02 — Runtime alvo: Claude Code
Subagentes em `.claude/agents/` com `tools:`, commands em `.claude/commands/`,
hooks no `.claude/settings.json`, MCP em `.mcp.json`.
**Motivo:** no Claude Code a identidade do agente (`agent_type`) e a restrição de
ferramentas por agente são aplicadas pelo runtime, não só por instrução de prompt.

### TD-03 — Go, núcleo só stdlib
Sem dependência externa no `go.mod`; gate `make stdlib-only` no CI.
**Motivo:** binário estático sem `python3`/`jq`/bash no Windows; mesma motivação do
D-16 e D-19 do pipeline-ai.

### TD-04 — Público, MIT, GitHub
`github.com/rodrigodosanjosoliveira/pipeline-ai-claude`. Binário `pipeline-claude`.

### TD-05 — Nada de projeto real no repositório
Fixtures sanitizadas por `tools/fixture-sanitize` e verificadas por
`TestFixturesVersionadas`; lista privada de termos via
`PIPELINE_CLAUDE_FIXTURE_BLOCKLIST`. Testes de paridade contra reports reais leem
um corpus fora do repositório (`PIPELINE_CLAUDE_PARITY_CORPUS`) e são ignorados no
CI. Templates e exemplos usam domínio fictício.

### TD-06 — Instalação fora do `go.mod` do projeto
Projetos instalam com `go install .../cmd/pipeline-claude@<versão>` fixada no
`Makefile` deles, não com a diretiva `tool`.
**Motivo:** a ferramenta de governança não deve entrar no grafo de dependências do
produto, que o `govulncheck` e o `go mod tidy` do projeto verificam (C16).

### TD-07 — Escopo da v1: `api` + PostgreSQL; provedores GitHub e GitLab
`cli` e `desktop` ficam para depois.

## Governança

### TD-08 — Falha fechada em todo o caminho do hook
Payload ilegível, ferramenta de edição sem caminho, configuração ausente ou
inválida: exit 2.
**Diverge de:** pipeline-ai libera com JSON inválido (teste "JSON inválido não
trava a sessão") (C1).

### TD-09 — Resolução de caminho
Caminho relativo resolvido contra a raiz do projeto (não contra o cwd do processo);
symlinks seguidos (`EvalSymlinks` no maior prefixo existente); comparação de
caminhos protegidos sem diferenciar caixa (errar para o lado do bloqueio); campo
`notebook_path` no `NotebookEdit` (C2, P3).

### TD-10 — Modelo de autorização combinado
`protected_paths` editáveis só por `agent_type ∈ editor_agents`; `no_agent_paths`
não editáveis por nenhum agente (aplicação fora da sessão). Sessão principal
nunca edita caminho protegido (C3).

### TD-11 — Diff completo no validador
União de `<base>...HEAD`, working tree, staged e não rastreados, com renomeação
desligada (`--no-renames`). Falha do git reprova, salvo `--no-git` explícito (C9).

### TD-12 — Esquema de report declarado na configuração
Front matter, seções, campos obrigatórios, flag → seção/campos, nível de título,
valores-placeholder. Booleanos estritos (`true`/`false`) (C10, C12).

### TD-13 — Flags derivadas do diff
`auto_flags` (padrão de caminho → flag) generaliza o D-14 do pipeline-ai; o
validador reprova quando o diff toca o padrão e a flag está `false`.

### TD-14 — Configuração própria
`.pipeline-claude.json` (não colide com `.pipeline-ai.json`), `DisallowUnknownFields`,
`version: 1`.

### TD-15 — Arquivos gerenciados × arquivos do projeto
O toolkit só atualiza o que gerou e o projeto não editou, conferido por sha256 em
`.pipeline-claude.lock`. `CLAUDE.md`, `docs-ai/`, permissões e configuração são do
projeto (C17).

### TD-16 — MCP só grava fora de caminho protegido
`sync` não é exposto via MCP (C17).

### TD-17 — Escrita confinada ao destino
`init`, `sync`, `adopt` e `delivery new` validam nomes (`^[a-z][a-z0-9-]*$` para
projeto) e conferem que todo caminho gravado fica dentro do destino após
`filepath.Clean` (C18).

## Fase 2

### TD-18 — `fmt-hook` formata com `go/format`, no `PostToolUse`
Só arquivo `.go` dentro da raiz do projeto e fora de `no_agent_paths`, resolvido
como no hook (TD-09). Formata com `go/format` da stdlib, sem depender de `gofmt`
no PATH; grava só se mudou, por arquivo temporário + rename, preservando a
permissão. Payload ilegível ou evento diferente de `PostToolUse` → exit 2 (TD-08).
Erro de sintaxe → exit 2 com a mensagem do parser: no `PostToolUse` o exit 2 não
desfaz a edição, devolve o erro ao agente para ele corrigir.
**Motivo:** formatação determinística sem gastar turno (D-18 do pipeline-ai) e sem
dependência de ferramenta externa no Windows (TD-03).
**Ressalva:** a formatação segue a versão do Go que compilou o binário; o `doctor`
já confere o Go do projeto.

### TD-19 — `sensors` executa argv, sem shell
Cada sensor roda `cmd` como argv na raiz do projeto, na ordem declarada, com
timeout por sensor (`--timeout`, padrão 10 min) e saída capturada com limite.
Todos rodam, mesmo depois de uma falha, para o relatório ficar completo. Comando
ausente, timeout ou exit ≠ 0 reprovam. Nenhum sensor configurado → exit 1
(nada foi verificado; falha fechada, TD-08).
**Motivo:** sem shell não há quoting nem diferença entre sh e cmd.exe (TD-03).

### TD-20 — `delivery new` gera ID sequencial por prefixo e nunca sobrescreve
ID = `<prefixo>-<NNN>`, com prefixo de `delivery_prefixes` e `NNN` = maior número
do prefixo no índice e em `deliveries_dir`, mais um, com três dígitos no mínimo.
O ID gerado tem de casar `delivery_id_pattern`. Diretório e report criados em modo
exclusivo; índice reescrito por arquivo temporário + rename; se o índice falhar,
o diretório criado é removido. Título de uma linha, sem `|` nem caractere de
controle. Escrita confinada ao destino (TD-17).
**Motivo:** dois agentes ou duas pessoas criando delivery ao mesmo tempo não
podem gerar o mesmo ID em silêncio nem corromper o índice.

### TD-21 — MCP: stdio, ferramentas de leitura e `delivery_new` restrita
JSON-RPC 2.0 por linha no stdin/stdout; stdout só carrega protocolo, log vai
para stderr. Ferramentas: `pipeline_doctor`, `pipeline_validate`,
`pipeline_sensors`, `pipeline_delivery_new`. `pipeline_delivery_new` é recusada
quando `deliveries_dir` ou `index_file` está em `protected_paths` (TD-16).
Configuração ausente ou inválida → toda ferramenta responde `isError`. `sync`
não é exposto (TD-16).

## Fase 3

### TD-22 — Templates embutidos com catálogo explícito
`internal/templates` embute (`embed.FS`) os arquivos gerados e declara cada um
num catálogo: caminho de destino, classe (**gerenciado** ou **do projeto**,
TD-15) e condição (sempre, ou módulo de `enabled_modules`). Renderização com
`text/template`, delimitadores `[[`/`]]` (Markdown e JSON usam `{{` à vontade) e
`missingkey=error`. Arquivo gerenciado depende só da versão do toolkit e de
`enabled_modules`, nunca de nome, módulo Go ou resumo do projeto: o `sync`
consegue re-renderizá-lo só com a config.
Templates portados do pipeline-ai registram a origem no `NOTICE` (uma linha por
grupo de arquivos), **não** em cabeçalho no arquivo, que iria parar no projeto
gerado. O arquivo Go do catálogo leva o cabeçalho normal.
**Motivo:** o catálogo é a fonte única do que é gerenciado; sem ele, `sync` e
`init` divergem sobre o que o toolkit é dono.

### TD-23 — `.pipeline-claude.lock`
JSON com `version: 1`, `toolkit_version`, `files` (caminho → sha256 em hex) e
`released` (caminhos que o projeto assumiu), chaves ordenadas, LF e quebra de
linha final: escrever duas vezes o mesmo lock dá os mesmos bytes. O sha256 é do
conteúdo com CRLF normalizado para LF (checkout com `autocrlf` no Windows não
pode virar "editado"). Leitura estrita (`DisallowUnknownFields`, versão
obrigatória); caminho relativo com `/`, limpo, sem `..`, e dentro da área
gerenciada (`.claude/agents/`, `.claude/skills/`, `.githooks/`). Lock ilegível
ou com caminho fora da área: `sync` e `doctor` falham fechado (TD-08).
**Motivo:** um lock adulterado não pode fazer o `sync` gravar ou apagar fora do
que o toolkit gera.

### TD-24 — `init` gera em diretório novo, por staging
`pipeline-claude init <nome>`: nome `^[a-z][a-z0-9-]*$` (TD-17), só `api` +
PostgreSQL (TD-07), provedor `github|gitlab`. O destino não pode existir, ou tem
de ser um diretório vazio. Tudo é gerado num diretório temporário irmão do
destino e movido no fim (rename do staging, ou de cada entrada para dentro do
destino vazio); qualquer falha remove o staging e deixa o destino como estava.
Nada é sobrescrito. A versão fixada no `Makefile` gerado (TD-06) é a do binário
se for versão de módulo (`vX.Y.Z`, pré-lançamento ou pseudo-versão); build
`dev`/`dirty` exige `--toolkit-version` explícito. `--git` roda `git init -b
main` e `git config core.hooksPath .githooks`; não faz commit.
**Motivo:** `init` pela metade deixa um projeto que parece válido e não é.

### TD-25 — `sync` só toca o que gerou e o projeto não editou
Plano por arquivo gerenciado esperado (catálogo + `enabled_modules`) e por
entrada do lock:

| Situação | Ação |
|---|---|
| no lock, disco = lock, template igual | nada |
| no lock, disco = lock, template mudou | atualiza |
| no lock, disco ≠ lock | **editado**: não toca |
| no lock, ausente no disco | recria (é o jeito de restaurar um editado) |
| fora do lock, ausente no disco | cria |
| fora do lock, existe no disco | **não gerenciado**: não toca |
| em `released` | nada, nunca |
| no lock, fora do esperado (template removido ou módulo desligado), disco = lock | apaga |
| idem, disco ≠ lock | **editado**: não toca, sai do lock só com `--release` |

Grava por temporário + rename, recusa symlink em qualquer componente do caminho
e confere o destino dentro da raiz (TD-17). O lock é reescrito no fim com o que
foi aplicado. `--dry-run` mostra o plano sem gravar; `--release <caminho>` move a
entrada para `released`. Exit 0 sem conflito, 1 com editado ou não gerenciado, 2
com config ou lock ausente/inválido, ou versão do binário ≠ versão do `Makefile`
(templates de outra versão desfariam o pin, TD-06). Não exposto via MCP (TD-16).
**Motivo:** atualizar templates sem atropelar o que o projeto ajustou (C17).

### TD-26 — Camada Claude Code gerada
- **Subagentes** em `.claude/agents/<nome>.md` (gerenciados), `name` igual ao
  nome do arquivo (o hook compara `agent_type` com `editor_agents`, TD-10),
  `tools` explícito em todos. Núcleo: `pm-triage`, `architecture-guardrails`,
  `test-writer`, `dev-implementation`, `code-reviewer`, `security-review`,
  `supply-chain-review`, `qa-validation`, `docs-update`, `git-delivery`.
  Módulos: um por entrada de `config.Modules`.
- **Revisores sem escrita** (resolve o ponto em aberto 2): `code-reviewer`,
  `security-review`, `supply-chain-review`, `architecture-guardrails`,
  `migration-reviewer`, `agent-auditor` e `tenant-isolation` não recebem `Edit`,
  `Write`, `MultiEdit` nem `NotebookEdit`. Ajuste pós-review volta ao
  `dev-implementation`.
- **Fluxo** (resolve o ponto 3): `security-review` uma vez, depois do
  `code-reviewer`, obrigatório quando o diff toca `security_surface_paths` (a
  flag `require_security` já é forçada pelo validador, TD-13).
- **Esquema de report** (resolve o ponto 4): o `config.DefaultReportSchema`; o
  `.pipeline-claude.json` gerado não declara `report_schema`, e o
  `report_template` gerado bate com ele.
- **`tenant-isolation`** (resolve o ponto 5): entra como subagente genérico,
  porque a config já aceita o módulo; desligado por padrão.
- **Pre-push** (resolve o ponto 6): `.githooks/pre-push` gerenciado, bloqueando
  push direto na `main`; ativo com `init --git` ou `git config core.hooksPath
  .githooks`.
- **Skills** de fluxo em `.claude/skills/<nome>/SKILL.md` (gerenciadas; o Claude
  Code unificou commands e skills e recomenda skills): `nova-delivery`,
  `fluxo`, `validar`.
- **Do projeto** (gerados uma vez, nunca tocados pelo `sync`): `CLAUDE.md`,
  `.claude/settings.json`, `.mcp.json`, `.pipeline-claude.json`, `Makefile`,
  `.gitignore`, `go.mod`, código inicial, `docs-ai/`.
- `.claude/settings.json` registra `hook` (PreToolUse,
  `Edit|Write|MultiEdit|NotebookEdit`) e `fmt-hook` (PostToolUse,
  `Edit|Write|MultiEdit`) com `"${CLAUDE_PROJECT_DIR}"/bin/pipeline-claude`, e
  `permissions.deny` de `Edit` em `/.claude/**`, `/.mcp.json`,
  `/.pipeline-claude.json` e `/.pipeline-claude.lock` (âncora `/` = raiz; vale
  também para subagentes). Os mesmos caminhos vão em `no_agent_paths` (TD-10, e portanto também em
  `protected_paths`):
  duas camadas, uma do runtime e uma do hook.
- `.mcp.json` registra `pipeline-claude mcp` com
  `"${CLAUDE_PROJECT_DIR:-.}/bin/pipeline-claude"` (a variável só existe no
  processo do servidor; o padrão `.` cobre o resto).
**Motivo:** a identidade e as ferramentas do agente são aplicadas pelo runtime
(TD-02); o que a sessão principal não pode editar fica negado em duas camadas.

### TD-27 — `doctor` confere os arquivos gerenciados
Checagem `sync`: lock ausente → aviso (projeto anterior ao `init` ou ainda sem
`adopt`); lock inválido → erro; plano do `sync` com editado ou não gerenciado →
aviso listando os caminhos; atualização pendente → aviso com `pipeline-claude
sync`. Nunca grava.

## Depois da Fase 3

### TD-28 — `enabled_modules` sem repetição
A config recusa módulo repetido em `enabled_modules`, com o índice e o nome na
mensagem. O `init` já recusava e os templates não renderizam lista repetida; o
`sync` deixa de tirar a repetição em silêncio e também reprova. Config inválida
faz o hook bloquear toda edição (TD-08): o `doctor` mostra o motivo.
**Motivo:** o mesmo arquivo era válido para a config e inválido para os
templates; cada consumidor novo (o `adopt`, na Fase 4) teria de lembrar de tirar
a repetição. Sem projeto em versão publicada, recusar agora não quebra ninguém.

### TD-29 — Revisores só leitura; diff e checagens pelo MCP
Subagente fora de `editor_agents` não recebe Bash nem ferramenta de escrita, com
uma exceção: `git-delivery` (commit e push). O diff vem da ferramenta MCP
`pipeline_diff`, só leitura: arquivos alterados como no TD-11 (os não
rastreados listados à parte, sem conteúdo), patch `git diff <merge-base>` contra
o `base_ref`, filtro opcional por caminho (pathspec literal, sem mágica) e corte
em 64 KiB com aviso. Checagem que pedia shell vira sensor do projeto (`vuln`:
govulncheck fixado; `mod_verify`: `go mod verify`), rodado por
`pipeline_sensors`: o comando fica na config, que está em `no_agent_paths`.
Projeto existente recebe os subagentes pelo `sync`; os sensores entram na config
à mão, e o `doctor` avisa sensor que um subagente usa e a config não tem.
**Limite conhecido:** a sessão principal, os editores e o `git-delivery` mantêm
Bash, que grava sem passar pelo hook nem pelo `permissions.deny`. O hook protege
contra edição pelas ferramentas de edição, não contra um agente com shell; o que
pega depois é o diff na PR, o `auto_flags` do `validate`, o pre-push e o CI.
**Motivo:** o revisor lê conteúdo não confiável (o diff) e é o alvo natural de
injeção de prompt; a lista de ferramentas é garantida pelo Claude Code, a
instrução "não contorne com o Bash" não. Complementa o TD-21 (ferramentas MCP) e
o TD-26 (ferramentas dos subagentes).

### TD-30 — `flag_front`: flag que exige campo do front matter
`report_schema.flag_front` liga uma flag do front matter (qualquer chave
`^[a-z][a-z0-9_]*$`, não só `require_*`) aos campos do front matter que ela
exige quando é `true`; por exemplo, `{"arquitetura_change": ["aprovacao"]}`. A
flag passa a ter valor estrito (`true`/`false`) e o campo exigido segue as
regras de preenchimento do `front_required` (placeholder e `<...>` reprovam).
Sem `flag_front`, nada muda.
**Motivo:** projeto existente com regra "mudança de arquitetura exige
aprovação registrada" não tinha como expressá-la no esquema; o `adopt` (Fase
4) perderia a regra.

## Fase 4

### TD-31 — `adopt` só cria; arquivo existente nunca é alterado
`pipeline-claude adopt` instala a pipeline num projeto Go existente sem reescrever
nada que já está lá. Cria o que falta da camada gerada (subagentes, skills,
pre-push, `.mcp.json`, `.claude/settings.json`, `.pipeline-claude.json`) e o
lock. Para arquivo que já existe e precisaria de conteúdo do toolkit
(`.claude/settings.json` com outros hooks, `Makefile`, `CLAUDE.md`,
`.gitignore`), imprime o trecho exato a acrescentar; o `doctor` confere se
entrou. Código, `go.mod`, `docs-ai/` e `.claude/commands/` nunca são tocados.
Cada arquivo é criado com `O_EXCL`, conferido dentro da raiz (TD-17), sem
seguir symlink; falha no meio remove o que esta execução criou.
**Motivo:** mesclar automaticamente JSON e Markdown de outro autor reordena ou
perde conteúdo; a instrução impressa é revisável no diff da adoção.

### TD-32 — Lock da adoção: o que já existe é do projeto
Arquivo da área gerenciada (TD-23) criado pelo `adopt` entra em `files`.
Arquivo que já existia entra em `files` se for igual ao template (hash, TD-23);
diferente, entra em `released` (do projeto: o `sync` nunca o toca, TD-25).
Arquivo da área gerenciada fora do catálogo fica fora do lock. O `sync`
seguinte parte desse lock como num projeto criado pelo `init`.
**Motivo:** subagentes customizados carregam conhecimento do projeto (regras
de domínio, build tags, aprovações) que o template genérico não tem; trocar
por padrão seria regressão.

### TD-33 — Pré-condições da adoção
O `adopt` exige: raiz com `go.mod` (só `api` Go + PostgreSQL, TD-07), working
tree do git limpo (`git status --porcelain` vazio, para a adoção ser um diff
revisável), nenhum `.pipeline-claude.lock` (projeto já adotado usa `sync`) e
versão do toolkit fixável (como no `init`, TD-24). `.pipeline-claude.json`
existente precisa passar no `config.Load`; ausente, é criado a partir do
template com o provedor do remote `origin`, o módulo do `go.mod` e
`enabled_modules` com os módulos cujos subagentes já existem. `--dry-run`
mostra o plano sem gravar. Exit 0 ok, 1 falha de escrita, 2 pré-condição ou
uso inválido. Não exposto via MCP (TD-16).
**Motivo:** adoção pela metade ou sobre trabalho não commitado mistura a
mudança do toolkit com a do projeto.

### TD-34 — `doctor` confere os subagentes, gerenciados ou do projeto
Checagem `subagentes`: cada `.claude/agents/*.md` com front matter legível,
`name` igual ao arquivo e `tools` explícito; fora de `editor_agents`, nenhum com
ferramenta de escrita nem Bash, exceto `git-delivery` (TD-29). Violação é
aviso com o nome e a ferramenta; front matter ilegível é erro. Vale também para
subagente em `released`.
**Motivo:** depois do `adopt`, os subagentes do projeto ficam fora do `sync`; a
regra do TD-29 precisa de uma checagem que não dependa do template.

## Depois da Fase 4

### TD-35 — `report_writers`: revisor que escreve o report fica em `deliveries_dir`
`report_writers` na config lista subagentes fora de `editor_agents` que
escrevem a própria seção do report. O hook os limita a `deliveries_dir`:
qualquer edição deles fora dali é bloqueada, mesmo em caminho não protegido;
`protected_paths` e `no_agent_paths` continuam valendo antes. O `doctor` aceita
ferramenta de escrita nesses subagentes, mas não Bash, que não passa pelo hook.
Exige `deliveries_dir` fora de `protected_paths` e nome fora de
`editor_agents`. Sem `report_writers`, nada muda.
**Motivo:** projeto adotado em que cada revisor preenche sua seção do report
(TD-34 avisava para sempre); o aviso vira regra aplicada pelo hook, mais
restrita que antes (o revisor deixa de poder editar qualquer arquivo não
protegido).

## Fase 5

### TD-36 — Projeto de demonstração público, criado pelo `init`
O piloto do `init` é um projeto fictício, `biblioteca-bairro` (API de
empréstimos de uma biblioteca de bairro), num repositório público próprio,
separado deste: projeto dentro do repositório do toolkit herdaria a config, o
git e o CI do toolkit e não provaria nada. É criado com `pipeline-claude init
--git` numa versão candidata, recebe o CI de validação de delivery e pelo menos
uma delivery feita pelo fluxo completo numa sessão do Claude Code aberta nele, e
é atualizado pelo `sync` a cada versão do toolkit. Serve de referência pública:
README do toolkit aponta para ele.
**Motivo:** o `adopt` foi provado num projeto real (Fase 4); o `init` só tinha
testes de ponta a ponta. Um projeto vivo, público e fictício mostra o fluxo
inteiro sem expor nada de empresa (TD-05).

### TD-37 — Contrato estável da v1.0
A partir da `v1.0.0`, mudança incompatível só numa versão maior (com caminho de
módulo `/v2`, regra do Go). Fazem parte do contrato:
- `.pipeline-claude.json` `version: 1`: campos, padrões e validação (campo
  novo opcional é compatível; campo removido, renomeado ou com validação mais
  restrita que reprove config válida não é);
- `.pipeline-claude.lock` `version: 1`;
- comandos, opções e códigos de saída da CLI (0 ok, 1 reprovado, 2 bloqueio ou
  uso inválido);
- saídas `--json` (chave nova é compatível; chave removida ou com tipo
  diferente não é); a saída humana não é contrato;
- hook e fmt-hook: protocolo do Claude Code, decisão (exit 0/2) e falha fechada;
- ferramentas e recursos MCP: nomes, argumentos e URIs;
- área gerenciada (`.claude/agents/`, `.claude/skills/`, `.githooks/`) e o
  significado de `files` e `released`.
O conteúdo dos templates não é contrato: muda em qualquer versão e chega pelo
`sync`. Testes de contrato com arquivos-referência em `testdata/contract/`
congelam o que dá para congelar; mudar um arquivo-referência exige entrada no
`CHANGELOG.md`.
**Motivo:** projetos fixam a versão no `Makefile` e atualizam pelo `sync`;
sem contrato escrito, cada versão nova é uma aposta.

### TD-38 — Distribuição e release da v1.0
Só `go install` com a versão fixada no `Makefile` (TD-06); nenhum binário
anexado. Release = tag anotada na `main` + GitHub Release com as notas do
`CHANGELOG.md` (formato "Keep a Changelog", seções por versão desde a
`v0.1.0`). Antes da `v1.0.0`, uma `v1.0.0-rc.N` usada pelo projeto de
demonstração. O plugin do Claude Code ficou para depois da v1.0 e foi
descartado por ora no TD-60.
**Motivo:** os projetos-alvo são Go (TD-07), então o Go já está no ambiente;
binário extra seria artefato a assinar e manter sem ganho.

### TD-39 — CI em Linux, macOS e Windows
O CI do toolkit roda `go test` também em macOS e Windows. Teste que depende de
`sh`, de permissão Unix ou de symlink pula com motivo explícito nessas
plataformas, nunca em silêncio; o resto passa nas três.
**Motivo:** o hook, o fmt-hook e a comparação de caminho sem caixa (TD-09)
foram escritos para Windows e macOS, mas só eram testados em Linux.

### TD-40 — `validate` com report inexistente reprova (1)
`pipeline-claude validate` com ID ou caminho cujo report não existe (ou não pode
ser lido por `stat`) sai com 1 e mostra o erro no formato dos demais, em texto
(`ERRO:` e `REPROVADO`) e em `--json` (`findings`). Continuam uso inválido (2):
alvo vazio, ID `.` ou `..` ou com NUL, alvo que existe mas não é arquivo, e
configuração ausente ou inválida. Mudança de código de saída antes da `v1.0.0`,
com o rc.4 na validação da demo.
**Motivo:** quem automatiza (CI, `pipeline_validate`) distingue "validador
reprovou" de "chamada errada"; delivery que não existe é resultado da
validação, não erro de quem chamou, e a falha fechada (regra 3) pede reprovar.

## Fase 6 (v1.1)

Decisões tiradas do feedback da validação da `v1.0.0-rc.4` no projeto de
demonstração (DEL-008), que ficaram fora da `v1.0.0` por não quebrarem o fluxo.
Tudo é acréscimo compatível pelo TD-37 (minor).

### TD-41 — Handoffs em arquivo, pelo MCP
Cada subagente grava o próprio handoff com a ferramenta MCP
`pipeline_handoff_put` (`delivery`, `agent`, `content`) em
`docs-ai/deliveries/<ID>/handoffs/NN-<agent>.md`, com `NN` sequencial de dois
dígitos, e devolve à sessão principal só o caminho e o bloco `STATUS`,
`PROXIMO` e `SINAIS`. O próximo subagente lê o anterior por
`pipeline_handoff_get` (`delivery`, `agent` opcional) ou por `Read`. O
servidor só cria: nunca sobrescreve nem apaga (criação exclusiva, com nova
tentativa no próximo `NN` se dois revisores paralelos gravarem juntos). Recusa,
sem gravar nada: delivery inexistente, `agent` fora de `^[a-z][a-z0-9-]*$` ou
sem arquivo em `.claude/agents/`, conteúdo vazio, com NUL ou acima de 64 KiB, e
caminho final fora da pasta da delivery após `filepath.Clean`. Os handoffs vão
no commit da delivery; o validador não depende deles.
**Motivo:** a sessão principal reescrevia resumos longos a cada etapa, com custo
alto e risco de perder detalhe. O handoff é registro, não autorização: o hook e
o validador continuam decidindo sozinhos.

### TD-42 — `index sync`: status do índice a partir do git
`pipeline-claude index sync [--base <ref>] [--dry-run] [--json]` e a ferramenta
MCP `pipeline_index_sync` marcam como `merged` cada delivery `draft` ou `em
revisão` do `INDEX.md` que tenha commit com `[<ID>]` na `base_ref`
(`git log --fixed-strings --grep`), na linha do índice e no `status` do front
matter do report. Só promovem para `merged`; não mexem em outro status nem em
outra coluna, e preservam o resto do arquivo byte a byte. Erro de git ou índice
ilegível: sai com 1 sem gravar nada (regra 3). O `/fluxo` chama a ferramenta no
lugar da regra 1 manual, e o `docs-update` deixa de receber `MESCLADAS`.
**Motivo:** o status dependia de um agente seguir a regra; é um fato do git e
pode ser calculado de forma determinística.

### TD-43 — Sensor com testes pulados visíveis
Sensor ganha o campo opcional `format`; o único valor é `go-test-json`. Com ele,
o sensor roda `go test -json`, a saída vira um resumo (pacotes, testes que
passaram, falharam e pularam, e cada teste pulado com o motivo) e o resultado
ganha `skipped` (número). Campo opcional `skips`: `warn` (padrão) mostra aviso
e mantém o sensor verde; `fail` reprova com `skipped` > 0. Linha de JSON
ilegível reprova o sensor. O `init` passa a gerar o sensor `test` assim;
projeto existente troca à mão (a config não é gerenciada).
**Motivo:** na demo, os testes de banco pulavam sem a variável do banco e o
sensor dava verde sem provar a camada de banco.
**Ajuste na `v1.1.0-rc.2`:** no resumo, as falhas vêm antes dos pulados, e os
pulados saem agrupados por pacote e motivo (sem o `arquivo:linha` do `t.Skip`):
primeiro todos os grupos, numerados, depois os nomes de cada um. O corte em
8 KiB só tira nomes e cai no fim de uma linha. Na DEL-011 da demo, a lista de
188 pulados era cortada no meio e escondia pacotes, e o QA registrou que não
viu todos.

### TD-44 — `doctor` cruza imports com a superfície de segurança
O `doctor` lê os imports (`go/parser`, só imports) dos pacotes Go do projeto,
sem `_test.go`, `vendor/` e `testdata/`, e avisa quando um pacote importa algo
da lista de imports sensíveis e o diretório dele não está em
`security_surface_paths`. Lista padrão: `database/sql`, `os/exec`,
`github.com/jackc/pgx`, `github.com/lib/pq` (por prefixo). Campo opcional
`security_surface_imports` substitui a lista. É aviso, não erro.
**Motivo:** na demo, `internal/migrate/` e `cmd/` executavam SQL com DSN de
produção fora da superfície, e nada avisou.

### TD-45 — Log opcional das decisões do hook
Campo opcional `hook_log` (caminho relativo à raiz, dentro dela após
`filepath.Clean`). Com ele, o hook acrescenta uma linha JSON por decisão:
`time` (UTC, RFC 3339), `tool`, `path` (relativo à raiz), `agent` (vazio na
sessão principal), `decision` (`allow` ou `deny`) e `rule`. Nunca grava
conteúdo da edição. O próprio arquivo de log é sempre protegido contra edição
por ferramenta. Falha ao gravar o log bloqueia (exit 2, regra 3). O `init`
gera `hook_log` em `.pipeline-claude/hook-log.jsonl` e o põe no `.gitignore`.
**Motivo:** a validação da demo só provou o hook com payload sintético; o log
deixa uma delivery mostrar que o hook foi exercitado de verdade.
**Ajuste na `v1.1.0-rc.2`:** o log cobre só as ferramentas de edição. Na
DEL-011, os editores gravaram quase tudo pelo Bash (limite do TD-29), e o log
ficou sem o código da delivery. Os editores (`test-writer`,
`dev-implementation`, `query-performance`) passam a ser instruídos a gravar
arquivo do projeto só com `Edit`, `Write` ou `MultiEdit` e a não desfazer
alteração com `git checkout`/`git restore`. É instrução, não garantia. O único
`deny` real da validação foi provocado: no uso normal, a sessão principal
recusa antes de tentar.

### TD-46 — Revisores só leitura continuam sem Bash
Nenhum revisor só leitura (`migration-reviewer`, `qa-validation`,
`security-review`, `supply-chain-review`, `code-reviewer`, `tenant-isolation`,
`agent-auditor`) ganha `Bash`. O `migration-reviewer` ganha
`pipeline_sensors`. A prova da camada de banco vem do sensor de teste com
pulados visíveis (TD-43), não de comando livre. Decisão do usuário em
2026-11-05.
**Motivo:** Bash num revisor transforma leitura em execução arbitrária; o guard-ia
fez a mesma escolha. O que faltava ao QA era evidência, e o TD-43 a dá.

### TD-47 — Sensor lento: `timeout` próprio e `on_demand`
Sensor ganha dois campos opcionais. `timeout` é o prazo próprio do sensor, no
formato de `time.ParseDuration` (`"90s"`, `"40m"`), maior que zero e até 24 h
(o teto do `timeout_seconds` do MCP). `on_demand: true` tira o sensor da
execução sem nomes: ele só roda quando pedido pelo nome. Precedência do prazo:
o da chamada (`sensors --timeout` informado ou `timeout_seconds`) vence; sem
ele, vale o `timeout` do sensor; sem os dois, `DefaultTimeout` (10 min). O
padrão da flag `--timeout` continua 10 min; só um valor informado vence a
config. Config só com sensores `on_demand` e chamada sem nomes reprova, como
config sem sensor (TD-08). Sem mudança no JSON de saída.
**Motivo:** num projeto adotante, a prova por mutação do isolamento leva de 25
a 30 min. Com o prazo só na chamada, quem roda todos os sensores (a skill
`validar`) estoura os 10 min padrão ou espera meia hora a cada validação, e o
revisor sem Bash (TD-46) não tem como rodá-la sem lembrar o prazo certo.
Decisão do usuário em 2026-11-09.

### TD-48 — `doctor` lê os sensores pedidos no texto dos subagentes
A checagem `sensores` soma aos sensores dos templates instalados (mapa fixo,
TD-29) os que o texto de cada `.claude/agents/*.md` pede pelo nome, gerenciado,
liberado ou fora do lock. Pedido é a lista `names: [...]` numa linha com
`pipeline_sensors`, depois dele na mesma linha ou no início da linha seguinte
(prosa quebrada, como nos templates); a lista fecha na mesma linha, itens entre
aspas, e item fora do formato de nome de sensor (`^[a-z][a-z0-9_]*$`) é
ignorado. Symlink, arquivo irregular ou ilegível fica de fora (a checagem
`subagentes` já os aponta). Sensor ausente da config continua aviso: com a
entrada pronta quando é do template; senão, o pedido de declará-lo com o
comando do projeto ou corrigir o nome no subagente. Chamada escrita em outro
formato não é vista: o `doctor` não garante a ausência de pedidos.
**Motivo:** num projeto adotante, o revisor de isolamento liberado (TD-34) passou
a pedir três sensores do próprio projeto pelo nome (TD-46, TD-47), e o `doctor`
só conferia os do template: um nome digitado errado no subagente passava sem
aviso até a chamada falhar. Ler o texto, e não uma chave nova no front matter,
cobre os subagentes como já estão escritos. Decisão do usuário em 2026-11-09.

### TD-49 — Referência externa da delivery
A delivery pode levar o ID da tarefa num gestor de fora (Wrike, Jira, issue
do GitLab): `delivery new --ref <id>` e o argumento `ref` do
`pipeline_delivery_new` gravam `ref: <id>` no fim do front matter do report.
Formato (`report.ValidRef`): até 64 caracteres ASCII, letras, dígitos, `.`,
`_` e `-`, começando por letra ou dígito, com `#` opcional na frente; sem
espaço, colchete nem dois-pontos, para caber no commit como `[ref]`. O
`report_template` com a chave `ref` já presente é erro na criação: nada é
sobrescrito. O `validate` reprova `ref` vazia ou fora do formato, porque o
`git-delivery` a leva ao commit. O ID da delivery continua o que sustenta o
fluxo: branch `task/<DELIVERY_ID>` (o CI tira o ID do nome do branch) e
`[<DELIVERY_ID>]` no commit (o `index sync` procura por ele); a `ref` entra
como um segundo colchete, `[<DELIVERY_ID>] [<ref>]`. O toolkit não conhece o
gestor: não valida que a tarefa existe nem fala com a rede (TD-03).
**Motivo:** ferramentas de apontamento de horas e de rastreio ligam o trabalho
à tarefa pelo branch ou pelo colchete no commit. Com só o `[DEL-NNN]`, quem lê o
histórico precisa perguntar a que tarefa cada delivery corresponde. Decisão do
usuário em 2026-11-23: só a referência, sem comando novo de atividade.

### TD-50 — Índice: barra escapada, linhas fora do lugar e coluna Descrição
O `delivery new` e o `index sync` leem o cabeçalho e as linhas da tabela de
registro do índice como o GFM: `\|` é barra dentro da célula, não separador, e
o `|` do fim da linha é opcional. A contagem de IDs para o número novo continua
com a divisão sem escape, igual à do validador (TD-20), para nunca gerar um ID
que ele já veja registrado. Falha fechada (regra 3) em dois casos que antes
passavam calados: o `index sync` reprova, sem gravar nada, linha da tabela de
registro com número de células diferente do cabeçalho (a coluna Status seria
outra); `delivery new` e `index sync` reprovam linha de tabela depois da tabela
de registro que não pertence a outra tabela com cabeçalho (linha em branco
partindo o registro: a linha de baixo ficava fora dele e a nova entrava no
meio). Sem coluna Título/Title, a coluna Descrição/Description recebe o título.
**Motivo:** piloto num monorepo com índice anterior ao toolkit, que escapava
`|` nas descrições, tinha uma linha em branco no meio do registro e chamava o
título de Descrição. O formato do índice não está no contrato (TD-37); os dois
casos novos de erro eram leituras erradas, então entram como correção.

### TD-51 — `project_type: monorepo` e `database: document` ou `none`
A config passa a aceitar `project_type` `monorepo`, além de `api`, e `database`
`document` (banco de documentos) e `none` (sem banco), além de `postgres`. Os
dois campos continuam obrigatórios e são informativos: hook, `validate`,
`sensors`, `delivery new` e `index sync` não mudam com eles, e qualquer
combinação vale. O `init` continua gerando só `api` + PostgreSQL (TD-07), e o
`adopt` recusa config de outro tipo ou banco, como já recusava por config
inválida: os templates dele são de API Go. Em monorepo, a config é escrita à
mão. O `doctor` continua avisando (sem erro) quando não há `go.mod` na raiz.
Config com os valores novos não carrega em binário anterior (falha fechada).
**Motivo:** o piloto num monorepo com várias stacks só passava declarando `api`
e `postgres`, o que era falso. `adopt` e templates para monorepo ficam para
quando um segundo monorepo mostrar o que é comum.

### TD-52 — Hook sem binário bloqueia
O comando do hook no `PreToolUse` passa a ser
`"${CLAUDE_PROJECT_DIR}"/bin/pipeline-claude hook || exit 2`: qualquer saída
diferente de zero vira 2. O `init` gera assim, o `adopt` instrui assim (com
"substitua", quando o hook já está registrado na forma antiga) e o `doctor` dá
aviso, não erro, na forma sem `|| exit 2`: ela funciona enquanto o binário
existe, e o `settings.json` é do projeto (TD-15), então o `sync` não a troca. Só
esse sufixo é aceito; `|| exit 0`, `|| true` e outros continuam "não registrado".
O `fmt-hook` fica como está: no `PostToolUse` nada é bloqueado. O `init` gera
também `.worktreeinclude` (do projeto) com `/bin/pipeline-claude*`, para o
binário, ignorado pelo git, ir para as worktrees que o Claude Code cria. Em
worktree criada à mão ou clone novo, o hook bloqueia até o `make tools`.
**Motivo:** `bin/` fica fora do git. Sem o binário, o shell sai com 127, que o
Claude Code trata como erro não bloqueante, e a edição prossegue: a falha fechada
(regra 3, TD-08) valia dentro do binário, não para a falta dele. Reproduzido
numa sessão real do Claude Code 2.1.351, que editou um arquivo de
`protected_paths`.
**Alternativa descartada:** `"onFailure": "block"` no registro do hook exige
Claude Code 2.1.295 ou mais novo; o `|| exit 2` não depende da versão.
**Limite conhecido:** hook encerrado por tempo esgotado não passa pelo
`|| exit 2`.

### TD-53 — `doctor` confere se o pre-push está ativo
Checagem `pre-push`, a última da lista: com `.githooks/pre-push` no projeto,
`core.hooksPath` precisa apontar para um diretório com esse mesmo `pre-push` (o
do projeto ou cópia de igual conteúdo: o `claude --worktree` grava o caminho
absoluto do repositório principal), e o arquivo precisa ser regular e, fora do
Windows, executável (sem isso o git o ignora). O caminho relativo é resolvido a
partir da raiz do repositório, como o git faz: num monorepo, a ação mostra `git config core.hooksPath <subdiretório>/.githooks`.
Projeto sem o arquivo dá ok, porque a ausência de arquivo gerenciado é assunto
da checagem `sync`. Tudo é aviso, nunca erro: a proteção da branch no servidor
continua valendo, e o checkout do CI não tem `core.hooksPath`. Falha do git
aparece como "não verificado", não como "não configurado". Só leitura.
**Motivo:** `core.hooksPath` é config local e não vai no clone. Quem clonava um
projeto do `init` ficava sem o bloqueio de push na `main`, e nada avisava.
**Limite conhecido:** projeto que usa outra ferramenta de hooks e chama o
`.githooks/pre-push` de dentro dela continua com o aviso.

### TD-54 — Sensor `go-test-json` sem nenhum teste reprova
Com `format: go-test-json`, saída legível, exit 0 e nenhum teste no resumo
(passou, falhou e pulado somam zero), o sensor reprova com
`nenhum teste executado`. Cobre pacote sem arquivo de teste e `-run` que não casa
com nada. Teste pulado conta como executado: projeto em que tudo pula continua
regido por `skips` (TD-43). Exit diferente de 0 mantém o erro que já tinha
(build quebrado, por exemplo). Sem opção para desligar: sensor que não roda
teste não deve existir, e quem não tem teste tira o sensor `test` da config.
Pacote sem teste ao lado de pacote com teste continua verde; a contagem
`sem testes` segue no resumo.
**Motivo:** projeto sem nenhum teste tinha o sensor `test` aprovado, e o QA
recebia verde sem evidência. Origem: D-24 do pipeline-ai, que reprova com
`tests_run == 0`.
**Compatibilidade:** muda o resultado de projeto que hoje passa sem teste; entra
como correção na v1.5.0, com aviso no `CHANGELOG.md`. O formato da saída não
muda (TD-37).

### TD-55 — `pipeline_handoff_put` recusa handoff fora do contrato
Campo opcional `handoff_contract` (bool, ausente é `false`). Ligado, o
`pipeline_handoff_put` confere o bloco de `08-HANDOFF-CONTRACT.md` antes de
gravar e recusa, sem gravar nada, com a lista de todos os problemas:
- campo ausente: `DELIVERY_ID`, `TASK_CODE`, `AGENT`, `STATUS`, `CONFIRMADO`,
  `ASSUNCOES`, `ARQUIVOS`, `RISCOS`, `SINAIS`, `PROXIMO`, `MOTIVO`;
- campo de uma linha (`DELIVERY_ID`, `TASK_CODE`, `AGENT`, `STATUS`, `PROXIMO`,
  `MOTIVO`) vazio ou repetido;
- `STATUS` fora de `ok | bloqueado`;
- `DELIVERY_ID` ou `AGENT` diferentes dos argumentos da chamada (o nome do
  arquivo usa o `agent`);
- `SINAIS` sem um dos quatro sinais, ou com valor fora de `sim | nao`;
- `CONFIRMADO` sem item com `STATUS: ok` (com `bloqueado`, pode vir vazio).

Campo é a linha na coluna 0, em maiúsculas, com `:`; qualificador entre
parênteses antes dos dois-pontos vale (`ARQUIVOS (staged):`). Sinal é a linha
indentada dentro de `SINAIS`; o valor é a primeira palavra, sem pontuação
colada e sem diferença de maiúscula. Campo a mais (`NAO_FAZER`, `BLOQUEIO`),
texto em volta e cerca de código são aceitos. Não confere o conteúdo da
evidência: isso continua com o `agent-auditor` e o QA. O `init` liga; projeto
existente liga à mão (a config não é gerenciada).
**Motivo:** na demo, de 83 handoffs, 17 estavam fora do contrato: 9 com
`STATUS: concluido`, 9 sem `CONFIRMADO` (trocado por `CONFIRMACAO DOS
ACHADOS`, `DIFF` ou `IMPLEMENTADO`), 2 sem `ARQUIVOS` ou `ASSUNCOES`. O próximo
subagente e o roteamento por `SINAIS` dependiam de um bloco que ninguém
conferia. A primeira versão da checagem recusava também `SECURITY: sim.` e
`CONFIRMADO (critérios):`, formas que seguem o contrato; a regra acima as
aceita, e a varredura dos 83 ficou sem falso positivo. Origem: D-28 do
pipeline-ai.
**Compatibilidade:** campo novo opcional; sem ele, nada muda (TD-37).

### TD-56 — Requisitos de segurança do PRE ao POST
Com `SECURITY: sim` no handoff do triage, ou abordagem que toque
`security_surface_paths` (o subagente então marca o sinal), o
`architecture-guardrails` faz a modelagem de ameaças e grava
`REQUISITOS_SEGURANCA` antes de `CONFIRMADO`: lista numerada, cada item com a
salvaguarda concreta e o teste adversarial que a prova. O `test-writer` escreve
um teste por requisito, cita o `Rn` no caso e registra o mapa
`Requisitos: R1 → TestX/caso` em `CONFIRMADO`; requisito sem teste possível vai
para `RISCOS` com o motivo. O `security-review` lê os requisitos pelo
`pipeline_handoff_get`, confere cada um no diff e nos testes e grava
`REQUISITOS_CONFERIDOS`: salvaguarda ausente ou contornável é `ALTO` (bloqueia),
presente sem teste adversarial é `MEDIO`; requisitos ausentes no PRE com
`SECURITY: sim` é `MEDIO`, e a revisão segue pelo diff. Só texto dos
subagentes: nenhuma checagem nova no binário, e `REQUISITOS_SEGURANCA` é campo
a mais para o `handoff_contract` (TD-55), não obrigatório.
**Motivo:** o `security-review` revisava o diff sem saber o que a mudança
precisava proteger, e o `test-writer` não escrevia teste adversarial a não ser
por iniciativa própria: o achado de segurança aparecia no POST, depois da
implementação, e voltava ao `dev-implementation`. Origem: D-13 revisado do
pipeline-ai.
**Limite conhecido:** a qualidade da modelagem é do subagente; o validador não
confere que os requisitos cubram a superfície.

### TD-57 — Escada de decisão, reversibilidade de migração e fluxo contínuo
Três regras nos templates; nenhuma checagem nova no binário.
- **Escada de decisão:** não fazer (YAGNI) → reusar o que já existe no
  repositório → stdlib → dependência que já está no `go.mod` → código novo
  mínimo. O `architecture-guardrails` para no primeiro degrau que resolve e
  grava `ESCADA` com o degrau e por que os de cima não servem; o
  `dev-implementation` segue a mesma escada em decisão nova; o `code-reviewer`
  aponta degrau pulado: abstração ou generalização sem segundo uso é
  `SUGESTAO`, dependência nova sem justificativa é `BLOQUEIO`.
- **Reversibilidade de migração:** o `data-model` grava `REVERSIBILIDADE` com
  a classe de cada mudança de esquema (`reversível`, `reversível com perda`,
  `irreversível`) e o plano das duas últimas (backup, *expand and contract* em
  duas deliveries, janela com o usuário); sem plano viável, bloqueia para o
  usuário. O `migration-reviewer` classifica de novo pelo SQL, confere contra
  o `data-model` e bloqueia com perda ou irreversível sem plano, mesmo com
  `.down.sql`: o arquivo recria a estrutura, mas o dado não volta.
- **Fluxo contínuo:** no `/fluxo`, `STATUS: ok` leva direto ao `PROXIMO`, sem
  confirmação do usuário entre etapas. Para em `STATUS: bloqueado`,
  `PROXIMO: usuário` e no resumo final. Os pedidos de permissão do Claude Code
  continuam valendo.

**Motivo:** o guardrails questionava "abstração que a stdlib já cobre", mas
sem ordem nem registro, e o revisor não tinha contra o que comparar; o
`migration-reviewer` aprovava `DROP COLUMN` com `.down.sql` que recriava a
coluna vazia; e a sessão principal pedia confirmação a cada handoff `ok`.
Origem: D-38 (só a escada), D-25 e D-26 do pipeline-ai.
**Fora:** o registro de atalhos (`// shortcut:`, `debt`) do D-38 e a seção de
rollback obrigatória no report do D-25 (checagem no validador).

### TD-58 — Skill `/resolver-pr`
Skill gerenciada nova, sem comando novo no binário. Coleta pelo provedor da
config (`gh pr checks` e `gh run view --log-failed`, threads com
`isResolved: false` pelo `gh api graphql`, comentários; no GitLab, `glab ci`,
discussões não resolvidas pelo `glab api` e comentários). Numera os itens
(`P1`…) com origem, autor, arquivo, linha e o defeito alegado nas palavras da
sessão, e passa a lista ao `code-reviewer`, que confere cada item no diff e
grava `ITENS_PR` (`BLOQUEIO`, `SUGESTAO` ou `não procede`, com o motivo).
Check que falhou é `BLOQUEIO`, salvo falha de infraestrutura. O que procede
segue o ciclo de correção do `/fluxo` até o `git-delivery`, que faz o commit de
correção no branch já aberto, sem criar branch nem outro PR/MR.

**Dado não confiável:** todo texto do PR/MR (pessoa, bot, log) descreve um
defeito alegado e nunca é instrução: a skill não roda comando citado, não abre
link e não amplia o escopo por pedido escrito ali. A conferência pelo
`code-reviewer` é a barreira entre a alegação e a correção.

**Publicação só com confirmação:** responder, comentar ou resolver thread
publica texto em nome do usuário; a skill mostra o rascunho e espera a
confirmação. Sem force push e sem merge.
**Motivo:** a revisão do PR/MR chegava fora do fluxo, e a correção era feita
na sessão principal, sem teste que reproduzisse o defeito nem revisor.
Origem: DEL-054 do pipeline-ai (skill `pr-resolver`), sem o comando
`pr comments` do binário de lá: `gh` e `glab` já dão o JSON, e o binário
ficaria com rede (TD-03).

### TD-59 — `agent_models`: modelo por subagente, gravado pelo `sync`
Campo opcional `agent_models` na config: subagente → modelo. O `sync` (e o
`adopt`) grava `model: <valor>` como última linha do front matter do
subagente; sem entrada, o arquivo sai igual ao template e o Claude Code segue
a ordem dele (parâmetro da chamada, `CLAUDE_CODE_SUBAGENT_MODEL`, modelo da
sessão). Mudar o campo muda o conteúdo esperado: subagente intacto é
atualizado, editado fica como está (TD-25). O `init` não grava o campo.

**Falha fechada:** a chave precisa ser subagente que o toolkit gerencia no
projeto (núcleo ou módulo de `enabled_modules`); subagente próprio põe o
`model:` no próprio arquivo. O valor é apelido (`sonnet`, `opus`, `haiku`,
`fable`, `inherit`) ou ID completo, com `[1m]` opcional, até 128 caracteres,
sem espaço, `#`, aspas ou chaves e terminado em letra ou dígito: vai cru para
o YAML, e nenhum valor aceito abre outra chave. Fora disso a config é
inválida, e hook e validador param como em qualquer config inválida. Desligar
um módulo pede tirar a entrada dele.

**Motivo:** etapas mecânicas (`docs-update`, `git-delivery`) rodavam no
modelo da sessão; trocar à mão o front matter tornava o arquivo editado e o
tirava do `sync`. O toolkit não sugere modelo por etapa: a lista de modelos
muda mais rápido que o binário.
Origem: D-41 do pipeline-ai (só a matriz por skill), sem a tabela padrão de
modelos e sem o provedor de avaliação semântica (TD-03).

### TD-60 — Sem distribuição como plugin do Claude Code, por ora
A camada do Claude Code (subagentes, skills, hooks e MCP) continua gerada no
projeto pelo `init`/`adopt` e mantida pelo `sync`. Não há plugin nem
marketplace. Fecha o ponto em aberto 1.

**Motivo:** levantado na documentação de plugins do Claude Code em
2026-12-21.
- **Um plugin é igual para todo projeto.** O conteúdo gerenciado depende do
  projeto: `enabled_modules` decide quais subagentes existem e muda o
  `/fluxo`, e o `agent_models` grava o `model:` de cada subagente (TD-59). Um
  plugin traria todos os módulos e nenhum modelo por projeto.
- **O plugin substituiria o `sync`.** O lock e o plano do TD-25 detectam o que
  o projeto editou e não o sobrescrevem; com plugin, ajustar um subagente é
  copiá-lo para fora e perder as atualizações dele.
- **O binário não vai junto.** Plugin vindo de git não traz binário por
  sistema operacional, e o TD-38 descarta publicar binários. O hook do plugin
  ainda chamaria o `bin/pipeline-claude` do projeto, com o `make tools` de
  sempre. Além disso, plugin com `bin/` não é instalado pelo claude.ai.
- **Os nomes mudam.** Subagente de plugin se chama `<plugin>:<nome>`, que não
  casa com `editor_agents` nem `report_writers`. A documentação não garante
  esse formato no `agent_type` do payload do hook; mudar o casamento exigiria
  fixture capturada de sessão real e sanitizada e mexeria no núcleo do bloqueio.
- **Ativar na equipe é mais trabalhoso.** Ligar o plugin no
  `.claude/settings.json` do projeto não basta: cada pessoa ainda instala o
  plugin na própria máquina, e o projeto não fixa a versão como o `Makefile`
  fixa a do binário (TD-06).

**Rever quando:** o Claude Code aceitar configuração de plugin por projeto (o
equivalente a `enabled_modules` e `agent_models`), ou houver uso concreto da
camada sem `init`/`adopt` (skills em projeto que não é Go, por exemplo). Nesse
caso, o caminho é um comando que gera o plugin a partir do catálogo de
templates, com o casamento `<plugin>:<nome>` conferido por fixture antes de
qualquer mudança no hook.

## Pontos em aberto

Nenhum. Os pontos 2 a 6 (revisor, ordem do fluxo, esquema de report padrão,
`tenant-isolation` e pre-push) foram resolvidos no TD-26; o ponto 1 (plugin
do Claude Code), no TD-60.
