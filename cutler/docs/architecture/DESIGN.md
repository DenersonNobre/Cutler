# Cutler — Design de engenharia

> Estado: proposta para aprovação. Serviço local no MVP; arquitetura preparada para implantação remota futura.

## 1. Forma do produto

Cutler executa como serviço local consultado por agentes e ferramentas. O núcleo recebe consultas de projeto, recupera conhecimento com proveniência e retorna resposta, fontes, lacunas e estado de atualidade. Coordenação multiagente usa o mesmo contexto para propor fatias, claims, gates e handoffs.

O processo local e o transporte não são conceitos de domínio. O primeiro protocolo ainda será escolhido; MCP é candidato natural por integrar clientes de agentes, mas precisa ser comparado com CLI/API local em EPIC-00.

## 2. Fluxo conceitual

```mermaid
flowchart LR
  Sources[Fontes autorizadas do projeto] --> Ingest[Ingestão e proveniência]
  Ingest --> Knowledge[Conhecimento local + índice]
  Agent[Runtime/Agente] --> Protocol[Adaptador de protocolo]
  Protocol --> Query[Consulta à inteligência]
  Query --> Retrieve[Recuperar evidências]
  Retrieve --> Compose[Resposta + fontes + lacunas]
  Compose --> Protocol
  Knowledge --> Retrieve
  Query -. capacidade opcional .-> Coord[Coordenação: fatias, claims, gates, handoffs]
  Coord --> Knowledge
```

## 3. Princípios de arquitetura

- Domínio de projeto, fontes, conhecimento e proveniência independe de protocolo, banco, embedding provider e runtime.
- Todo item derivado conserva vínculo com fontes e versão observada.
- A resposta não afirma mais do que a evidência permite; conflito e desatualização são estados explícitos.
- Primeiro avaliar parser, metadados e busca lexical/estruturada. Adicionar embeddings/RAG somente se uma avaliação representativa mostrar ganho mensurável.
- Serviço local pode começar single-user, mas contratos de transporte/persistência não presumem memória compartilhada de processo.
- Deploy remoto posterior exige autenticação, autorização por projeto/tenant, criptografia, política de retenção e trilha de acesso; isso não será improvisado como simples mudança de host.

## 4. Distribuição

Este repositório é montado sem histórico Git do Oráculo. Conteúdo é importado por manifesto, com origem/licença, classificação e revisão de PII/segredos. O conhecimento do cliente é dado de execução local e nunca compõe artefato público.

## 5. Segurança e confiança

Ameaças: vazamento de código/conhecimento, resposta baseada em dado obsoleto, prompt injection em fonte, contaminação entre projetos, execução de comando induzida por conteúdo e confiança excessiva em resposta sintetizada. Controles propostos: fontes allowlisted, proveniência, delimitação de conteúdo não confiável, separação entre consulta e ação, escopo explícito por projeto e gates auditáveis.

## 6. Decisões aprovadas para o protótipo (ADR-POC)

- **ADR-POC-01 — Protótipo textual local:** Go + CLI + biblioteca padrão; escolher por familiaridade existente, binário local simples e ausência de serviço; não implica stack final.
- **ADR-POC-02 — Busca baseline:** matching lexical determinístico, sem vetor/embedding; recuperar até 3 trechos de grupo allowlisted; usar protocolo apenas em avaliação posterior.
- **ADR-POC-03 — Fronteira remota:** domínio independente de processo/transporte; sem cloud no protótipo.

## 7. ADRs pendentes para o produto

- ADR-01 stack final e forma do serviço local.
- ADR-02 protocolo de integração e runtime de lançamento.
- ADR-03 formato do conhecimento e estratégia de atualização.
- ADR-04 armazenamento e fronteira de execução remota do produto.
- ADR-05 licença e manifesto do conteúdo distribuído.
- ADR-06 critérios para adoção de retrieval semântico/RAG.
