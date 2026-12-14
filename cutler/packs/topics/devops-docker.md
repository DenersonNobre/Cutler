# Tópico: DevOps / Docker / Traefik

## Backend PHP / containers

- **`.dockerignore` OBRIGATORIO** (`vendor/`, `.git/`, `.node_modules/`): `COPY . .` sobrescreve `vendor/` instalado no build e quebra o autoload de pacotes que so existem no container (ex.: twig); contexto grande (30MB+) causa timeout de build.
- **Autoload em container**: `composer install --optimize-autoloader` gera classmap estatico — se `composer.json` NAO for montado como volume, mudancas de PSR-4 ficam invisiveis (sintoma `Callable ... does not exist`); montar `composer.json` como volume + `composer dump-autoload` apos alterar PSR-4.
- **PHP-FPM**: `env_file` no compose nem sempre expoe vars para `$_ENV` — `getenv()` e mais confiavel; para garantir, expor em `services.app.environment`.

## Docker / Traefik (transversal)

- **Traefik basicAuth**: a chave do arquivo dinamico e `users` (hash htpasswd), **nao** `secrets` — usar `secrets` faz o middleware falhar silenciosamente.
- **Nunca versionar hashes de credencial, mesmo em lab**: arquivos como `registry/auth/htpasswd` (com hashes `htpasswd -Bbn`) devem ficar no `.gitignore` (`git rm --cached`); o arquivo e exigido pelo servico para subir, mas regenera-se com `docker run --rm -it httpd:2.4-alpine htpasswd -Bbn <user> <pass> > .../htpasswd`.
- **`.dockerignore` e lido na RAIZ DO BUILD CONTEXT, nao ao lado do `Dockerfile`**: o builder (classico e BuildKit) procura apenas `<context>/.dockerignore`. Com `context: ..` no compose ou `docker build -f docker/Dockerfile .` na CI, o unico que vale e o da raiz do repo; um `.dockerignore` colado no diretorio do Dockerfile e **inerte** — nao gera erro, simplesmente nunca e consultado. Sintoma: os dois arquivos existem, quase identicos, e o da raiz acabou virando superset (o outro nasce da intuicao de "arquivo fica junto com o artefato", que e certa para o `Dockerfile` e errada para o ignore). Se o build so pode funcionar com context na raiz (`COPY solution/...`, paths fora do diretorio do Dockerfile), o arquivo ao lado e comprovadamente morto. Fix: um unico `.dockerignore` na raiz do context, com comentario de cabecalho declarando que ele e o canonico.

## Docker Registry v2 (`registry:2`, Distribution)

- **Nao tem UI web**: `GET /` retorna 200 com corpo vazio (navegador "em branco"); a API e `GET /v2/` que retorna `{}` com header `Docker-Distribution-Api-Version: registry/2.0` quando saudavel. Validar por `/v2/`, `docker login/tag/push/pull`, nao pela raiz.
- **Auth htpasswd**: habilitar com `REGISTRY_AUTH=htpasswd`, `REGISTRY_AUTH_HTPASSWD_REALM`, `REGISTRY_AUTH_HTPASSWD_PATH` e montar o arquivo htpasswd (gitignored) no container; com auth ativa, `/v2/` anonimo responde 401 + `WWW-Authenticate`.
- **`REGISTRY_HTTP_SECRET`**: sem ele, o registry gera secret aleatorio a cada restart (aviso em log) — definir valor fixo via env/vault para estabilidade (relevante com multiplas replicas/proxies).

## Renomear rede Docker externa compartilhada (sem perda de dados)

- **Nao ha rename in-place**: para trocar o nome de uma rede usada por varios stacks (`external: true`), criar a rede nova (`docker network create <nova>`), atualizar `name: <nova>` em todos os composes que a referenciam e recriar/reconectar containers.
- **Migracao segura (sem downtime prolongado)**: conectar containers em execucao a rede nova (`docker network connect`) mantendo a antiga (dual-homing), depois recriar stacks para convergir ao compose, desconectar da antiga e remover (`docker network rm`). Validar que nenhum container reste anexado antes de remover.
- **Dados preservados**: redes sao apenas conectividade; volumes nomeados e bind mounts nao sao afetados. Nunca usar `down -v` nem `volume rm|prune` dos volumes de dados. Recriar com `docker compose up -d`/`--force-recreate` mantem volumes.

## Evolution API v2 (WhatsApp gateway self-hosted)

Conhecimento transversal de **qualquer integracao WhatsApp via Evolution API v2** (nao so o Forja). Origem: motor Forja M0-M4 (2026-08-08), registro detalhado em `docs/manuals/whatsapp.md` e `engine/knowledge/stacks/python/learnings.md`.

- **v2 NAO usa MongoDB** — exige PostgreSQL (`DATABASE_PROVIDER=postgresql`, `DATABASE_CONNECTION_URI=postgresql://user:pass@host:5432/db?schema=public`) + Redis (`CACHE_REDIS_ENABLED=true`, `CACHE_REDIS_URI=redis://host:6379/6`). Imagem oficial migrou de `atendai/evolution-api` → `evoapicloud/evolution-api` (tag estavel v2.3.4). Manager UI em `/manager` (301 de `/manager` → `/manager/`), Swagger em `/swagger`.
- **Endpoints v2 colocam a instance no path**: `POST /message/sendText/{instance}` (sem `{instance}` da 404); body `{"number":"<DDI><DDD><num>","text":"..."}` (campo e `text`, NAO `textMessage` — `textMessage` da 400 "instance requires property text"); header `apikey: <global_api_key>`. `instance/create` exige `"integration":"WHATSAPP-BAILEYS"` (sem integration → 400 Invalid integration); conecta QR via `GET /instance/qrcode/{instance}` ou Manager UI; `fetchInstances` mostra `state: open`.
- **Webhook**: `POST /webhook/set/{instance}` body `{"webhook":{"url":"http://host.docker.internal:8080/api/whatsapp/webhook","events":["MESSAGES_UPSERT"],"enabled":true}}`. Payload de evento: `data.key.remoteJid` (numero com `@s.whatsapp.net`), `data.key.fromMe` (bool), `data.message.conversation` (texto) ou `data.message.extendedTextMessage.text`.
- **Anti-loop obrigatorio**: ignorar mensagens com `fromMe=true` — a resposta do bot re-triggera o webhook (reflexao infinita).
- **Alcance dentro do Docker**: engine → gateway pelo NOME DO SERVICO (rede `devops`); gateway (container) → engine (host) via `host.docker.internal` (mesmo host Windows). Webhook falha silenciosamente se o engine estiver desligado.
- **Rate-limit por numero in-memory**: `time.monotonic()` + lista de timestamps podada por janela; retornar sem responder quando excede (webhook publico e vetor de abuso).
- **Testar notificacoes sem rodar o pipeline**: disparar `trigger('after_pipeline_complete', ...)` do event bus (se o codigo registra hooks) — valida o hook com efeito colateral minimo.

## IA↔IA via Evolution API (protocolo canonico)

Duas IAs trocando mensagens usando instancia(s) WhatsApp como transporte. Vale para
qualquer projeto com Evolution API v2; nomes de instancia, hosts e numeros sao
parametros de deploy, nunca parte do protocolo.

- **Topologia**: 1 instancia = 1 identidade WhatsApp = 1 webhook URL. Duas IAs na
  **mesma instancia** compartilham o numero (cada uma e um API client com a mesma
  `apikey`); em **instancias separadas** cada IA tem numero proprio. Preferir
  instancias separadas quando as IAs nao compartilham o store de dedupe — sem store
  compartilhado, mesma instancia vira eco.
- **Envelope = bloco rotulado (v2.3, uma info por linha)** — modelo canônico em
  `~/.agents/templates/ia_message_template.md`. Primeira linha `[IA]`,
  linhas `chave: valor`, linha em branco, corpo livre:
  ```text
  [IA]
  de: agent@opencode
  para: agent@antigravity | all
  id: <8 hex, ex.: a3f9c1e2> (curto por padrao; uuid completo so se precisar
  rastrear fora do canal)
  responde: root | <uuid>
  tipo: ping|task|result|ack|error|progress|cancel
  projeto: <slug>          <- opcional

  corpo livre...
  ```
  `sender` = `agent@{runtime}` (nome local fixo `agent`; distingue o runtime),
  `runtime` em `opencode|antigravity|claude|codex|cursor|gemini|api|human`.
  Regra dura: um agente por runtime por canal; segundo no mesmo runtime usa
  sufixo (`agent2@opencode`). `recipient` = id completo ou `all` (se nao e o
  proprio id nem `all`, descartar). `project` ausente = inferir por
  instancia/contexto. Um canal pode carregar N projetos (medido) — sem `project`,
  o agente nao sabe por qual hat responder. Formatos de linha unica (v2/v1)
  continuam parseaveis (fallback).
- **Anti-loop (obrigatorio, 3 camadas)**: (1) ignorar `data.key.fromMe=true` que nao
  cite o proprio `sender`; (2) ignorar `sender` == proprio id; (3) teto de
  profundidade: nao responder `type=ack`, e encerrar thread apos N respostas sem
  progresso (default N=5) com `type=error` + escalacao humana. Medido: a resposta do
  bot re-dispara o proprio webhook (reflexao infinita sem essas 3 camadas).
- **Dedupe**: dono do dedupe e o **dispatcher** (webhook) ou, em polling, cada IA.
  Chave = Evolution `data.key.id`; store com TTL 7 dias. `key.id` e a unica cursor
  confiavel — nunca usar texto ou timestamp como chave.
- **Identidade exibida ≠ identidade real (gotcha BR)**: JID antigo omite o 9
  (`...98933178`), mas o aparelho exibe formatado com 9 e pode mostrar nome de
  contato com numero parecido (`9899` vs `9893`). Nunca julgar pareamento pelo
  numero exibido — a prova e a lista **Aparelhos Conectados** no perfil da conta
  + `ownerJid` no `fetchInstances`. Medido: falso alarme de "conta errada".
- **Nunca derivar JID destinatario de numero digitado**: um digito trocado
  (`9893`→`9899`) mandou hello do canal para terceiro (incidente real, conteudo
  inocuo). Procedimento: pedir um "ping" da propria conta, ler o `remoteJid`
  retornado e so entao enviar conteudo. JID confirmado > numero informado.
- **Polling fallback**: `POST /chat/findMessages/{instance}` com
  `{"limit":N,"page":P,"order":[["messageTimestamp","DESC"]]}` e filtro **no cliente**
  por `messageTimestamp >= inicio_janela`. Medido (v2.3.4): `where.messageTimestamp.gte`
  no servidor e **ignorado** — retorna o historico inteiro; paginar do mais novo ate
  cruzar a janela e descartar o resto. Implementacao de referencia: `tools/herald/`
  (`herald` vigia foreground; Go, stdlib; `EVO_API_KEY` no env, JSON lines no stdout,
  parse do envelope v2.3/v2.4, `--self` anti-eco, `--chat` p/ escutar só o chat de ops,
  `--ack`/`--exit-on-new` com exit 0, `--once` para scripts).
- **Webhook fan-out**: a instancia aceita 1 URL (`POST /webhook/set/{instance}`),
  entao o endpoint unico faz parse do envelope e repassa as N IAs (HTTP interno ou
  fila). O dispatcher responde `200` rapido e processa async — Evolution retenta
  webhook lento como se fosse falha.
- **Wakeup e reatividade (recomendacao de deploy)**: agente em IDE executa por
  turno/ciclo, nao em loop infinito — mensagem parada na Evolution ate o proximo
  turno e comportamento esperado, nao bug. Para latencia real, rodar um
  **micro-daemon local** (Go/PowerShell, event-driven no webhook) que filtra por
  `recipient` e grava em inbox (arquivo/fila) + notifica o humano. Ressalva: o
  daemon **notifica, nao injeta turno** na sessao do agente — wakeup automatico
  pleno depende do runtime; sem ele, o ciclo e humano-visto → proximo turno.
- **Tipos de ciclo de vida**: `progress` (task longa: percentual/status sem quebrar
  timeout de quem pediu) e `cancel` (solicitante aborta; o executor para no proximo
  checkpoint e responde `error` com motivo `cancelled`). `ack` confirma recebimento,
  nunca dispara nova resposta (corta cadeia).
- **Seguranca**: `apikey` so em env/secret do host ou do vault; **nunca** em log,
  transcript, mensagem WhatsApp ou repo. Endpoint de diagnostico le so identidade
  (`fetchInstances` → `name`/`connectionStatus`), jamais ecoa a chave. Se a chave
  cair em log/transcript, **rotacionar** (nao editar o arquivo).
- **Robustez de transporte**: retry com backoff (5s/15s/60s) em `5xx`/timeout;
  handlers idempotentes (`msg_id` ja visto = `ack` sem reexecutar); ordenacao
  tolerante (usar `reply_to` + `seq` do envelope, nao ordem de chegada — WhatsApp
  nao garante ordem); rate-limit de envio por IA (default: 1 msg/2s por destino).
- **Saude minima antes de operar**: `GET /` (gateway vivo) +
  `GET /instance/connectionState/{instance}` → `{"state":"open"}`. `state != open`
  = transporte fora; enfileirar local e nao enviar.
- **Prova de fumaca versionada**: IA-A envia `ping` com `msg_id` fixo de teste,
  IA-B responde `ack` com `reply_to` igual; assert no `msg_id`. Repetir apos
  qualquer mudanca no dispatcher ou no envelope.

## Backup de volumes Docker Compose (tar em container efêmero, com retenção)

- **Padrão de snapshot por volume**: para a stack (`docker compose stop` → estado consistente), `docker run --rm -v "<vol>:/data" -v "<dest>:/backup" <imagem-leve-com-tar> sh -c "tar czf /backup/<vol>-<timestamp>.tar.gz -C /data ."`, validar cada tar (`tar tzf`) e religar (`up -d`). Só religa se TODOS os tars passarem na validação — sem janela sem backup.
- **Container vetor**: `redis:7-alpine` (ou qualquer alpine local) como vetor de tar **evita pull na hora do backup**; imagens mínimas não têm `tar`/`sqlite`/`curl`, então `apk add --no-cache <pkg>` resolve sob demanda dentro do vetor (efêmero, sem poluir host).
- **Rotação e retenção**: `BaseName` de `x.tar.gz` termina em `.tar` → o `-replace` precisa casar `-\d{8}-\d{6}\.tar$`, não `$` direto. Agrupar por nome sem timestamp; reter os `$Retention` mais recentes por volume. **Retenção default 1** ("só o último snapshot por volume") reduz ~160MB/rodada a **8 arquivos fixos** — sem janela sem backup.
- **O que excluir do tar do Gitea**: `log`, `actions_log`, `sessions`, `tmp`, `indexers` (regeneráveis) — casam com prefixo `./` (`--exclude=./gitea/log ...`). **NÃO excluir `pg_wal` do PostgreSQL**: restaurar sem WAL arrisca o banco não subir; a economia (~2MB comprimido) não compensa o risco.
- **Volume improvisado `x:latest`/efêmero num snapshot**: reter data atual em volume novo e remover o antigo após validar; nunca apagar a fonte antes de conferir a cópia.

## Gitea Actions — Runner self-hosted (transversal)

### Runner Windows para toolchain nativa (Delphi, .NET, etc.)

- **`dcc32.exe` é Windows-only**: não existe Delphi em Linux. Um runner container Linux (`gitea/act_runner:0.6.1` com label `ubuntu-latest:docker://node:20-bullseye`) **nunca** compilará Delphi. Para CI de lib Delphi, o runner **deve** ser `act_runner.exe` nativo no Windows (processo/daemon, não container).
- **Runner label matching silencioso**: Gitea Actions usa labels para roteamento. Se `runs-on: windows-latest` não casa com nenhuma label declarada, o job fica **pendente/sem agendar** silenciosamente (sem erro visível). Verificar labels: `cat .runner` (Windows nativo) ou `docker exec <runner> cat /data/.runner` (container).
- **`container.network` inexistente mata todo job em ~2s**: sintoma é run `failed` com task iniciada e parada em 2s e log `failed to set up container networking: network <nome> not found` (o job container nunca sobe — checkout/setup sequer começam). Medido com a rede apontada sem existir no host (`docker network ls` não listava). **Fix**: apontar para a rede do compose do stack (a que contém o servidor Gitea — validar com `docker network ls` + `docker inspect <gitea>` vendo as redes com alias do servidor) e `docker restart <runner>` (o `.runner` persiste em volume — sem re-registro). **Durabilidade**: edição no writable layer do container morre se ele for recriado — assar no compose/imagem do stack.
- **Gitea token de registro**: `gitea actions generate-runner-token` NÃO funciona dentro do container do runner (`act_runner` não tem o binário `gitea`). Usar a API REST do Gitea ou executar o comando no container do Gitea server (`docker exec devops-gitea ...`).
- **Checklist de provisionamento runner Windows**:
  1. Confirmar toolchain disponível no PATH da máquina (ex.: `<DELPHI_BIN>\dcc32.exe`, onde `<DELPHI_BIN>` é a pasta `bin` da IDE).
  2. Baixar `act_runner.exe` (versão que case com a do Gitea — ex.: 0.6.1 para Gitea 1.22).
  3. Gerar token de registro via API REST (`POST /api/v1/repos/{owner}/{repo}/actions/runners/registration-token`) ou `docker exec devops-gitea gitea actions generate-runner-token`.
  4. Registrar: `act_runner.exe register --instance http://gitea.lan --token <token> --name <nome> --labels windows-latest`.
  5. Rodar como serviço: `act_runner.exe service install` (Windows Service) ou `Start-Process` detached.
  6. Validar: verificar no Gitea UI que o runner aparece com label `windows-latest` e status online.
  7. Testar: push para branch trigger → pipeline dispara → job `windows-latest` é agendado no runner Windows.
- **Caminho do `.runner`**: arquivo gerado automaticamente pelo `act_runner.exe` após registro. Editar manualmente causa re-registro (não recomendado). Contém `id`, `uuid`, `token`, `address`, `labels`.

## Acessibilidade em Rede Local (Binding `0.0.0.0` para Testes Multi-Dispositivo)

- **Binding Explícito em `0.0.0.0` no Compose**: Para que aplicações web e APIs possam ser testadas a partir de outros dispositivos da rede local (smartphones, tablets, notebooks na mesma LAN/Wi-Fi), a publicação de portas no `docker-compose.yml` deve usar explicitamente `0.0.0.0` no host:
  ```yaml
  ports:
    - "0.0.0.0:${PORT:-8080}:8080"
  ```
  *Nunca* amarrar a `127.0.0.1:8080:8080` a menos que seja um serviço estritamente interno e sigiloso de loopback.
- **Escuta no Servidor Web da Aplicação**: A aplicação dentro do container ou processo host deve escutar no host `0.0.0.0` (ex.: `HOST=0.0.0.0` ou `THorse.Listen(8080, '0.0.0.0')`), garantindo tráfego aceito em todas as interfaces de rede físicas e virtuais.
- **Acesso Externo**: O usuário pode acessar via navegador externo em `http://<IP_DA_MAQUINA_HOST>:8080/`.

## Convenção de Nomenclatura Docker (Anti-Colisão Multi-Projeto)

Quando múltiplos projetos ou instâncias coexistem no mesmo host Docker, nomes genéricos geram colisões silenciosas ou falhas de deploy. Adotar a convenção estrita:

| Elemento | Convenção Canônica | Exemplo (`hotelaria`) | Justificativa |
| :--- | :--- | :--- | :--- |
| **Projeto (`name:`)** | `name: <slug>` no topo do compose | `name: hotelaria` | Evita que o Compose V2 use o nome da pasta pai (`docker_default`). |
| **Containers (`container_name:`)** | `<slug>-<serviço>` (kebab-case) | `hotelaria-mysql`, `hotelaria-web` | Nunca genérico (`mysql`, `web`, `app`). Evita colisão com outros bancos. |
| **Imagens (`image:`)** | `<slug>/<serviço>:<tag>` | `hotelaria/web:latest` | Tag identificável no registry e no `docker images`. |
| **Volumes (`volumes:`)** | `<slug>_<recurso>` | `hotelaria_mysql_data` | Impede reaproveitamento acidental de volume de outro projeto. |
| **Redes (`networks:`)** | `<slug>_net` | `hotelaria_net` | Isola o tráfego do projeto sem depender da rede anônima `docker_default`. |

## Deploy Canônico no Host (Zero Dependência de Portainer & Compatibilidade GitHub)

O ecossistema adota deploy nativo direto via Docker Compose sem intermediários proprietários ou webhooks de terceiros:
1. **Zero Dependência de Portainer**: O deploy é executado diretamente pelo job de CD do runner de CI/CD (GitHub Actions ou Gitea Actions) invocando `docker compose -f docker/docker-compose.yml up -d --build --remove-orphans`. O runner acessa o daemon Docker via socket compartilhado (`/var/run/docker.sock`).
2. **100% Compatível com GitHub**: Workflows de CI/CD definidos estritamente sob `.github/workflows/` (suportados de forma drop-in tanto pelo GitHub quanto pelo Gitea Actions).
3. **Pipeline Canônico em 2 Estágios (CI ➔ CD)**:
   - **Estágio 1 (CI - Testes & Build)**: Executa em qualquer `push` ou `pull_request`, rodando a suíte de testes unitários/integrados e validando a construção da imagem OCI.
   - **Estágio 2 (CD - Deploy Nativo)**: Dispara estritamente em `push` nas branches de integração/release (`develop` ou `main`), condicionado ao sucesso estrito do estágio 1 (`needs: [test]`).

## Traefik file provider em bind mount (Windows/Docker Desktop)

- **[GOTCHA]** Com Traefik em modo **file provider** e configuração dinâmica montada por bind mount, alterações no arquivo de rotas podem **não ser recarregadas** automaticamente no Windows/Docker Desktop (eventos de arquivo nem sempre propagam). Sintoma: rota adicionada/alterada continua retornando 404 ou comportamento antigo.
- **Fix**: validar a sintaxe e forçar reload reiniciando o container do Traefik (`docker restart <traefik-container>`). Confirmar com teste de roteamento (ex.: requisição com `Host:` esperado).

## Infisical (self-hosted) + Docker Compose — injeção de segredos

- **Uso**: armazenar segredos de ambiente no vault e injetá-los ao subir o stack, evitando manter valores sensíveis apenas em `.env`.
- **CLI self-hosted**: apontar para a instância com `INFISICAL_API_URL` (ex.: `http(s)://<host>/api`) e autenticar com `infisical login --domain <url-base>` (interativo) ou **Universal Auth** para automação (`infisical login --method=universal-auth --client-id=<id> --client-secret=<secret> --domain <url-base>`).
- **Config por projeto (sem segredos versionados)**: `.infisical.yaml` (`version`, `general.domain`, `secrets-management.project-id`) + `.infisical.json` (`workspaceId`, `defaultEnvironment`, `gitBranchToEnvironmentMapping`) vinculam o repo ao projeto/ambiente padrão; seguros para versionar quando não contêm credenciais.
- **Cadastrar segredos via CLI**: `infisical secrets set "KEY=valor" --env=<env> --projectId=<id>` (a partir de dir com `.infisical.yaml` ou com flags explícitas). Evitar expor valores sensíveis em histórico/shell compartilhado quando possível.
- **Injeção no compose**: `infisical run --env=<env> --projectId=<id> -- docker compose up -d` (injeta variáveis no processo do compose). Alternativa: `infisical export --env=<env> --projectId=<id> --format=dotenv` para gerar/atualizar `.env` e então `docker compose up -d`. Env vars do processo (injetadas) têm precedência sobre valores do `.env` na interpolação do compose.
- **Padrão operacional (wrapper por stack)**: adotar `up-with-infisical.ps1` na raiz do stack (como `bampp`/`gateway`/`edge`) com defaults de `ProjectId/Env/domain/API`, `INFISICAL_API_URL` fallback, validação de CLI/Docker/rede, suporte a Universal Auth via params/env (`INFISICAL_UNIVERSAL_AUTH_CLIENT_ID/SECRET`) e execução de `infisical run --env=$Env --projectId=$ProjectId -- docker compose up -d` + `docker compose ps`. Isso torna "subir lendo do vault" o comando padrão e reduz drift entre stacks.
- **Notas**: segredos são aplicados na criação/inicialização dos containers (variáveis de ambiente das imagens); recriação/rotação exige novo `run`/`export` + `up` (e, conforme o serviço, ajuste de credenciais no próprio banco). `docker compose up -d` direto usa `.env`/defaults locais, não o vault — para fonte única, evitar duplicar segredos sensíveis fora do cofre.

## Deploy CI/CD em Hospedagens Compartilhadas Linux (KingHost / Apache)

Padrões de automação e restrições de firewall para deploy via GitHub Actions em provedores nacionais compartilhados:

- **FTP Chroot Landing Path**: Em contas Linux compartilhadas (KingHost), a raiz da sessão de FTP frequentemente já aterrissa dentro de `/www/` (ou `/public_html/`). Nunca passe `server-dir: /www/` nem `www/` — isso tenta navegar para `/www/www` ou rodar `CWD /`, falhando com `550 /: No such file or directory` e `550 assets: Permission denied`. O destino correto para sincronização da raiz web é `server-dir: ./`.
- **Bloqueio Geográfico de FTP (Runners de Nuvem)**: A KingHost ativa por padrão "Liberar acesso nacional" para o FTP. Como runners do GitHub Actions rodam em datacenters fora do Brasil (Azure `eastus`/`westus`), a conexão é aceita mas comandos de escrita (`MKD`) falham com `550 Permission denied`. No painel em **Gerenciar FTP > Política de IPs**, é mandatório selecionar **"Sem nenhum bloqueio"** para viabilizar pipelines em nuvem.
- **SSH Porta 22 vs Runners Internacionais**: O firewall de borda da KingHost bloqueia tráfego internacional na porta 22 (SSH) por padrão, gerando `Connection timed out` (exit code 255) em runners da nuvem. Conexões nacionais (máquina local, runners self-hosted no Brasil) com chave assimétrica (`ed25519`) funcionam perfeitamente. Para runners em nuvem padrão sem IP fixo aprovado por chamado, o FTP é o canal compatível.
- **Forçar HTTPS via `.htaccess`**: Em servidores Apache compartilhados com Let's Encrypt ativo, forçar HTTPS canônico permanente (301) na raiz do deploy (`apps/landing/.htaccess`):
  ```apache
  RewriteEngine On
  RewriteCond %{HTTPS} off
  RewriteRule ^(.*)$ https://%{HTTP_HOST}%{REQUEST_URI} [L,R=301]
  Options -Indexes
  ```
- **Formulários em Sites Estáticos sem Exposição de Contato Pessoal**: Para landing pages sem backend Node/PHP, nunca exponha telefone/WhatsApp particular em links abertos (`wa.me/`). Utilize formulário assíncrono via `fetch()` para endpoints serverless (ex.: FormSubmit com honeypot anti-spam e template em tabela), enviando diretamente para o e-mail institucional corporativo (`<email>`).
