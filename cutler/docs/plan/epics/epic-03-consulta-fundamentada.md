# EPIC-03 — Consulta e respostas fundamentadas

Status: UC-03.01 implementado; aguardando revisão/integração | Dependências: EPIC-02 | Prioridade: alta

## Objetivo

Responder perguntas de agentes usando fontes relevantes e declarar limites do que é conhecido.

## Casos de uso

### UC-03.01 — Recuperar evidências relevantes
Como agente, quero localizar fontes ligadas à pergunta para fundamentar uma resposta.

Aceite: referências são navegáveis; busca lexical/estruturada é comparada contra o dataset de EPIC-01.

Implementação: `internal/query` filtra itens pelo projeto, seleciona correspondências lexicais normalizadas e separa evidências confirmadas, inferidas, conflitantes e desatualizadas. Perguntas vazias retornam erro tipado e lacunas sem conteúdo inventado. UC implementado; revisão e integração pendentes.

### UC-03.02 — Responder ou declarar lacuna
Como usuário, quero receber resposta sustentada ou uma declaração clara de insuficiência.

Aceite: resposta distingue fato/inferência; evidência insuficiente não é preenchida com conteúdo inventado.

Implementação: `FormatResponse` apresenta afirmações confirmadas e inferidas com referências `path:start_line-end_line`, declara insuficiência para lacunas, classifica confiança como alta/média/baixa e expõe avisos para conflitos e itens desatualizados. UC implementado; revisão e integração pendentes.

### UC-03.03 — Expor conflitos e atualidade
Como agente, quero receber avisos sobre fontes conflitantes ou desatualizadas antes de usar a resposta.

Aceite: conflito/lacuna aparece na resposta e afeta o estado de confiança qualitativo.

## Critério de saída

Consultas avaliadas com perguntas reais, referências corretas e comportamento de abstenção observável.
