# Plano — v1.4: uso em monorepo com config manual

Origem: piloto do toolkit num monorepo com várias stacks, sem `go.mod` na raiz,
com `.pipeline-claude.json` escrito à mão na `v1.3.0` e sem `adopt`. Entra só o
que o piloto provou necessário. Tudo é compatível com o contrato (TD-37).

## Fatias

| Tarefa | Conteúdo | Decisão |
|---|---|---|
| TASK-078 | Índice: `\|` escapado, linha fora do lugar reprova, coluna Descrição como título | TD-50 |
| TASK-079 | `project_type: monorepo`; `database: document` e `none` | TD-51 |
| TASK-080 | `docs/ADOCAO.md`: seção de monorepo com config manual; CHANGELOG da `v1.4.0` e README | — |

Uma PR por fatia, em ordem, com teste antes do código e `make check` verde. O
estado de cada uma está nas PRs e no `CHANGELOG.md`.

## Publicação

Depois da TASK-080 mesclada: tag anotada `v1.4.0` na `main` e GitHub Release,
só com autorização do usuário.

## Fora do escopo

- `dirs` por sensor (rodar em subdiretório): só se o piloto pedir. Até lá, o
  sensor chama um alvo do `make` ou um script do projeto.
- `adopt` e `init` para monorepo, e templates neutros de stack: só com um
  segundo monorepo.
