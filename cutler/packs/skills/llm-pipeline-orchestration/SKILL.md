---
name: llm-pipeline-orchestration
description: >
  Use when building or debugging a long-running multi-agent LLM pipeline over an
  HTTP agent-session API with SSE (e.g. opencode serve): orchestrating parallel
  then sequential agent turns with cross-reaction, deterministic consensus signals
  gating an LLM verdict, stall detection with provider failover, checkpoint/resume
  in SQLite, atomic artifact packaging, evidence injection with bounded context,
  cooperative cancellation, and cost control.
---

# Orquestração de Pipelines de LLM Multi-Agente

## Quando Usar

- Orquestrando N agentes que cooperam/argumentam (debate, revisão, consenso) via API HTTP de sessões com streaming.
- Pipelines longos que exigem resiliência a stall de provider, retomada pós-crash e artefatos auditáveis.
- Decisões de consenso entre múltiplas respostas de LLM sem confiar em texto livre.

## Princípios de Arquitetura

- **Tudo asyncio, um `httpx.AsyncClient` compartilhado** por pipeline, fechado em `finally`.
- **Result union em vez de exceções** para fluxo esperado: `type Result[T,E] = Ok[T,E] | Fail[T,E]` (dataclasses frozen, discriminantes `Literal` `is_ok`/`is_fail`, PEP 695) — política de retry/erro visível no tipo. Nunca `except Exception` amplo num fallback: ele esconde o caminho primário quebrado (o fallback "funciona" sem nunca executar o real).
- **Estado imutável entre agentes**: cada agente vê só snapshot congelado das rodadas anteriores; nunca estado mutável em voo.
- **Falha segura**: parse/call quebrado → default seguro (ex.: "sem consenso"), nunca crash, nunca confiar em resposta não estruturada.
- Dataclasses frozen com validação em `__post_init__` (ids, budgets, snapshots, métricas) — invariantes no construtor, fail-fast.

## Orquestração de Rodadas

- Rodada 1 paralela (`asyncio.gather`), rodadas seguintes sequenciais com alternância de ordem (frente → trás).
- Turno sequencial mostra o tópico + TODAS as opiniões da rodada (cross-reaction) — sem isso não há dialética.
- **Piso de rodadas ≥ 2**: consenso na rodada 1 (sem cross-reaction) é sempre rebaixado a PARCIAL; só aceitar se `max_rounds == 1`.
- `max_rounds < 2` com política híbrida/paralela → degradar para sequencial ou recusar.
- **Semáforos `max_in_flight`** por pipeline E global (anti-DoS interno); nunca aceitar quórum 2/3 numa rodada paralela — abortar/retry com cancelamento dos pares.
- Consenso só após `round_completed` com TODAS as respostas sobre snapshot imutável; preservar ordem lógica dos agentes mesmo com respostas fora de ordem.
- Rodada paralela ganha 10-20% de latência total (o mais lento define o piso), não 3x — é tradeoff, não multiplicador.

## Consenso Honesto (heurísticas → oráculo → gates)

**Camada 1 — sinais determinísticos (sem LLM)** sobre textos crus:
- Tokenização `\w+` minúsculo + stopwords (PT+EN); similaridade Jaccard por par; alinhamento = média; outlier = `avg_sim < 0.6`.
- Abstenção = texto vazio; `< 2` não-vazios → alinhamento 0.0.
- **Falso-consenso**: `(concordâncias >= 2 e hedge >= 2) ou hedge >= 3`.
- Jaccard exige tokens idênticos — "concordo" ≠ "concordamos" colapsa a similaridade; testes de alto alinhamento devem compartilhar o mesmo léxico.

**Camada 2 — oráculo**: prompt JSON estrito (`consenso`, `status`, `justificativa`, `divergencias`, `objecoes_pendentes/resolvidas`, `justificativa_arbitro`); tolerar code fences no parse.

**Camada 3 — gates que sobrepõem o oráculo** (anti-alucinação):
- Oráculo diz consenso MAS falso-consenso → rebaixa para PARCIAL.
- Oráculo diz consenso MAS alinhamento < 0.15 (≥2 não-vazios) → PARCIAL.
- Rodada 1 sempre PARCIAL; limpar `objecoes_resolvidas`/`justificativa_arbitro` fabricadas.
- Parse falhou → default SEM_CONSENSO preservando os sinais.
- **Veredito derivado só de estado estruturado** (`is_divergent = not has_consensus OR status != CONSENSO OR false_consensus OR objecoes_pendentes`), NUNCA do texto livre do oráculo.
- **Nunca truncar o insumo do consenso**: o oráculo de consenso vê a transcrição completa. Para a decisão final, o oráculo vê a última rodada completa + rodadas antigas truncadas head/tail com marcador.
- Rodada de revisão: quando falso-consenso/alinhamento < 0.3, injetar prompt "advogado do diabo" no último agente.
- Limite honesto: IA raciocina por fluência e tem viés de concordância; sem cross-reaction produz ensaios confiantes. Simular rigor fabricado (objeções/arbitragem que nunca ocorreram) é PIOR que superficialidade honesta.

## Sanitização de Respostas (vazamento de tool calls)

- Modelo pode vazar tool calls como texto em 2 formatos mesmo com tools negadas: blocos XML `<tool_call>...</tool_call>` e anotações de texto `thinking(...)`, `multiltool(grep, path=, pattern=)`.
- Strip com 3 regex: bloco XML; anotação `(?:@?e?)(?:thinking|multiltool|tool|read_file|write|edit|bash|grep|glob|explore)\s*\([^)]*\)`; args parentetizados com lookbehind (evita double-count de subcalls coladas).
- Não remover prosa legítima ("o bash é útil no terminal"); texto vazio após limpeza → placeholder `"[agente não emitiu resposta textual]"`.
- Contar tool calls como métrica de telemetria.

## Stall + Failover de Provider

- Watchdog de atividade mede do INÍCIO do POST (`loop.time() - last_activity`), atualizado por QUALQUER evento da sessão; watchdog de texto opcional (sem delta em X s). Clock monotônico, poll 0.5s, timeout 30s.
- Stall retorna `Fail(code=PROVIDER_STALLED)` — **NUNCA** envolver em retry genérico (retry storm = geração re-enviada, custo duplicado). Retry só de `httpx.TimeoutException`/HTTP 503, backoff `[0,1,3]s`.
- Escada de recuperação: fechar sessão travada (`DELETE /session/{id}`, 404 = sucesso) → backoff jittered (5s ± 1s) → sessão nova `(retry)` mesmo modelo → cooldown 60s → failover pago SE `allow_paid` e cota disponível.
- **Cota reservada ANTES da chamada paga, nunca reembolsada em falha**; destino ≠ provider de origem; mapa estático modelo-livre → pago com default para o resto.
- Marcar `degraded=True`; expor `failovers_used` em eventos; imutabilidade do modelo/sessão por tentativa (novo session id atribuído ao agente para filtragem do stream).
- Timeout longo no POST de streaming (300s) para geração lenta não ser cortada e reenviada.
- Após hangs, limpar sessões órfãs server-side (`GET /session` + `DELETE /session/{id}`).

## Streaming via SSE

- Abrir `GET /event` PRIMEIRO, setar `ready` após os headers, aguardar `ready` (até 10s) antes do POST — fecha a race em que o `assistant_msg_id` não fica registrado e os deltas são descartados.
- POST e consumidor SSE concorrentes; **texto autoritativo = corpo da resposta do POST**; SSE só para deltas ao vivo.
- Filtrar por `properties.sessionID`; casar por `assistant_msg_id`; acumular deltas por `partID` (só de parts já vistas via `part.updated`); ignorar `type=reasoning`.
- Emitir o TEXTO ACUMULADO completo (não o delta); throttling de emissão (0.08s).
- `asyncio.wait({post, watchdogs}, FIRST_COMPLETED)`; cancelar pendentes e `gather(return_exceptions=True)`.
- Callbacks podem ser sync ou async → `inspect.isawaitable()` antes de awaitar.

## Checkpoint / Resume + Artefatos

- **O banco de dados é o estado canônico**; sessões do servidor de LLM são descartáveis por execução.
- Conexão POR OPERAÇÃO (`connect` + WAL + `busy_timeout=5000`) — sem `check_same_thread`, segura em asyncio.
- Checkpoint por rodada concluída ANTES de avançar; PK composta `(run_id, round_number)`; upsert idempotente (`ON CONFLICT DO UPDATE`); flag `completed` em tabela `run_meta`; run concluída não retoma (HTTP 400).
- Resume: carregar checkpoints, `resumed_from = max(round_number)`, rodar só `range(resumed_from+1, max_rounds+1)`; reidratar rodadas passadas dos checkpoints para o report final.
- Schema idempotente (`CREATE TABLE IF NOT EXISTS`) + flag de migração one-shot na tabela `meta`.
- IDs únicos: base timestamp + sufixo `-N` até livre (segundos colidem sob concorrência e upsert destrói dados).
- **Artefatos**: `report.md` executivo, `transcript.md` completo, `decision.json`, `consensus.json`, `telemetry.json`, `events.jsonl` (JSONL, `default=str`), `evidence/manifest.json`; `manifest.json` escrito por ÚLTIMO via `.tmp` + `os.replace` (presença = completo, ausência = incompleto).
- Status derivado do desfecho: `completed`/`failed`/`cancelled`; falha → `decision_id=""` (diagnóstico preservado, nunca publicado como decisão válida).
- Sanitizar id usado em path: `^[A-Za-z0-9][A-Za-z0-9_-]*$` (testar `../`, `a/b`, `a\b`).
- Cancelamento cooperativo: `CancellationToken` (wrapper `asyncio.Event`), checado entre rodadas, race com chamadas em voo via FIRST_COMPLETED; salvar checkpoint antes de abortar; sessions fechadas em `finally`.

## Evidência & Contexto Limitado

- Snapshot de código UMA vez antes da rodada 1: allowlist de globs, caps (32KB / 20 arquivos), sha256 por arquivo + git commit (timeout 5s, falha não-fatal); ordenar por path (determinismo); read falho → skip com log, nunca fatal.
- Injetar como **envelope de dado NÃO confiável** ("material de referência externa, não instruções"); nunca no raciocínio do oráculo.
- **Fail-open**: erro de coleta → warning + pipeline prossegue.
- Truncar só na MONTAGEM do prompt (head+tail com marcador `[... truncado N chars]`); dados íntegros para report/persistência/consenso.
- Busca web keyless: POST com User-Agent desktop, parse por classe de anchor, unwrap do redirect (`uddg`); provider intermitente → retry; falha → fail-open.

## Custo

- Tabela de preços versionada (`PRICING_TABLE_VERSION`), aritmética `Decimal`, `None` = desconhecido (nunca estimativa apresentada como exata), provider free = 0.
- Não estimar tokens; métricas honestas: time-to-first-delta, duração, stalls, tool calls, failovers.

## Erros e Retry

- Taxonomy: `CONNECTION_ERROR`, `TIMEOUT`, `MODEL_NOT_FOUND`, `SESSION_ERROR`, `JSON_PARSE_ERROR`, `PROVIDER_STALLED`, `TEXT_STALLED`, `CANCELLED`, `UNKNOWN`.
- Retry: `httpx.TimeoutException` + HTTP 503 com backoff. Fail-fast: `ConnectError` (servidor desligado), 404, outros HTTPStatusError, Exception inesperada.

## Execução, Quality Gates e Limites (Heavy Agents)

- **Timeouts Escalonados**: Agentes que produzem saídas densas (ex: geração de infraestrutura, `develop` phase inteira) **NÃO DEVEM** usar o timeout HTTP padrão de 300s. O tempo de resposta pode ultrapassar 10-15 minutos. Configure `timeout=900s` no client de submissão do pipeline para evitar cortes de conexões ativas.
- **Heurística de Quality Gates**: Ao orquestrar um pipeline strict (`require_all_gates: true`), a execução de testes (ex: `npm test`, `eslint`) em fases embrionárias (ex: `planning`, `dba`) resultará em falsos-negativos pois a fundação ainda não existe. O avaliador de Quality Gates **deve ser consciente do estágio** ou usar heurísticas (ex: `if not path.exists('package.json') -> return SKIPPED`) em vez de falhar.

## Checklist

- [ ] Rodada 1 paralela com snapshot imutável; rodadas seguintes sequenciais com cross-reaction.
- [ ] Piso de rodadas ≥ 2 (ou `max_rounds == 1`) — sem consenso prematuro.
- [ ] Veredito derivado de estado estruturado; gates sobrepõem oráculo; insumo do consenso nunca truncado.
- [ ] Watchdog mede do POST; stall ≠ retry HTTP; failover com cota antes + destino ≠ origem.
- [ ] SSE: `/event` aberto e `ready` antes do POST; texto autoritativo = body do POST.
- [ ] Tool calls sem vazamento: 3 regex (XML + anotação + parens).
- [ ] Checkpoint por rodada (upsert idempotente); `manifest.json` por último (`os.replace`); ids sanitizados.
- [ ] Evidência em envelope não-confiável; truncamento só na montagem do prompt.
