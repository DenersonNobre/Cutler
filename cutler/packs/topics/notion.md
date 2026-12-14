# Topico: Notion (MCP hospedado, autenticacao e contrato de escrita)

Escopo: integracao entre agente e workspace Notion via MCP hospedado — modelo de
autenticacao, diferenca entre token de API e MCP token, e contratos das ferramentas
de escrita (paginas, databases, rascunho privado).

## Notion MCP hospedado: OAuth, NAO token de integracao (2026-11-19)

- **[FATO]** O endpoint `https://mcp.notion.com/mcp` (Streamable HTTP) autentica por
  **OAuth 2.0 + PKCE** ou por **MCP token** — recurso a parte, restrito a planos
  Business/Enterprise e criado pelo dono do workspace. Tokens de integracao da API
  (`ntn_...`, PAT ou internal connection) **nao autenticam** nesse endpoint: eles servem
  ao servidor open-source deprecado ou a chamadas diretas a `api.notion.com`.
- **[INFERENCIA — alta]** Ao receber um `ntn_...`, identificar o formato e checar o modelo
  de auth do provedor ANTES de tentar usa-lo como bearer. Token exposto em chat, issue ou
  config versionada deve ser **revogado/rotacionado**, nunca reaproveitado.
- **Fix**: autorizar pelo fluxo OAuth do proprio cliente MCP. Credenciais ficam FORA do
  arquivo de config do cliente.
- **Armadilha separada**: entrar no Notion pelo site/app desktop (sessao de usuario)
  **nao** autoriza o cliente MCP. Sintoma: usuario afirma "ja estou logado", mas o cliente
  segue reportando `needs authentication` e nenhuma ferramenta `notion_*` aparece.
  Evidencia: arquivo de credenciais do cliente sem alteracao de timestamp. So o fluxo
  OAuth dentro do cliente resolve.

## Ferramentas MCP do Notion: contrato de escrita (2026-11-19)

- **`creation_mode: "draft"`** cria pagina **privada** no nivel do workspace, com enforcement
  no servidor; nao pode ser combinado com `parent`. É a forma correta quando o usuario pede
  "rascunho privado" sem nomear destino — nao perguntar onde vai morar: criar e oferecer
  mover depois. Confirmacao: `<ancestor-path></ancestor-path>` vazio no `notion-fetch`
  indica pagina sem parent.
- **`allow_async: false`** quando o proximo passo precisa do ID/URL no mesmo turno (o default
  `true` pode devolver `async_task` em vez do resultado sincrono).
- **`notion-update-page` usa nomes de parametro por comando**, nao genericos:
  `replace_content` exige `new_str`; `update_content` exige `content_updates` (array com
  `old_str`/`new_str`); `insert_content` exige `content`. Chutar `content` para
  `replace_content` devolve `400 validation_error: The "replace_content" command requires a
  "new_str" parameter`. **Fix**: inspecionar a assinatura da ferramenta no catalogo do cliente
  antes de chamar, em vez de inferir pela semantica do comando.
- **Verificacao pos-escrita**: `notion-create-pages` devolver ID/URL prova **aceite**, nao
  gravacao. Sempre fazer `notion-fetch` de volta e checar titulo + secoes esperadas no
  conteudo. (Mesma classe de "gate que valida a declaracao fica verde com a capacidade morta".)
- **Preferir atualizacao cirurgica**: para corrigir um trecho, `update_content` com um par
  `old_str`/`new_str` unico evita reconstruir a pagina inteira com `replace_content`.
