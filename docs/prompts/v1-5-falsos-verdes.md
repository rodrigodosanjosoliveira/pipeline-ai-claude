# Plano — v1.5: fechar falsos verdes (e v1.6: fluxo)

Origem: comparação com o pipeline-ai da `v0.5.0` (`0eac73a`, o commit portado)
até a `v0.15.0` (`aa2d01c`). Entra o que cobre uma lacuna reproduzida aqui e não
contraria decisão registrada. Tudo é compatível com o contrato (TD-37).

## v1.5.0 — fechar falsos verdes

| Tarefa | Conteúdo | Decisão | Origem no pipeline-ai |
|---|---|---|---|
| TASK-081 | Hook bloqueia quando o binário não existe (`\|\| exit 2`); `doctor` avisa na forma antiga; `.worktreeinclude` no `init` | TD-52 | nenhuma: achado na comparação |
| TASK-082 | `doctor` avisa quando `core.hooksPath` não aponta para `.githooks` (pre-push desligado) | TD-53 | DEL-066 |
| TASK-083 | Sensor `go-test-json` com zero testes executados reprova | TD-54 | D-24 |
| TASK-084 | `pipeline_handoff_put` recusa handoff fora do contrato (`STATUS` inválido, campo ausente); opcional na config, ligado pelo `init` | TD-55 | D-28 |

Evidência:

- **081:** sem o binário o hook saía com 127, e o Claude Code liberou a edição de
  um caminho protegido numa sessão real.
- **082:** com `core.hooksPath` removido, o `doctor` não dizia nada.
- **083:** projeto sem nenhum teste tinha o sensor `test` aprovado.
- **084:** no projeto de demonstração, de 83 handoffs, 9 usavam
  `STATUS: concluido` e 9 não tinham `CONFIRMADO`.

A 083 muda o resultado de projeto que hoje passa sem teste: entra como correção,
com aviso no `CHANGELOG.md`.

## v1.6.0 — fluxo (aprovação à parte, depois da v1.5.0 na demo)

| Tarefa | Conteúdo | Origem no pipeline-ai |
|---|---|---|
| TASK-085 | `REQUISITOS_SEGURANCA` no `architecture-guardrails`, testes adversariais no `test-writer`, conferência no `security-review` | D-13 revisado |
| TASK-086 | Escada de decisão contra excesso de engenharia, reversibilidade de migração, `/fluxo` sem confirmação entre etapas `ok` | D-38, D-25, D-26 |
| TASK-087 | Skill `/resolver-pr`: comentários e checks por `gh`/`glab`, tratados como dado não confiável, levados ao ciclo de correção | DEL-054 |
| TASK-088 | `agent_models` opcional na config: `model` por subagente, gravado pelo `sync` | D-41 |

## Regras

Uma PR por tarefa, em ordem, com teste antes do código e `make check` verde. O
estado de cada uma está nas PRs e no `CHANGELOG.md`. Cada versão é validada no
projeto de demonstração; tag e GitHub Release só com autorização do usuário.

## Fora do escopo

- **Contraria decisão:** delivery ativa que libera a sessão principal (TD-10);
  GoReleaser e binários (TD-38); avaliação semântica por provedor externo (rede
  no núcleo, TD-03).
- **Já existe:** `immutable_paths` (`no_agent_paths`), diff completo (TD-11),
  saída limitada, `--json`, govulncheck como sensor (TD-29).
- **Custo maior que o ganho:** fila de tarefas, triagem por palavra-chave,
  dashboard, métricas DORA, `schema`, `run`.
- **Evidência de teste no report:** a checagem de lá procura palavras como
  `PASS`, fácil de forjar; o CI gerado já roda os sensores de novo.
- **Sem demanda ainda:** registro de atalhos (`// shortcut:`), worktree por
  delivery, tipos `cli` e `desktop`. O plugin foi descartado por ora no TD-60:
  entre outros motivos, o `agent_type` dos subagentes dele é `plugin:nome`, que
  não casa com `editor_agents`.
