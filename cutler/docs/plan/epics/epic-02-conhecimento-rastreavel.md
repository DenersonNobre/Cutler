# EPIC-02 — Fontes e conhecimento rastreável

Status: em implementação | Dependências: EPIC-01 | Prioridade: alta

## Objetivo

Representar fontes autorizadas e conhecimento de projeto com proveniência e atualidade.

## Casos de uso

### UC-02.01 — Registrar fontes autorizadas
Como mantenedor do projeto, quero selecionar arquivos/fontes para Cutler analisar sem varrer dados pessoais indiscriminadamente.

Status: implementado (aguardando integração) — `cutler/internal/source`

Aceite: fonte está dentro do escopo permitido; fonte fora do escopo ou inacessível é rejeitada com motivo.

### UC-02.02 — Extrair conhecimento com proveniência
Como agente, quero consultar itens derivados ligados a arquivos e trechos originais.

Aceite: item guarda origem, versão/hash e data de observação; falha de extração não cria fato confirmado.

### UC-02.03 — Detectar mudança e conflito
Como usuário, quero saber quando uma fonte mudou ou duas fontes discordam.

Aceite: itens afetados ficam desatualizados/conflitantes e não são apresentados como confirmação atual.

**Status:** Implementado na branch efêmera `feat/uc-02.03-staleness-conflicts`; aguardando revisão e integração.

### UC-02.04 — Interpretar política e estado Git
Como agente, quero que Cutler compare a política de versionamento declarada com branches/tags observados para recomendar o próximo passo sem impor um fluxo genérico.

Aceite: resposta cita a fonte normativa e o snapshot observado separadamente; divergência é apontada com evidência; ausência de política gera pergunta ou recomendação identificada como tal.

## Critério de saída

Modelo e persistência local de fontes e itens aprovados, com atualização/removal coerente.
