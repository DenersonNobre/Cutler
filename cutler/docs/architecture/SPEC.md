# Cutler — Especificação de domínio

> Estado: proposta atualizada para aprovação do PO. Cutler é o produto; Cutleria é a oficina/ecossistema.

## 1. Propósito e fronteiras

Cutler é um servidor de inteligência de projeto para agentes de IA. Ele mantém uma representação consultável do que se sabe sobre um projeto — arquitetura, decisões, regras, componentes e estado do trabalho — e apresenta respostas com proveniência, atualidade e incerteza explícitas. Papéis, divisão de tarefas, claims, gates e handoffs são capacidades de coordenação que usam essa inteligência.

A primeira versão roda localmente. Os limites de domínio e os contratos não devem depender de processo local, mas hospedagem remota, colaboração multiusuário e SaaS ficam para depois. O design deve permitir uma implantação remota futura sem exigir isso no MVP.

**Dentro:** ingestão controlada de fontes do projeto; conhecimento estruturado e pesquisável; respostas apoiadas por evidências; consulta por agentes via protocolo escolhido; coordenação de trabalho integrada ao contexto do projeto; operação local e configuração sob controle do usuário.

**Fora do MVP:** treinamento/serving de modelos (MLOps); RAG como obrigação arquitetural ou diferencial em si; SaaS multi-tenant; sincronização remota obrigatória; coleta indiscriminada de conversas; execução autônoma de mudanças sem aprovação/gates; WhatsApp obrigatório.

**Usuário inicial:** pessoa desenvolvedora que usa um ou mais agentes num projeto e quer que eles consultem conhecimento compartilhado e verificável, sem reconstruir contexto a cada sessão.

## 2. Conceitos do domínio

- **Servidor de inteligência:** serviço que responde consultas sobre um projeto com base em conhecimento registrado e fontes rastreáveis.
- **Conhecimento do projeto:** afirmação, decisão, regra ou fato inferido a partir de uma fonte identificada.
- **Fonte:** arquivo, decisão aprovada, resultado de ferramenta, metadado observável do repositório ou evidência que sustenta conhecimento.
- **Proveniência:** ligação entre uma resposta/conhecimento e suas fontes, datas e transformação aplicada.
- **Atualidade:** indicação se a fonte ainda corresponde ao estado observado do projeto.
- **Política do projeto:** decisão explícita do próprio projeto (por exemplo, branches e releases), distinta de recomendações genéricas.
- **Snapshot do repositório:** observação pontual de branches, tags, alterações e commits; não substitui a política declarada.
- **Lacuna:** pergunta sem evidência suficiente; Cutler deve expô-la em vez de inventar resposta.
- **Agente / Runtime:** cliente de IA e ambiente que usa as capacidades de Cutler.
- **Fatia / Claim / Gate / Handoff:** unidades opcionais de coordenação; ver glossário e invariantes abaixo.
- **RAG:** técnica possível de recuperação; pode ser usada se avaliações demonstrarem benefício sobre busca lexical/estruturada.
- **LLMOps:** operação de aplicações com LLMs. Cutler cobre contexto, integração e rastreabilidade do fluxo; gestão de modelos não é seu escopo.

## 3. Invariantes

- **INV-01 — Resposta rastreável:** afirmação apresentada como conhecimento do projeto aponta para fonte ou é identificada como inferência.
- **INV-02 — Incerteza explícita:** evidência ausente, conflitante ou desatualizada não pode ser apresentada como fato confirmado.
- **INV-03 — Proveniência preservada:** ingestão, extração e recuperação mantêm referência à fonte original e ao instante de observação.
- **INV-04 — Isolamento de projeto:** uma consulta só pode usar fontes autorizadas para o projeto selecionado.
- **INV-05 — Dados sob controle do usuário:** primeira versão não envia código/conhecimento a serviço hospedado pela Cutleria.
- **INV-06 — Remote-ready, sem cloud-required:** contratos não assumem execução no mesmo processo, mas o MVP pode operar local e single-user.
- **INV-07 — Coordenação com escopo:** tarefa delegada declara objetivo, limites e aceite.
- **INV-08 — Claim sem sobreposição:** claims ativos de agentes distintos não reservam simultaneamente os mesmos arquivos.
- **INV-09 — Gate baseado em evidência:** falha ou não execução de verificação não é sucesso.
- **INV-10 — Integração desacoplada:** falha de runtime/transporte não corrompe o conhecimento persistido.
- **INV-11 — Política prevalece:** recomendações de Cutler respeitam a política declarada pelo projeto; práticas comuns são apresentadas como alternativas, nunca como regra universal.
- **INV-12 — Declaração e estado não se confundem:** Cutler distingue política documentada de estado Git observado e informa divergências com evidência.

## 4. Modelo conceitual

- `Project`: identidade e configuração local de um projeto.
- `Source`: localização, tipo, hash/versão observada, permissões e data de leitura.
- `ProjectPolicy`: regra aprovada pelo projeto, escopo, fonte normativa e vigência.
- `RepositorySnapshot`: branches/tags/estado observados em um instante, com origem e horário.
- `KnowledgeItem`: conteúdo normalizado, categoria, status (confirmado/inferido/conflitante/desatualizado), proveniência e validade.
- `QueryAnswer`: resposta, fontes citadas, limitações e confiança calibrada.
- `WorkSlice`, `Claim`, `GateResult`, `Handoff`: registros de coordenação que referenciam Project e KnowledgeItem.

Nenhum score numérico de confiança será exibido sem método validado. Falhas esperadas incluem fonte indisponível, conflito de evidências, consulta fora do escopo, claim conflitante e runtime incompatível; devem ser resultados tipados.

## 5. Portas conceituais

- `SourceCatalog`: lista fontes autorizadas.
- `KnowledgeIndexer`: extrai/atualiza conhecimento mantendo proveniência.
- `KnowledgeRepository`: persiste itens e estado local.
- `KnowledgeRetriever`: recupera evidências relevantes; implementação lexical/estruturada precede avaliação de busca vetorial.
- `AnswerComposer`: produz resposta limitada às evidências e declara lacunas.
- `ProjectIntelligence`: expõe consulta de domínio independente de protocolo.
- `RuntimeAdapter`: conecta clientes de IA ao contrato Cutler.
- `ClaimStore` e `GateRunner`: capacidades de coordenação.
- `StoragePort` e `TransportPort`: permitem trocar execução local por remota em evolução futura, sem exigir distribuição remota no MVP.

## 6. Requisitos não funcionais iniciais

- **NFR-01 Local:** consultas e coordenação essenciais funcionam sem serviço hospedado pela Cutleria.
- **NFR-02 Proveniência:** toda resposta baseada em conhecimento recuperado inclui referências suficientes para localizar as fontes.
- **NFR-03 Atualidade:** atualização/remoção de fonte invalida ou marca derivados afetados como desatualizados.
- **NFR-04 Privacidade:** código e conhecimento permanecem locais por padrão; qualquer saída de dados exige configuração explícita.
- **NFR-05 Isolamento:** consultas não atravessam limites de projeto configurados.
- **NFR-06 Portabilidade:** nenhum path absoluto da máquina do autor é requisito.
- **NFR-07 Compatibilidade:** cada runtime/protocolo anunciado tem cenário e versão validados.
- **NFR-08 Evolução remota:** persistência e chamadas passam por portas, mas não se constrói autenticação multiusuário ou deploy cloud no MVP.

## 7. Contrato do protótipo de busca textual

O primeiro protótipo será um CLI local em Go usando biblioteca padrão, sem MCP, serviço residente, banco, embeddings ou acesso de rede. Esta decisão vale para a prova de valor e não fecha a stack do produto final.

- Entrada: `-repo <diretório>`, `-query <texto>`, `-group <id>` e `-limit <N>`; `-json` seleciona saída JSON estável. O grupo resolve a lista de fontes do fixture versionado; o processo não recebe paths arbitrários fora do root do repositório.
- Busca: tokenizar texto em Unicode por letras/dígitos e comparar sem diferenciar maiúsculas/minúsculas. Na consulta, remover as stopwords da lista interna do protótipo. Dividir cada fonte em seções Markdown delimitadas por headings e considerar cada seção como candidata. Calcular o peso de cada termo da consulta pela frequência de seções que o contêm no grupo permitido: `1000 + round((total de seções - frequência do termo) * 1000 / total de seções)`. A pontuação do candidato é a soma dos pesos dos termos distintos encontrados na janela escolhida. Score lexical não representa confiança nem relevância semântica.
- Resultado: retornar no máximo N candidatos, com no máximo um resultado por arquivo. Para cada seção candidata, selecionar deterministicamente a janela contígua de maior pontuação, limitada a 12 linhas; em empate, preferir a janela que começa primeiro. Ordenar resultados por pontuação decrescente, path relativo crescente e linha inicial crescente. Cada resultado contém path relativo, linhas inicial/final, texto literal e termos encontrados. JSON contém `query`, `group`, `results` e `status`; `status` é `ok` ou `no_results`.
- Falha esperada: flags ausentes/inválidas, grupo inexistente, arquivo ausente/ilegível, path absoluto ou escape do root resultam em erro JSON tipado e exit code diferente de zero. `no_results` é sucesso com lista vazia.
- Segurança: leitura apenas; não executa conteúdo; resolve fontes por path relativo e rejeita escape do root após resolução de symlinks; tamanho máximo por fonte 1 MiB; limite default 3, permitido 1..10.

## 8. Decisões abertas

Stack e protocolo (MCP é candidato, não decisão), formato de conhecimento, política de atualização, primeiro runtime, licença e estratégia comercial. RAG só será escolhido após comparar qualidade, latência, custo operacional e explicabilidade com alternativas simples.
