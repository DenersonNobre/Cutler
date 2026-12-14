# EPIC-07 — Pack Base do Oráculo e Acúmulo Contínuo

Status: Planejado | Dependências: EPIC-06 | Prioridade: alta

## Objetivo

Entregar já na v1 do Cutler a inteligência transversal acumulada pelo Oráculo (sanitizada e validada por `PackManifest` / `CheckPublicManifest`) e habilitar o registro contínuo de novos aprendizados.

## Casos de uso

### UC-07.01 — Curar e empacotar o Pack Base do Oráculo
Como mantenedor, quero extrair e sanitizar os aprendizados transversais do Oráculo (`global_learnings.md`, `topics/*`, `architecture-guidelines.md`) para incluí-los como pack base da v1 do Cutler.

**Status:** Concluído (2026-12-13) — pack base inicial criado em `cutler/packs/base/` (`pack.json`, `architecture-guidelines.md`, `global-learnings.md`) e validado por `TestOracleBasePackIsValidAndClean` (`ValidatePackManifest` + `ScanContent` sem achados).

Aceite: conteúdo sem PII, segredos ou paths locais privados; aprovado por `CheckPublicManifest` e `ValidatePackManifest`; consultável via `cutler-search` e `cutler-mcp`.

### UC-07.02 — Registrar novos aprendizados continuamente
Como usuário ou agente, quero registrar novos aprendizados técnicos estruturados no Cutler para que fiquem imediatamente disponíveis nas próximas consultas.

**Status:** Concluído (2026-12-13) — CLI `cutler/cmd/cutler-learn` implementado com flags `-file`, `-scope`, `-title`, `-lesson`, `-origin` e `-json`; grava entradas determinísticas em Markdown sem sobrescrever histórico e validado por `go test -v ./cmd/cutler-learn` (`PASS`).

Aceite: comando/tool (`cutler-learn` ou subcomando) grava aprendizado com origem, data e escopo em formato determinístico, sem sobrescrever histórico e imediatamente indexável por `cutler-search`.

## Critério de saída

Pack base do Oráculo incluído na distribuição v1 com zero achados no scanner público e fluxo de acúmulo contínuo validado ponta a ponta.
