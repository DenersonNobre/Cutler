# EPIC-04 — Serviço local e integração com agentes

Status: UC-04.01 consulta local implementada em branch efêmera | Dependências: EPIC-03 | Prioridade: alta

## Objetivo

Expor a inteligência do Cutler a pelo menos um cliente de agente através do protocolo escolhido na fundação.

## Casos de uso

### UC-04.01 — Consulta local (fatia desta entrega)

Enquanto `cmd/cutler-mcp` ainda não existe nesta branch, `cmd/cutler-query` fornece um CLI local mínimo, sem dependências externas. Recebe `-project` e `-question`, aceita opcionalmente `-items <arquivo.json>` como array de `knowledge.KnowledgeItem` e emite texto ou JSON com `-json`. A resposta passa por `query.AnswerQuery` e `query.FormatResponse`, preservando referências, avisos e lacunas. Sem `-items`, a consulta retorna lacuna.

Red-Before-Green observado antes da implementação:

```text
# go test -v ./cmd/cutler-query
cmd\\cutler-query\\main_test.go:23:10: undefined: run
cmd\\cutler-query\\main_test.go:44:10: undefined: run
cmd\\cutler-query\\main_test.go:55:10: undefined: run
FAIL cutler.local/cutler/cmd/cutler-query [build failed]
```

Esta fatia valida o contrato de consulta e não declara UC-04.01 de serviço iniciado/encerrado nem integração MCP concluídos.

### UC-04.01 — Iniciar serviço local
Como pessoa desenvolvedora, quero iniciar Cutler no meu ambiente para servir conhecimento sem enviar dados a hospedagem Cutleria.

Aceite: inicialização/encerramento são previsíveis; falha de configuração é diagnosticável; serviço aceita apenas conexões autorizadas localmente por padrão.

### UC-04.02 — Consultar Cutler pelo cliente escolhido
Como agente, quero consultar fontes e obter resposta com referências através do protocolo aprovado.

Aceite: contrato e versão do cliente são documentados; resposta preserva proveniência e lacunas.

### UC-04.03 — Preservar fronteira remota futura
Como mantenedor, quero trocar transporte sem mover regras de domínio para o adaptador.

Aceite: portas de transporte/storage isolam detalhes, mas nenhuma infraestrutura cloud ou multiusuário é entregue neste épico.

## Critério de saída

Instalação local reproduzível e integração validada com versão explicitamente declarada.
