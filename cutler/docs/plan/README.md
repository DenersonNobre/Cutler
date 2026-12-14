# Plano — Cutler

Status: proposta de produto para revisão. O objetivo é provar um servidor de inteligência de projeto que ajuda agentes a responder com contexto verificável. Stack, protocolo e retrieval continuam decisões da fundação.

## Épicos e dependências

| ID | Épico | Arquivo | Dependências | Prioridade |
|---|---|---|---|---|
| EPIC-00 | Fundação e decisões técnicas | [epic-00-fundacao.md](epics/epic-00-fundacao.md) | — | Crítica |
| EPIC-01 | Prova de valor: perguntas com evidência | [epic-01-prova-de-valor.md](epics/epic-01-prova-de-valor.md) | EPIC-00 | Crítica |
| EPIC-02 | Fontes e conhecimento rastreável | [epic-02-conhecimento-rastreavel.md](epics/epic-02-conhecimento-rastreavel.md) | EPIC-01 | Alta |
| EPIC-03 | Consulta e respostas fundamentadas | [epic-03-consulta-fundamentada.md](epics/epic-03-consulta-fundamentada.md) | EPIC-02 | Alta |
| EPIC-04 | Serviço local e integração com agentes | [epic-04-servico-local-mcp.md](epics/epic-04-servico-local-mcp.md) | EPIC-03 | Alta |
| EPIC-05 | Coordenação contextual de trabalho | [epic-05-coordenacao-contextual.md](epics/epic-05-coordenacao-contextual.md) | EPIC-04 | Média |
| EPIC-06 | Distribuição pública e extensões | [epic-06-distribuicao-e-packs.md](epics/epic-06-distribuicao-e-packs.md) | EPIC-04 | Média |

```mermaid
graph TD
  E00[EPIC-00 Fundação] --> E01[EPIC-01 Prova de valor]
  E01 --> E02[EPIC-02 Conhecimento rastreável]
  E02 --> E03[EPIC-03 Consulta fundamentada]
  E03 --> E04[EPIC-04 Serviço local e integração]
  E04 --> E05[EPIC-05 Coordenação contextual]
  E04 --> E06[EPIC-06 Distribuição e packs]
```

## Primeiro experimento aprovado como direção

Começar pelos documentos públicos do Cutler, com perguntas/gabarito e referências revisadas. Comparar agente sem corpus com agente recebendo resultados de busca textual simples. O piloto prova o método, não generalização; validar depois em um repositório de software escolhido pelo PO. MCP e RAG são comparações posteriores, aprovadas somente se mostrarem ganho mensurável.

## Regras

1. EPIC-00 escolhe o menor mecanismo para o experimento; Go é candidato, MCP ainda não é requisito do protótipo. Serviço remoto fica preparado em contratos, fora do MVP.
2. EPIC-01 compara contexto manual e busca textual; evita construir indexação ampla ou banco vetorial sem prova de necessidade.
3. Toda resposta de conhecimento aponta para fonte, data de observação e estado (confirmado, inferido, conflitante ou desatualizado).
4. Coordenação com claims/gates vem depois do serviço de inteligência, como capacidade do produto.
5. Distribuição usa manifesto de inclusão e revisão de origem/licença/PII; conteúdo privado não entra no repositório público.
6. Cada UC terá User Story, sucesso, falha esperada, evidência mensurável e arquivos limitados antes do DoR.