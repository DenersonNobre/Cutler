# Tópico: Horse (Delphi / Lazarus HTTP Framework)

Conhecimento transversal para desenvolvimento de backends REST/HTTP em Delphi ou Lazarus utilizando o framework **Horse**.

## Arquitetura de Módulos (Vertical Slice)

- Em backends com Horse, estruture cada módulo (`src/Modules/<Nome>/`) em fatias verticais autocontidas:
  - `Presentation`: Handlers de rota (`THorse.Get`, `THorse.Post`), parsing de request/response e códigos HTTP.
  - `Core`: Regras de negócio, Casos de Uso (`UseCases`) e DTOs/Models de domínio.
  - `Data`: Acesso a dados (`Datasources` e `Repositories`), mapeamento FireDAC/Zeos e queries SQL.
- O arquivo `.dpr` orquestra apenas o bootstrap: inicialização do servidor, middlewares globais e registro das rotas dos módulos.

## Swagger / OpenAPI com Horse (GBSwagger)

- **GBSwagger serializa Swagger 2.0**: o componente comum da comunidade (`HorseSwagger` / `GBSwagger`) emite especificação no padrão Swagger 2.0 (`.AddPair('swagger', ...)`), e não OpenAPI 3.0. Ferramentas geradoras de cliente (openapi-generator) consomem perfeitamente a versão 2.0, mas não assuma conformidade estrita com OAS3 sem verificar.
- **Rotas não possuem auto-descoberta**: cada endpoint, path parameter, query param e body precisa ser explicitamente declarado no construtor do Swagger (`THorseSwaggerBuilder`). Caso contrário, a UI do Swagger (`/swagger`) carrega vazia, expondo apenas o cabeçalho base.
- **Healthcheck obrigatório**: inclua sempre um endpoint leve `GET /health` fora de autenticação para sondagem de orquestradores (Docker, Kubernetes ou Gitea Actions runners).

## Middlewares e Serialização

- **Horse-JWT**: proteja rotas autenticadas via middleware `THorse.Use(HorseJWT('chave-secreta'))`.
- **Serialização JSON**: utilize `System.JSON` ou middleware dedicado (Horse-JSON), garantindo sempre o encerramento seguro e liberação de arrays/objetos JSON criados dinamicamente para prevenir memory leaks em concorrência.
- **Result Pattern**: mantenha o desacoplamento das regras de negócio do protocolo HTTP. Os Casos de Uso retornam `Result<T>` ou disparam exceções tipadas de negócio; apenas o controller de apresentação do Horse traduz o resultado para status codes (`200 OK`, `201 Created`, `400 Bad Request`, `404 Not Found`).
