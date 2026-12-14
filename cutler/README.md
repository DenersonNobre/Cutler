# Cutler

**Status: proposta de produto para aprovação.** Cutler é um servidor local de inteligência de projetos para agentes de IA. Ele reúne conhecimento explícito e evidências do projeto e oferece esse contexto aos runtimes; coordenação de tarefas, papéis, claims, gates e handoffs são capacidades construídas sobre essa inteligência.

**Cutleria** é o nome da oficina/ecossistema. O produto é Cutler.

## Direção inicial

- Serviço executado localmente e consultado por agentes de IA.
- Conhecimento do projeto tem origem, data e estado de confiança rastreáveis.
- O agente pode perguntar sobre arquitetura, decisões, regras e estado conhecido do projeto, recebendo evidências e lacunas em vez de respostas sem fonte.
- Coordenação multiagente é uma capacidade do servidor, não o propósito inteiro.
- A arquitetura deve permitir uma implantação remota futura; a primeira versão não exige nuvem, conta Cutleria ou serviço hospedado.
- RAG, se necessário, será mecanismo de recuperação; não define sozinho o produto.

## Fora do primeiro corte

MLOps, treinamento/serving de modelos, SaaS multi-tenant, hospedagem de código do cliente e mensageria obrigatória.

## Estado

Este projeto contém arquitetura e planejamento iniciais. Stack, protocolo de integração, licença e modelo comercial ainda dependem de decisão.

## Avaliação local da busca

Na raiz do monorepo, execute o conjunto versionado de perguntas contra a busca lexical local:

```powershell
Push-Location cutler
go run ./cmd/cutler-eval -repo ..
Pop-Location
```

O comando emite JSON determinístico com os caminhos esperados e encontrados e os trechos retornados para cada pergunta do fixture, incluindo a política do repositório. Ele não chama modelos ou serviços remotos e não avalia a correção de respostas geradas por IA. O campo lexical `score` da busca não é tratado como confiança.

## Consulta local do conhecimento

`cmd/cutler-query` responde uma pergunta para um projeto usando itens de conhecimento JSON locais, sem chamar serviços remotos:

```powershell
Push-Location cutler
go run ./cmd/cutler-query -project demo -question "onde o serviço roda?" -items .\knowledge.json -json
Pop-Location
```

`-items` é opcional; sem ele, a consulta informa que não há evidência disponível. O arquivo deve conter um array JSON de itens com `ProjectID`, `Content`, `Status` (por exemplo `confirmed`) e opcionalmente `Evidence` com `Path`, `StartLine` e `EndLine`. `-json` emite status, resumo, confiança e avisos; sem essa opção, a saída é texto. O comando usa a recuperação e formatação do domínio e não implementa o transporte MCP.

## Protótipo MCP (`cutler-mcp`)

Para expor a busca lexical via MCP (`stdio`, JSON-RPC 2.0 delimitado por linha):

```powershell
Push-Location cutler
go run ./cmd/cutler-mcp -repo ..
Pop-Location
```

O servidor aceita `initialize`, `notifications/initialized`, `tools/list` e `tools/call` (`name: "search"` com `group`, `query` e `limit` opcional de `1..10`).
