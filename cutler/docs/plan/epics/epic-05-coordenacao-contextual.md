# EPIC-05 — Coordenação contextual de trabalho

Status: em andamento | Dependências: EPIC-04 | Prioridade: média

## Objetivo

Usar a inteligência do projeto para coordenar tarefas e agentes, sem reduzir Cutler a uma esteira genérica.

## Casos de uso

### UC-05.01 — Preparar tarefa com contexto do projeto
Como pessoa desenvolvedora, quero que Cutler associe decisões e regras relevantes a uma fatia antes de delegá-la.

Status: implementado (modelo de domínio inicial).

Aceite: referências acompanham a tarefa; lacunas ficam visíveis para agente e usuário. `WorkSlice` valida objetivo, limites e aceite; mantém referências de contexto e lacunas. `ProposeWork` consolida a fatia, os conflitos de claim e os resultados explícitos dos gates em uma proposta `proposed`, `blocked` ou `ready`.

### UC-05.02 — Evitar conflito de arquivos
Como agente, quero reservar arquivos durante execução coordenada.

Aceite: conflito de claim é negado deterministicamente e não sobrescreve ownership ativo.

Status: implementado (registry em memória).

`ClaimRegistry` valida claims, rejeita sobreposição entre owners com `ErrClaimConflict` sem alterar claims ativos, libera por owner e retorna cópias defensivas nas consultas. Claims não persistem após o processo.

### UC-05.03 — Verificar conclusão e handoff
Como responsável, quero receber resultado com evidências, pendências e próximo passo.

Aceite: gate não executado/falho não aparece como sucesso; handoff não contém credenciais.

Status: implementado. `BuildHandoff` exige owners, bloqueia propostas bloqueadas e gates falhos/não executados, e copia objetivo, referências de contexto, lacunas e resultados dos gates sem compartilhar slices mutáveis.

## Critério de saída

Fluxo de coordenação usa conhecimento rastreável e pode ser desligado sem remover a consulta básica.
