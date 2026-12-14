# EPIC-01 — Prova de valor: perguntas com evidência

Status: bloqueado por EPIC-00 | Dependências: EPIC-00 | Prioridade: crítica

## Objetivo

Descobrir se Cutler ajuda um agente a entender um projeto melhor que o contexto e a busca disponíveis sem Cutler.

## Piloto inicial

Usar somente documentos públicos do próprio Cutler (`README.md`, `docs/architecture/SPEC.md`, `DESIGN.md` e plano). Isso evita importar PII e cria perguntas cuja resposta e fonte podem ser revisadas pelo PO. Após validar o método, repetir em um repositório de software escolhido pelo usuário antes de afirmar valor geral.

## Casos de uso

### UC-01.01 — Criar perguntas e gabarito de referência
Como PO, quero perguntas sobre propósito, fronteiras, decisões e pendências para medir compreensão do projeto.

Aceite: cada pergunta registra resposta esperada, fonte e critério de correção; incluir perguntas respondíveis, ambíguas/conflitantes e sem resposta nas fontes.

### UC-01.02 — Comparar linha de base e busca textual
Como mantenedor, quero comparar (A) agente sem corpus fornecido e (B) agente com trechos encontrados por busca textual simples.

**Status:** Concluído (rodada comparativa isolada cega em 2026-12-13).

**Evidência (2026-12-13):**
- **Executor isolado (diretório vazio em `%TEMP%`):** `opencode-go/claude-haiku-5-5` nas 7 perguntas `product_docs` (`CUTLER-Q01..Q06`, `Q08`).
- **Condição A (sem corpus):** 7/7 abstenções explícitas ("Não sei. Não tenho fonte."), pontuação cega `0/14` cobertura e `0/14` suporte (`0/28`).
- **Condição B (apenas trechos literais de `cutler-search -json`):** pontuação cega `14/14` cobertura e `14/14` suporte (`28/28`; `2/2` em todas as 7 perguntas).
- **Avaliador cego independente:** Codex (`gpt-6-luna`), comparando Participante Alfa vs Beta sem rótulos de condição.
- **Ressalvas:** (1) o fixture `product_docs` atual não possui pergunta sem resposta (*unanswerable*) para exercitar abstenção positiva (`n.a.` na coluna de abstenção); (2) valida o método no corpus interno público do Cutler, não generalização para outros repositórios.

Aceite: mesmo modelo e instrução nas duas condições; referências e correção revisadas; registrar resposta correta com fonte, resposta sem suporte, abstenção adequada e tempo/custo quando disponível.

### UC-01.03 — Executar busca textual local

**Status:** Concluído (protótipo lexical; avaliação comparativa com modelo pendente).


**User Story:** Como pessoa avaliando o Cutler, quero buscar em fontes aprovadas e receber trechos com localização para testar se contexto evidenciado ajuda o agente.

**Cenários:** grupo permitido e query com correspondência retorna até N trechos determinísticos com paths/linhas; query válida sem correspondência retorna `no_results` e lista vazia; grupo inexistente/arquivo fora do root é erro tipado sem ler conteúdo externo.

**Tasks:** implementar CLI read-only e ranking lexical conforme `SPEC.md §7`; testar ordenação determinística, limites e path traversal; executar fixture com comando reproduzível. Commit sugerido: `feat(search): implementar busca textual local do piloto`.

**NFR:** 100% dos resultados apontam para arquivo existente dentro do root; limite de 3 resultados por default, configurável 1..10; sem chamadas de rede.

**Arquivos:** `[NEW]` CLI de busca e testes em Go; `[MODIFY]` docs do piloto somente se evidência exigir.

### UC-01.04 — Decidir se MCP agrega valor

**Status:** Avaliado (2026-12-13) — protótipo MCP stdio (`cutler/cmd/cutler-mcp`) aprovado como alternativa de menor atrito para agentes com suporte MCP, mantendo paridade exata com `cutler-search`.

**Evidência (2026-12-13):**
- `go test -v ./cmd/cutler-mcp` → `PASS` (`0.862s`, 7/7 testes incluindo `TestToolsCallParityWithSearch`, `TestToolsCallGroupNotFound` e `TestToolsCallTraversalBlocked`).
- Handshake stdio ao vivo em `%TEMP%` (`cutler-mcp.exe -repo .` recebendo `tools/list`) retornou schema da tool `search` (`group`, `limit`, `query`) sem chamadas de rede.
- **Conclusão:** MCP reduz atrito de invocação (descoberta automática via `tools/list`) sem degradar correção ou privacidade (mesma allowlist e bloqueio de traversal do CLI).

Como PO, quero avaliar se um agente consegue consultar Cutler por MCP com menos atrito ou melhor resultado que receber o contexto manualmente.

Aceite: comparar chamada de ferramenta com linha de base; MCP só avança se melhorar acesso/atualidade sem degradar correção ou privacidade.

### UC-01.05 — Decidir se RAG agrega valor

**Status:** Adiado/não adotado neste escopo (2026-12-13). Busca lexical atingiu 14/14 cobertura e suporte em product_docs (Q01..Q06, Q08) e 100% de abstenção positiva (Q09..Q11) sem embeddings; ruído em Q06/Q08 foi apenas de ordenação no top-3. Decisão alinhada a ADR-06; reabrir apenas se avaliação em repositório representativo escolhido pelo PO demonstrar lacunas reais.

Como PO, quero comparar busca textual e recuperação semântica para evitar complexidade sem ganho demonstrado.

Aceite: mesma coleção e perguntas; comparar fontes relevantes recuperadas, resposta fundamentada e abstenção; sem melhora definida, não adotar RAG.

### UC-01.06 — Priorizar trechos lexicais por evidência

**Status:** Concluído (correção pós-Gate 3 em FIX-UC-01.06).

**User Story:** Como pessoa avaliando o Cutler, quero que a busca lexical priorize trechos que sustentem a pergunta, para que o agente responda com evidências localizáveis.

**Cenários:** dada uma pergunta e grupo permitido, a busca retorna no máximo N seções com path e linhas corretas, texto literal e termos encontrados; quando vários trechos vêm do mesmo arquivo, retorna apenas o trecho de maior pontuação; uma consulta sem termos úteis retorna erro tipado; uma consulta sem correspondência retorna `no_results`.

**Aceite:** ranking determinístico por peso lexical explicável por frequência de seção; stopwords não dominam a pontuação; trechos ficam limitados a 12 linhas e um por arquivo; as fontes que sustentam os pontos esperados de CUTLER-Q01..Q08 aparecem no top 3; score não representa confiança ou relevância semântica; nenhuma regra especial depende de IDs ou texto exato das perguntas; allowlist, leitura somente, sem rede, resolução de paths e limites existentes permanecem válidos.

**Tasks:** testar primeiro que termos comuns e snippets locais ocultam evidências discriminativas; implementar ranking e seleção determinística por seção; corrigir Q04/Q05 e incluir pergunta direta de critério RAG no fixture; atualizar contrato de busca na SPEC §7 e `LEARNINGS.md`; validar os oito queries com o comando reproduzível do CLI. Commit sugerido: `feat(search): rank evidence sections lexically`.

**Arquivos:** `[MODIFY]` `cutler/internal/search/search.go`, `cutler/internal/search/search_test.go`, `cutler/docs/architecture/SPEC.md` §7, `cutler/docs/plan/fixtures/cutler-project-intelligence-v1.json`, `cutler/LEARNINGS.md` e este épico.

**Correção pós-Gate 3:** Q08 usa pergunta neutra; um teste percorre o fixture e exige cada arquivo-fonte esperado entre os três primeiros resultados. O teste falhou no baseline `4940afe` para Q02, Q05 e Q08 e passou após a correção. A tentativa A/B v2 começou em perfil isolado, mas terminou incompleta: 11/16 respostas têm conteúdo, Q06-A está vazia e Q07/Q08 não foram executadas. Não houve comparação pontuada ou interpretável. Uma rodada SubQ posterior teve revisão qualitativa parcial, mas a revisão/build do backend não foi exposta; também não comprova ganho comparativo. Para ambas as limitações e a interpretação atual, ver `docs/plan/experimento-valor-v1.md`.

## Protocolo e fixture inicial

O protocolo está em `docs/plan/experimento-valor-v1.md`; o fixture em `docs/plan/fixtures/cutler-project-intelligence-v1.json` separa perguntas sobre o produto e a política do monorepo. A tentativa A/B v2 foi incompleta e sem revisão humana. A rodada SubQ posterior foi exploratória e teve revisão humana apenas qualitativa e parcial. Nenhuma satisfaz o critério de saída comparativo.

## Critério de saída

Relatório reproduzível mostra em quais perguntas Cutler ajudou, falhou ou não tinha evidência. O piloto em documentos do Cutler valida o método, não prova sozinho desempenho em outros repositórios.
