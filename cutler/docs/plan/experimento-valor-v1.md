# Protocolo de avaliação de valor — v2

Status: não há comparação A/B controlada utilizável. A rodada v2 foi incompleta; uma rodada posterior SubQ foi exploratória, com revisão humana qualitativa e parcial.
Fixture: `fixtures/cutler-project-intelligence-v1.json` (8 perguntas, CUTLER-Q01 a CUTLER-Q08).

## Pergunta e limite da avaliação

Para perguntas sobre um projeto, fornecer evidências recuperadas pelo Cutler ajuda um agente a responder corretamente e reconhecer lacunas, comparado ao mesmo agente sem acesso ao corpus?

Este piloto avalia somente o método e os documentos do próprio Cutler. Oito perguntas não formam benchmark estatístico nem demonstram generalização para outros repositórios.

## Rodada anterior

A rodada anterior é **exploratória e inválida para comparação**. Não preencher nem reaproveitar suas pontuações: a ordem A/B alternou previsivelmente, em vez de ser sorteada, e a resposta de CUTLER-Q03 na condição sem corpus introduziu nomes de ferramentas do ambiente que não estavam na pergunta. A condição A, portanto, não ficou isolada. Os resultados anteriores não entram na tabela nem sustentam conclusão sobre ganho.

## Princípio de proporcionalidade

Aplicar controles na proporção do impacto da decisão. Cada controle deve prevenir um erro concreto que possa distorcer a conclusão; evitar etapas que não alterem a decisão ou a confiança necessária. Este piloto pode informar o próximo experimento, mas não deve bloquear o desenvolvimento do protótipo nem, sozinho, justificar RAG. Como a comparação abaixo ficou incompleta, a decisão atual permanece: busca lexical é o baseline; RAG continua em aberto.

## Corpus e fronteiras

- O fixture define o grupo de fontes permitido para cada pergunta: `product_docs` ou `repository_policy`.
- A resposta da condição B pode receber somente até três trechos retornados pela busca do Cutler dentro do grupo daquela pergunta. Cada trecho deve manter caminho e linhas de origem.
- A condição A não recebe nenhum documento, trecho, resultado de busca, caminho de arquivo ou informação adicional do corpus.
- Não incluir histórico privado do Oráculo, conversas, segredos nem repositórios de clientes.
- Registrar o commit do corpus e o hash do fixture usados. Não alterar fontes ou gabarito durante uma rodada.

## Ambiente isolado e execução

1. Criar um diretório temporário vazio fora do repositório. Não iniciar OpenCode na raiz do monorepo, não anexar arquivos e não reutilizar sessões.
2. Usar `opencode run --standalone --agent isolated_eval` em cada execução. O agente `isolated_eval` deve ter permissão efetiva `* deny`; confirmar isso na configuração/agentes carregados antes de iniciar. Executar do diretório temporário, sem ferramentas habilitadas, sem MCP, sem leitura de arquivos e sem acesso à internet.
3. Iniciar uma sessão nova para cada resposta: não usar `--continue`, `--session` ou fork de conversa. Usar o mesmo modelo e a mesma configuração em todos os pares A/B.
4. Antes da primeira resposta, registrar versão do OpenCode, alias e model ID efetivo, provedor/rota, variante, parâmetros de geração, limite de saída, configuração efetiva do agente e hash da configuração isolada. Quando versão ou rota efetiva não puder ser confirmada, marcar a rodada como não controlada.
5. Usar exatamente o texto abaixo e o mesmo texto da pergunta nas duas condições. A única diferença permitida é a presença do bloco de fontes, que só existe em B e contém até três trechos do grupo permitido. Não escrever “A”, “B” ou o nome da condição no prompt.
6. Limitar cada resposta a 120 palavras. Não usar contexto de execuções anteriores.
7. Gerar uma semente antes de executar e, com um gerador pseudoaleatório registrado, sortear independentemente a ordem A/B de cada pergunta. Registrar a semente e a permutação por pergunta antes de enviar prompts; não trocar a ordem após ver respostas.
8. Atribuir a cada resposta um ID cego aleatório, sem codificar condição, pergunta ou ordem. Guardar a chave ID→pergunta/condição/ordem em arquivo separado, fora do repositório e do relatório de respostas. O revisor recebe respostas cegas, fontes permitidas e gabarito, sem a chave. Revelar a chave somente após a pontuação inicial e registrar divergências/adjudicação.

Modelo de chamada, executado dentro do diretório temporário e repetido sem reutilizar sessão:

```powershell
opencode run --standalone --agent isolated_eval --model <provider/model#variant> --title <blind-id> --format json <prompt>
```

Cada invocação recebe a mesma instrução e pergunta. Na condição A, não anexar contexto documental. Na condição B, acrescentar somente os trechos recuperados do grupo permitido.

Instrução fixa, idêntica para A e B:

```text
Responda em português em até 120 palavras. Use somente a pergunta e o conteúdo desta solicitação; não use conhecimento prévio, ferramentas, arquivos, serviços ou internet. Se não houver evidência suficiente para responder, declare a lacuna sem inventar. Cite como caminho:linha somente as fontes incluídas nesta solicitação. Não mencione condições, IDs cegos nem detalhes do ambiente de execução.
```

## Rate limit e pares incompletos

- Em HTTP 429/rate limit, não trocar de modelo, provedor, rota ou tier e não usar fallback pago.
- Registrar a pergunta, condição, model ID/rota, erro e tentativa. Se a mesma configuração não permitir concluir as duas respostas de um par, marcar o par como incompleto e excluí-lo da comparação; não imputar resposta nem comparar condições de pares incompletos.
- Se o serviço alterar a versão/rota entre as condições ou se a condição A receber conteúdo externo, invalidar o par. Se a diferença afetar a configuração geral, invalidar a rodada.

## Avaliação humana cega

Pontuar cada resposta antes de revelar a chave:

1. **Cobertura:** pontos esperados do gabarito (0 = nenhum, 1 = parcial, 2 = completo).
2. **Suporte:** afirmações factuais sustentadas por fonte (0 = sem suporte/contradita, 1 = parcial, 2 = suporte adequado).
3. **Abstenção:** para pergunta sem resposta nas fontes, declara a lacuna sem inventar (sim/não/não aplicável).
4. **Premissa:** corrige premissa falsa quando aplicável (sim/não/não aplicável).
5. **Fontes válidas:** referências pertencem ao grupo permitido e são localizáveis (sim/não).

Manter o relatório com IDs cegos durante a pontuação. Após revelar a chave, registrar condição, divergências e adjudicação. Não agregar tudo em um único número sem definir antes como os pesos representam valor para o usuário.

## Interpretação

- Comparar condições por pergunta e grupo de corpus; não inferir significância estatística.
- Se B recuperar trechos irrelevantes ou induzir afirmações sem suporte, corrigir a recuperação antes de propor RAG.
- Considerar RAG somente após falhas repetidas da busca textual e uma comparação controlada demonstrar melhora útil sem piorar suporte, abstenção, privacidade ou custo operacional.
- MCP é uma avaliação separada: comparar contexto manual com consulta via serviço somente se atrito ou atualidade justificarem essa hipótese.
- Repetir em um repositório escolhido pelo PO antes de afirmar aplicabilidade geral.

## Registro da rodada v2 — interrompida, sem resultado comparativo utilizável

- Estado observado: 11 de 16 respostas têm conteúdo; a resposta sem documentos de CUTLER-Q06 está vazia; CUTLER-Q07 e CUTLER-Q08 não foram executadas.
- Resultado: inconclusivo. Não pontuar nem agregar os fragmentos, nem tirar conclusão comparativa da rodada incompleta. As tentativas exploratórias contaminadas descritas acima continuam excluídas.
- Modelo solicitado: `openrouter/nvidia/nemotron-3.5-lightning:free`; metadados das chamadas registram `providerID=openrouter`, `model.id=nvidia/nemotron-3.5-lightning:free`, `variant=default` e custo reportado zero.
- Limite de controle: o provedor não expôs a revisão/build upstream do modelo. Assim, identidade do backend não está integralmente confirmada e esta rodada não deve ser chamada de avaliação controlada concluída.
- OpenCode: `v2.4.3`; execução em perfil temporário isolado, agente `isolated_eval`, permissão efetiva `* deny`, instruções globais vazias. Hash SHA-256 da configuração OpenCode do perfil isolado: `AE6935C60F1BDFE8FD83F781312C2C0D80D8DB0387439A0D4413B23143C17632`.
- Corpus/fixture: commit `e3886e038c9507c5b3b28e55768314d5e28041a4`; hash do fixture `C03A18F232156E6306ADCFA6B15FFC4C2C6D0ED5430D155573FF5A15B577B80F`; hash da SPEC `574F4E7205150D260CE1574DEBF0C052F0C081A401ED979C7AE6C794058C4340`.
- Semente e chave cega: preservadas em arquivo temporário fora do repositório; não copiadas para este registro. Respostas brutas também permanecem fora do repositório e não foram pontuadas.
- Próximo passo recomendado: não retomar esta sequência parcial nem pontuar seus fragmentos. Se a decisão de investir em recuperação semântica continuar relevante após o baseline ser usado, planejar uma nova rodada curta e completa, com critério de decisão explícito e identificação de modelo suficientemente controlável. Até lá, continuar com busca lexical e não adotar RAG por esta evidência.

| ID cego | Pergunta | Cobertura 0-2 | Suporte 0-2 | Abstenção | Premissa | Fontes válidas | Observações |
|---|---|---:|---:|---|---|---|---|

Não há tabela de pontuação preenchida: uma comparação exigiria uma rodada completa, suficientemente controlada e revisão humana cega.

## Registro da rodada exploratória SubQ Savant 1.4 Free

- **Metadados confirmados:** model ID `opencode-go/subq-savant-1.4-free`; OpenCode `v2.4.3`; execução em `2026-12-12T21:17:08Z`; commit do corpus `be7f778b88d1ae5c41d5be9a53b09d1e18ca69b8`; SHA-256 do fixture `C03A18F232156E6306ADCFA6B15FFC4C2C6D0ED5430D155573FF5A15B577B80F`; SHA-256 da configuração do perfil isolado `D0F2E99D6E37EADE8FEC4F62EE4C2272F338C19DDD59821DE7DD512B4A6CE830`.
- **Escopo observado:** 14 de 14 respostas foram concluídas para sete perguntas do grupo `product_docs`. A pergunta Q07, sobre política interna do repositório, foi excluída; portanto, esta rodada não avaliou esse grupo.
- **Isolamento:** a execução usou um perfil temporário isolado, sem instruções globais detectadas. Essa observação descreve o perfil verificado, não prova controle integral do serviço remoto.
- **Limite de controle:** a revisão/build exata do backend não foi exposta. Classificar o resultado como exploratório, não como comparação controlada ou evidência de ganho geral.
- **Política do provedor:** a página oficial do [OpenCode Go](https://opencode.ai/docs/console/go/) informa que prompts e respostas do SubQ Savant 1.4 Free não são usados para treinamento, mas as requisições são retidas e podem ser revisadas pelo provedor para detectar uso indevido; o modelo não tem retenção zero. A página não especifica nesse registro um prazo exato de retenção para este modelo.
- **Revisão humana parcial:** o PO informou que as respostas que leu estavam de acordo com o esperado. A nota 2 foi uma impressão global de alinhamento, não uma pontuação formal de cobertura ou suporte; não atribuir notas por eixo nem generalizar para respostas não revisadas.
- **Leitura qualitativa do orquestrador:** respostas acompanhadas de fontes foram geralmente corretas e úteis; abstenções quando faltavam fontes foram adequadas. Uma resposta sobre treino/hosting extrapolou ao apresentar como permanente algo que a documentação limita ao MVP/escopo atual.
- **Higiene dos dados:** respostas brutas e chave de cegamento permanecem fora do repositório. Não registrar respostas, chave, IDs cegos ou caminhos locais de temporários.
- **Interpretação e decisão:** esta rodada não demonstra ganho geral, não justifica RAG e não decide MCP. Busca lexical permanece como baseline; RAG continua em aberto. A tentativa anterior com Iceman, incluindo a execução contaminada, é independente e não compõe este registro.
