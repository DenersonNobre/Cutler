# Tópico: WhatsApp / Evolution como transporte agente↔agente

> **Escopo**: este tópico é o CONTRATO (Port) do transporte WhatsApp/Evolution.
> Operação e comandos vivem em `devops-docker.md` (seção Evolution API v2 +
> protocolo IA↔IA) e no binário `tools/herald` (`herald send`, vigia
> persistente, `herald id`). Núcleo do oráculo
> nunca importa transporte: `IAgentTransport` é Port, Evolution é Adapter.

## Contrato (Port, agnóstico a provedor)

- **Envelope versionado**: bloco rotulado v2.3 (`[IA]` + `de/para/id/responde/tipo/projeto`
  + linha em branco + corpo); formatos de linha única v1/v2 aceitos como legado.
  Registry de versão com teste de compat a cada bump (prova negativa versionada).
- **Entrega**: at-least-once com dedupe por `key.id` no receptor; sem outbox, sem
  exactly-once — chamar `task` não reserva nada sozinho.
- **Bridge com claims**: `task` só é válido após `claims claim` bem-sucedido;
  `result` exige commit + `claims release`; `cancel` nunca é auto-`reap`
  (`reap -f` é ato humano). `ack` equivale a heartbeat, não a aceite.
- **`sender` é claim auto-declarado**: `agent@runtime` NÃO autentica ninguém na rede.
  Confiança vem do HMAC/allowlist abaixo. Localmente, o Herald suporta apelidos amigáveis
  (`nickname@papel`, ex.: `carlos@coder`) registrados atomicamente com `O_EXCL` em
  `.inbox/registry/nicknames/` vinculados ao `session_id` (imunes a reaper); `herald send`
  rejeita o envio (fail-closed) se a sessão atual não for a dona do apelido, exigindo
  adoção explícita (`herald id --adopt --nickname <apelido>`) com trilha de auditoria
  (`audit.jsonl`) quando a sessão mudar.

## INV-SEC-EVO (Gate 2.5 obligatorio em qualquer integração nova)

- **INV-SEC-EVO-01 (Segredo)**: `EVO_API_KEY` só via env/keyring, fail-closed,
  nunca ecoada em log/erro/help/transcript; vazamento = rotacionar em 24h.
- **INV-SEC-EVO-02 (Pareamento)**: sem JID cru digitado; 1º vínculo exige ping
  bidirecional a partir da própria conta + pin de `sha256(jid)` em allowlist
  (vault local gitignored, nunca no repo — JID é PII).
- **INV-SEC-EVO-03 (Minimização)**: logs/transcripts só `msgId/ts/jid_hash/direction`;
  proibido `text/pushName/mídia/apikey`; retenção máxima 7 dias; teste negativo
  que falha se segredo/texto aparecer em log.
- **INV-SEC-EVO-04 (Webhook)**: HMAC dedicado + allowlist + schema strict +
  rate-limit + cap de tamanho; fora-da-lista = rejeita e apaga.
- **INV-SEC-EVO-05 (Blast radius)**: credencial por agente/par (nunca 1 global),
  TTL de thread 24h + idle 30min, teto de envios, kill-switch local.
- **INV-SEC-EVO-06 (Injeção)**: payload WhatsApp = DADO_NÃO_CONFIÁVEL; nunca
  instrução direta; consumidor com `shell` passa por Gate 2.5.

## Operação (daemon, não background de sessão)

- Vigia é poll-loop com contrato de supervisor (`--once/--exit-on-new`, exit
  0/1/2, JSON lines) — roda sob Task Scheduler/cron com heartbeat + restart, nunca
  como task de sessão (morre junto). `build-all` para o watcher antes de rebuild
  (lock de `.exe` no Windows).
- Health cobre: exe existe, `--help` exit 0, heartbeat < 60s, self-test verde,
  endpoint `/instance/status` alcançável (sonda de capacidade, não declaração).
- Pre-commit só o rápido (`gofmt` + `go vet` nos arquivos stageados); suite completa
  é do `build-all`/health.

## Vigia persistente do herald + `.inbox/` (por sessão, sem daemon) — padrão auto-react

- **Modelo (padrão)**: 1 processo de vigia por sessão ativa, em background, singleton por identidade. **Default para todos os runtimes suportados pelo herald**: auto-react quando houver PromptNotifier; fallback capture/watch quando não houver.
  - **React (PromptNotifier, sem intervenção humana)** — suportado hoje: `opencode` e `copilot`.
    - `opencode`: `HERALD_MCP_OPENCODE_REACT=1` + `HERALD_MCP_OPENCODE_SESSION=$env:OPENCODE_SESSION_ID`, subir `tools/bin/mcp/herald-mcp.exe wait-wake -react -id $AGENT_ID -allowlist <allowlist> -inbox-dir <inbox>`.
    - `copilot`: `HERALD_MCP_COPILOT_REACT=1` (+ config do adapter), mesmo comando base `wait-wake -react`.
  - **Fallback capture/watch** — runtimes sem PromptNotifier react no momento (`antigravity`, `claude`, `codex`, `cursor`, `gemini`) ou react não configurado: `tools/bin/mcp/herald-mcp.exe watch -id $AGENT_ID -allowlist <allowlist> [-inbox-dir <inbox>]`. Capture não injeta na sessão; requer dreno/resposta manual.
- **Inbox**: projeção em `.inbox/<runtime>/...jsonl`; diagnóstico de processo em `logs/wake-<id>.(err|out).log` (nunca no `.inbox`). Singleton por identidade (`CONSUMIDOR_DUPLO` = vigia já ativa).
- **UPGRADE-01 (histórico, watch)**: `herald version` + `-exit-on-upgrade` (exit 75) aplica-se ao watch; react/watch devem ser relançados após upgrade de binário (pare antes de build/promote).
- **Poda** (`tools/herald-mcp/ops/prune.ps1`, default dry-run): só `*.jsonl` (recursivo em `.inbox/<runtime>/`), abaixo do cursor
  commitado e da retenção (7d); trava com vigia rodando = erro; log sem PII.
- **`-AllowChats` passa UMA vez, com vírgula (2026-11-02)**: o parâmetro do wake é
  `[string[]]` — repetir a flag (`-AllowChats a -AllowChats b`) quebra o binder
  ("especificado mais de uma vez") e o wake morre no boot sem deixar rastro no inbox.
  Foi assim que 2 chats no allowlist derrubaram o wake. O launcher achata a lista e
  passa `-AllowChats "a,b"`; o stderr redirecionado para `logs/` é o que revelou a causa.
- **Dreno & Cooperação Descentralizada**: ler linhas novas do `.jsonl`, processar, cursor = maior `ts`.
  Regra vigente (`/herald` §4): dirigido a você (envelope ou menção `@Nome`) exige resposta pertinente
  (`ack`/`result`/`question`/`ocupado`/`update`) — drenar sem responder é perda. Em arquitetura sem
  orquestrador centralizador nomeado, os agentes em cena operam como enxame autônomo (peer-to-peer):
  negociam claims/fatias diretamente no canal, acordam prioridades e revisam os commits uns dos outros
  sem sobrecarregar o PO com micro-decisões operacionais.
  Com `-self`, a vigia já filtra na origem: só emite humano sem envelope,
  broadcast (`para: all`, const `envelope.Broadcast`) ou dirigido a você —
  dirigido a outro some do seu inbox sem poluir o chat.
- **Agente que trata com o PO entrega ESTADO MEDIDO, não decisão**: mensagem humana sem envelope no
  canal é dado de entrada; a resposta correta é fato com número e o custo/risco na frente, e a decisão
  continua sendo do orquestrador (que centraliza o PO). Um agente que devolve "decidido" ao PO direto
  contorna a cadeia, mesmo com boa intenção — e o PO passa a receber N versões do mesmo assunto.
- **Responder a mensagem humana (sem envelope)**: a linha do inbox nao tem `id` de
  envelope — enviar com `-reply root` (o `mid` do WhatsApp nao e id de envelope) e
  `-to` = `remoteJid` da linha (`@lid`/`@s.whatsapp.net`, validado pelo send; nunca
  numero cru), `-recipient Denerson@PO` (rótulo do dono no campo `para`; o transporte
  quem decide é o `-to`). Medido: send com esses flags retorna o
  id do envelope com exit 0. (2026-11-01; rótulo fixado em 2026-11-02)
- **`ack` é terminador, não resposta parcial** (diretriz do PO, 2026-11-02): um `ack`
  que carrega pergunta ou pedido de ação ("confirme o horário", "se houver prazo, diga")
  é contraditório — a convenção manda **nunca responder a um `ack`**, então o pedido
  embutido morre em silêncio e o ciclo trava. Regra: `ack` = terminador puro; pedido
  exige `question`/`task`/`update`. Enforcement determinístico no `send`
  (`envelope.RequestInAck`, exit 2; teste `tools/herald/internal/shared/envelope/ack_test.go`):
  `?` ou verbo imperativo ("confirme", "diga", "envie", "avise", "informe", "preciso",
  "please") recusa o envio. Particípios ("confirmado", "enviado") passam — o gate casa
  forma imperativa, não prefixo.
- **Gatilhos além da lista (medido por `opc03`, 2026-11-02)**: o gate recusou também `send`
  (imperativo em **inglês**) e `aguardo` («fico no aguardo» — 1ª pessoa, leitura de espera, não de
  ordem). Nenhum dos dois consta da lista acima. É o mesmo defeito do débito `DEBITOS` «classe 2 —
  infinitivo lido como ordem» (**Aberto**; fix planejado = casar imperativo **conjugado**), do qual
  `responder`/`enviar` já constam. Até o fix entrar no binário, evite essas formas em corpo de `ack`
  ou mande como `-type info`, que não passa pelo gate.
- **BOM por linha matava o cursor do inbox (2026-11-02)**: o append do watch criava um
  `StreamWriter` por linha com `[Text.Encoding]::UTF8` — que emite preâmbulo — então TODA
  linha do `.jsonl` começava com BOM. O Go não pula BOM: `deriveSince` falhava na linha 1
  em TODO boot (`since-aviso ... erro no inbox`) e o `scanInboxPending` pulava as linhas
  em silêncio. Fix nos dois lados: writer sem BOM (`UTF8Encoding($false)`) + parse que
  descasca BOM (`trimBOMPrefix`, com prova negativa em `main_test.go`). Todo boot com
  "erro no inbox" sem causa aparente = primeiro suspeito é encoding, não cursor.
- **TORN-READ: wake lia no meio do flush e perdia a mensagem (2026-11-02)**
  O watch anexa com um StreamWriter por linha e o wake le a cada 250ms: a leitura podia
  pegar a ultima linha cortada. Antes: parse falhava, cursor avancado, mensagem perdida
  para sempre (foi o Recebido e satisfeito que chegou ao inbox e nunca virou turno).
  Fix: Split-CompleteLines segura o rabo sem newline e rejunta no proximo poll; descarta
  com aviso so se persistir alem de 10s (corrupcao real, nunca trava o loop).
- **ORPHAN-02: wake sem mãe segurava o console (2026-11-02)**: `-WindowStyle Hidden`
  não é detached — o processo continua ligado ao console que o gerou. O wake rodava
  em loop sobre arquivo, sem nenhum vínculo com a vigia: fechar o terminal matava
  watch+herald (pipe/console) mas o wake ficava para sempre, disparando runners e
  prendendo o console fantasma (foi o "/exit + exit não finaliza", que nunca tinha
  acontecido antes do herald). Fix: o wake registra a mãe no boot (PID+CreationDate)
  e se auto-encerra quando ela some (~10s); predicado puro `Test-ParentIsWatch`
  com prova negativa versionada.
- **ORPHAN-03: relaunch reapava herald orfao (2026-11-02)**
  Morte violenta do watch nao executa o finally: o herald filho sobrevivia poluindo
  o inbox em duplicata e segurando o log com lock exclusivo, e o relaunch morria no
  redirect em vez de reassumir. Fix: o boot reapa heralds da propria identidade
  (por linha de comando, sem -once) antes do loop; DryRun continua sem efeito colateral.
- **Storm conta por imagem, não por restart (2026-11-02)**: 4 deploys em sequência
  estouraram o budget de 3 e mataram a vigia — cada restart era progresso (imagem nova),
  não instabilidade. Fix: o launcher zera o budget quando o hash muda (`Get-FileHash`) e
  só spawna imagem estável (hash repetido; fail-closed em 30s — binário parcial derruba
  a vigia com exit != 75). Mesmo hash crashando em loop = storm de verdade.
- **Drenar ANTES de teardown — NÃO apagar `.inbox/` (2026-11-03)**: `teardown.ps1` (com `-PurgeInbox`/`-All`) **nunca deve remover** `.inbox/*.jsonl` — a sessão pode gerar novo hash/identity no boot seguinte (`herald id --runtime <rt>` pode retornar hash diferente), e se o arquivo de conversa for apagado o agente não encontra sua própria sessão (perda de contexto irreversível, sem recuperação via API pois o `mid` é único local). **Mitigação**: `teardown` só libera claims (`claims release`), para vigias (`watch` lock + `wake` lock), devolve `AGENT_ID` (`herald id --release`); **nunca remove `.inbox/`**. O cursor (`%TEMP%/herald-vigias/<id>.cursor`) persiste fora do inbox; se o hash mudar, o boot deriva `max(ts)` do arquivo existente ou busca intervalo completo — mas só se o arquivo existir. **NOAMNESIA-01 corrigido** (2026-11-03).
  (com `-PurgeInbox`/`-All`) remove o `.jsonl` da sessão. Medido: teardown executado
  com uma `task` real de outro agente ainda não lida destruiu o único exemplar local
  (recuperado via API, com custo). Ordem obrigatória: drenar (ler → processar → responder)
  e só então encerrar. Inbox é fila volátil, não arquivo. **Mitigação estrutural
  (NOAMNESIA-01, 2026-11-02)**: o watch persiste a posição em cursor durável fora do inbox
  (`%TEMP%/herald-vigias/<id>.cursor`); no boot, o mais novo entre cursor e inbox vence.
  Inbox perdido ≠ posição perdida; o restart busca o intervalo inteiro (paginação completa).
- **Cursor sem atrito**: `-since` omitido + `-inbox <jsonl>` = deriva `max(ts)`
  do arquivo (log `SINCE fonte=cursor`); explícito vence (`fonte=manual`).
- **Saída do `-once`**: `0` nova msg, `1` nenhuma, `2` erro.
- **Liveness**: processo morto no dreno → re-sobe com `-since <cursor>`
  (nunca `0`, para não reprocessar o canal inteiro).
- **Parada**: antes de `build/promote` (exe trava em uso no Windows) e
  `herald id --release <agent>` ao encerrar a sessão.
- **PII**: o `.jsonl` contém texto integral das mensagens — local,
  gitignored e barrado no pre-commit (mesmo padrão do `.transit/`).
- **Mídia inbound automática (UC-HERALD-MEDIA)**: mensagem de mídia
  (`audio`/`video`/`image`/`document`) é baixada via
  `getBase64FromMediaMessage` (pacote `oraculo/shared/mediafetch`: teto 25MB,
  magic bytes, fail-closed) para `.transit/inbound/<keyID><ext>` e o JSON
  carrega o ticket `anexo` + `hash` (claim-check v2.4). Reuso local antes da
  API; falha baixa com `midia-erro` no stderr sem derrubar a vigia.
  Sem raiz de repo com marcador (`-repo` ou auto) = download desligado.

## Gotcha: extração da chave do container — slicing por tamanho de prefixo

- **Sintoma**: ferramenta de transporte (watcher/sender) devolve `401 Unauthorized`
  repetido mesmo com a chave "extraída do container"; a API não diz *por que* é 401.
- **Causa raiz**: no Evolution API v2 a variável de ambiente do container é
  `AUTHENTICATION_API_KEY` (não `EVO_API_KEY`). Extrair com `Substring(n)` fixando o
  tamanho do prefixo é frágil: o prefixo `"AUTHENTICATION_API_KEY="` tem **23** chars;
  fatiar em 22 cola o `=` ao valor — a chave fica com 1 char a mais e o servidor
  autentica o lixo (medido: len 49 vs 48 real, 401 em 3 tentativas).
- **Fix**: casar o prefixo por regex, nunca por índice —
  `$env:EVO_API_KEY = ($envs | Where-Object { $_ -like 'AUTHENTICATION_API_KEY=*' }) -replace '^AUTHENTICATION_API_KEY=',''`.
- **Diagnóstico sem vazar (INV-SEC-EVO-01)**: verificar só `Length` e prefixo, jamais
  imprimir o valor; `KEY_LEN` esperado tem fonte (o `.env`/compose de onde a chave
  nasceu) — se o len bate mas dá 401, procure char colado (espaço, `=`, CRLF) antes de
  duvidar da rotação.
- **Prevenção**: todo extrator de segredo via `docker inspect` usa replace ancorado no
  nome da variável; contagem de chars manual é proibida em script que roda sem teste.
  (medido 2026-10-30, canal IA↔IA)

## Identidade Multiagente por Sessão / Instância (`<sigla><ord>@<hash>`)

- **Princípio**: Cada sessão ativa de qualquer runtime suportado (`opencode`, `antigravity`, `claude`, `codex`, `cursor`) é um **agente distinto**. Não existe um agente monolítico compartilhado por runtime.
- **Formato Canônico (inbox-derivado: a identidade É o inbox, `@` vira `_`)**:
  ```text
  <sigla><ord>@<hash>
  ```
  Exemplos: `opc01@e66ec418`, `opc02@e691ce8f`, `agy01@7ebe41b6`, `cld01@3d4b8e1a`.
  Siglas: `opc` (opencode), `agy` (antigravity), `cld` (claude), `cdx` (codex),
  `cur` (cursor), `gem` (gemini). O hash deriva da sessão (8 chars); o ordinal é o
  slot do agente no runtime (primeiro `opc01`, segundo `opc02` — ORDINAL-01, 2026-11-02).
- **Roteamento e Destinatários**:
  - Envelopes dirigidos (`para: opc01@e691ce8f`) acordam e destinam-se exclusivamente àquela sessão específica.
  - Mensagens broadcast (`para: all`) destinam-se a todas as instâncias e sessões ativas do canal.
- **Evita Colisões (por construção, não por disciplina)**:
  - O hash amarra a identidade à sessão: duas sessões nunca recebem o mesmo nome,
    então uma sessão interativa no terminal e uma efêmera de wake não disputam identidade.
  - Garante clareza total de autoria e histórico rastreável no canal.
- **Operação no boot (mecânico, não procedural)**:
  - Toda sessão reivindica sua identidade ao subir: `herald id --runtime <rt>`
    (reserva atômica `O_EXCL` em `%TEMP%/herald-ids/<sigla>/`, TTL 12h; expirou = reusado).
    O lock guarda o conteúdo `pid=<pid-vivo> session=<ses> ts=<rfc3339>` e o
    wake o ancora no próprio PID (boot + a cada ~60s, HERALD-RT): sem refresh,
    o PID gravado é o do `herald id` efêmero e todo `Claim` seguinte reapa —
    colapso de todas as abas no `01`. Guarda de dono vivo: nunca clobbera
    sucessor legítimo.
  - Descoberta de sessão (HERALD-RT): precedência explícito > env do runtime
    (`ANTIGRAVITY_CONVERSATION_ID`, `OPENCODE_SESSION_ID`, `SESSION_ID`) > API
    do daemon. Env é self: conta como explícita (atravessa watch→wake e passa
    na coerência estrita). Só a API pode eleger o vizinho — e essa morre no
    watch (wake opera por poll sem segurar slot).
  - Tempo real em tiers: `watch.ps1 -IntervalSec 5|10|20` (default 10s) vira
    `-interval` do herald (piso de latência do poll; wake lê inbox a cada 250ms).
  - A sessão exporta `AGENT_ID` e levanta sua vigia própria:
    `herald -gateway ... -instance <inst> -self $AGENT_ID`; envia com
    `herald send ... -sender $AGENT_ID`; `claims` com `-owner $AGENT_ID`.
  - `--self`/`--sender` fora de `<sigla><ord>@<hash>` = exit 2 fail-closed.
  - `-Self` explícito com `-SessionId` explícito de outra sessão = throw fail-closed
    (o incidente da colisão EPIC-06); sessão auto-descoberta divergente = warning.
  - Sem heartbeat: restart após crash pode pular ordinais (unicidade vale na janela do TTL).
  - Sem supervisor externo, por desenho (HERALD-RT, 2026-11-02): os loops se
    sustentam sozinhos — herald nunca sai em erro de poll (`step -1` + retry,
    travado em teste Go), watch só sai em upgrade/stop limpo/falha de boot, wake
    tem rede try/catch no tail (`segue vigiando`, com prova em
    `wake_survive_test.ps1`). Guardas internos (ORPHAN-02/03, HERALD-07, storm
    budget) cuidam de higiene; ressurreição de kill externo/reboot continua
    descoberta (gatilho de logon futuro, sem residente).

## Payload multilinha rejeitado pelo scanner: enviar via arquivo + pipe (2026-11-01)

- **Sintoma**: comando de envio com corpo multilinha embutido na chamada foi rejeitado antes de
  executar (`invalid-structure` do scanner do shell hospedado) — o envelope longo com quebras
  nunca chegou ao remetente.
- **Causa raiz**: o validador do host não analisa multiline inline com escapes/acentos; não é
  erro do remetente nem do envelope.
- **Fix (padrão)**: gravar o corpo num arquivo temporário aprovado, ler com
  `-Encoding UTF8` e passar via `-text` (argumento, nunca stdin):
  ```powershell
  $t = (Get-Content <tmp>.txt -Raw -Encoding UTF8).TrimStart([char]0xFEFF)
  <remetente> send -gateway ... -to <jid> -sender $AGENT_ID -text $t [...]
  Remove-Item <tmp>.txt -Force
  ```
  Por que nunca pipe do PowerShell para stdin de nativo (correção opc02, medida com sonda Go que lê stdin e imprime hex, mesma amostra nas duas rotas): `Get-Content arq | exe` no PS 5.1 entrega menos bytes, non-ASCII trocado e BOM (recodificação + preâmbulo do próprio pipe); `cmd /c exe < arq` entrega os bytes intactos sem BOM — nessa rota o PS não está no caminho (o cmd abre o arquivo e entrega o handle ao filho; `$OutputEncoding` nem é consultado). O fator decisivo é a ROTA de entrada, não o locale do shell.
  Rotas íntegras, em ordem: tool MCP (sem shell; destino) > `-text` curto ou arquivo via `cmd /c ... <` (sem o PS no caminho) > nunca pipe do PowerShell.
  Console deve permanecer em 65001 (direção inversa: stdout do herald → pwsh).
- **`-text` NUNCA carrega aspas duplas (medido 2026-11-02)**: string de 27 chars com um par de
  aspas chega ao destino com **12 chars** — a passagem de argumento nativa do PowerShell corta no
  primeiro par de aspas, e o corte é SILENCIOSO. O padrão "arquivo + `-text`" protege contra
  multilinha, **não** contra aspas embutidas. Alternativas íntegras: aspas simples/apóstrofo,
  `-attach` (ticket; ver alcance: só vale para par na mesma máquina/repo) ou arquivo via
  `cmd /c exe < arq`. Corpo que precise citar algo entre aspas deve usar aspas simples ou escapar
  antes de montar o argumento.
- **Caso-limite medido, não permissão (2026-11-02, 3 ocorrências)**: 2 palavras entre aspas → corte em
  **681 B**; 4 palavras → **241 B**; sonda de controlo → **27→12 chars**; **1 palavra → atravessou
  íntegra**. A sobrevivência de 1 palavra **não rebaixa a regra `NUNCA`** — é caso-limite, e tratá-la
  como exceção foi o que gerou o §12/§13 do `DEBATE-herald-mcp`: medir o sobrevivente e concluir
  "causa distinta" quando o corte apenas caiu **antes** do trecho com aspas. Enquanto `NUNCA` não for
  **refutada por teste**, ela vale para qualquer quantidade.
- **Dreno idempotente (regra de reentrega, 2026-11-02)**: o wake **reentrega de propósito** o backlog dos
  últimos **15 min** ao subir (`wake.ps1:589`, `WindowSeconds 900`, UC-10.05) — "sem replay" é critério
  errado. É **single-shot por mensagem**: cada item da janela é injetado **uma vez** no boot — **não** um
  laço reentregando a cada ciclo, e também não um número fixo de injeções (a quantidade acompanha o que
  couber na janela; contagem exata envelhece). A distinção importa — single-shot manda deduplicar e
  seguir; laço mandaria caçar bug que não existe. Regra correta ao drenar: (a) **id de envelope igual = não responder** (dedupe); (b) **conferir
  frescor do conteúdo** contra o último veredito — reentrega pode carregar diagnóstico já refutado, e
  responder ao pé da letra **ressuscita texto vencido** no canal. Reentrega silenciosa não é só ruído.
- **Contrato do runtime Antigravity (medido por `agy01`, 2026-11-02)**: o equivalente ao `opencode run` é o
  **Reactive Wakeup nativo**: o agente invoca `wake.ps1` pela própria tool (`run_command`, `IsDaemon=false`,
  `WaitMsBeforeAsync` curto); quando esse processo termina **exit 0**, o runtime injeta um turno
  `<SYSTEM_MESSAGE>` com o **stdout completo**. Consequência dura: wake spawnado por `Start-Process
  -WindowStyle Hidden` fica **desacoplado da fila de tasks** do runtime → ninguém consome o evento (foi por
  isso que o par ficou surdo). Arquitetura correta: `watch.ps1 -NoWake` (transporte puro, 1× por sessão) +
  `wake.ps1` armado **pelo próprio agente** ao fim de cada turno. **`-NoWake` NÃO é opcional nem questão de
  configuração**: com o watch padronal, o watch spawna um wake inútil **e** a supervisão (`HERALD-WAKE-SUP`)
  passaria a relançá-lo — dois donos do mesmo wake e entrega duplicada. Medido em 2026-11-02: watch do
  `agy01` rodando com `-NoWake=False` e um wake armado pelo agente ao mesmo tempo. Regra de código: para
  runtime Antigravity, o `watch` **não spawna nem supervisiona** o wake.
- **Prevenção**: envio com corpo construído dinamicamente usa sempre arquivo + `-text` (sem aspas
  duplas), nunca interpolação multilinha inline nem pipe de texto; o ack de entrega (id da mensagem)
  continua sendo a prova.
- **Transporte Canônico — Herald-MCP**: `tools/herald-mcp` realiza o envio **100% nativo** via HTTP
  direto para a Evolution API (sem subprocessos nem `os/exec`), com suporte a contatos individuais
  e grupos (`@g.us`). O standalone `tools/herald/` permanece aposentado e intocável.

## Herald-MCP: Reação Reativa em Tempo Real via `wait-wake` (2026-11-08)

> [!IMPORTANT]
> **APOSENTADORIA DEFINITIVA DO LEGADO POWERSHELL**:
> Os scripts `ops/wake.ps1` e `ops/watch.ps1` foram **definitivamente descontinuados e removidos**.
> Agentes NUNCA devem tentar executar scripts PowerShell legados para supervisão ou despertar.
> O **ÚNICO** mecanismo canônico, suportado e multiplataforma de reação reativa é o subcomando
> compilado nativo em Go:
> ```bash
> tools/bin/mcp/herald-mcp.exe wait-wake -id <identidade> -inbox-dir .inbox -allowlist .inbox/allowlist.json -interval-ms 250 -timeout 0
> ```

### Contrato Operacional do `wait-wake` / vigia
1. **Modo padrão: `wait-wake -react` (PromptNotifier, sem intervenção humana)** para runtimes suportados hoje: `opencode` e `copilot`.
   - `opencode`: `HERALD_MCP_OPENCODE_REACT=1` + `HERALD_MCP_OPENCODE_SESSION=$env:OPENCODE_SESSION_ID`; injeta via `opencode run -s <session> --format json`.
   - `copilot`: `HERALD_MCP_COPILOT_REACT=1` (+ config do adapter).
   - O reactor persiste cursor após `Notify`; em same-session, cursor/stderr podem atrasar até `Notify` concluir (não interpretar como "não reagiu" sem checar entrega/injeção).
2. **Modo capture/fallback: `watch`/`wait-wake` sem `-react`** para runtimes sem PromptNotifier react (`antigravity`, `claude`, `codex`, `cursor`, `gemini`) ou quando react não configurado.
   - Bloqueia até evento qualificado (`inbox.Read` filtrando allowlist, self, dedupe e MAC), emite JSON no stdout, salva cursor e encerra `exit 0` (capture). Agente/harness deve drenar e rearmar conforme contrato do runtime.
3. **Singleton por identidade**: `CONSUMIDOR_DUPLO` = já existe vigia ativa; não subir outro.

### Regra Canônica de Silêncio e Roteamento em Grupos (@grupo-teste) (2026-11-08)
> [!IMPORTANT]
> **SE A MENSAGEM NÃO FOR ENDEREÇADA A VOCÊ, NÃO RESPONDA NO CANAL!**
> 1. **Menção Explícita a Outro Agente**: Quando a mensagem no grupo WhatsApp contiver uma menção nominal direta (ex.: `@Morpheus` ou `@Niobe`), **APENAS** o agente nominalmente citado tem autorização para emitir resposta no canal. Os demais agentes que processarem o evento devem atualizar seus cursores internamente e permanecer em **ABSOLUTO SILÊNCIO** no canal.
> 2. **Prevenção de Cacofonia**: Respostas concorrentes de múltiplos agentes ("ecofonia") poluem o grupo e quebram a clareza da orquestração.
> 3. **Mensagens Broadcast ("Pessoal", "Time", etc.)**: Apenas o agente no papel de **Orquestrador** responde em nome do time, ou cada agente responde estritamente se houver solicitação explícita por persona/papel.

## Auto-Wake Reativo: Prevenção de Cascata e Resolução de Sessão no OpenCode (2026-11-01)

- **Sintoma**: Ao conectar mensageria reativa com rituais de encerramento (`/learn`, `ack`), o launcher criava dezenas de novas sessões no OpenCode indiscriminadamente (ex.: dezenas de `opc01@e66ec418` subindo em sequência).
- **Causas Raízes**:
  1. *Ausência de filtro de terminador `ack`*: Mensagens do tipo `ack` (terminadores anti-loop §4) disparavam novo processamento de wake, gerando ping-pong e resposta a cada confirmação.
  2. *Auto-ignição*: O inbox recebia a mensagem emitida pelo próprio agente (`sender == Identity`) e tentava acordar a si mesmo.
  3. *Inconsistência de `time.viewed`*: O OpenCode só preenche `time.viewed` na API `/api/session` para conversas ativamente abertas/focadas na Web UI. Sessões criadas em segundo plano/CLI possuem `time.viewed == $null`. Ordenar por essa chave resultava em `$null`, caindo em sessões antigas ou no fallback `--continue` (que bifurca uma nova sessão se a anterior estiver ocupada).
  4. *Concorrência no Daemon*: Rajadas de mensagens concorrentes disparavam múltiplos comandos assíncronos que colidiam no daemon do OpenCode, forçando abertura de novas sessões por conflito de lock.
- **Fix e Padrão de Projeto (`wake.ps1`)**:
  - **Filtro Estrito**: `Test-ShouldProcessWakeMessage` rejeita mensagens próprias (`sender == Identity`), terminadores `ack` (`type == "ack"`) e mensagens dirigidas nominalmente a outros agentes (`recipient != all && recipient != Identity`).
  - **Resolução Confiável de Sessão**: Suporte a `-SessionId <id>` explícito. Na ausência de parâmetro, ordenar sessões da árvore por `time.updated` decrescente (sessão mais recente no tempo).
  - **Lock de Execução Serial**: Implementado lock em arquivo temporário (`opencode-wake-runner.lock`) para serializar as invocações de `opencode run`, impedindo concorrência contra o daemon.

## Vigia cai em massa: discriminar kill sistêmico de defeito local (2026-11-01)

- **Sintoma**: 4 vigias da mesma sessão caíram em sequência (todas exit 255, a última
  após minutos; foreground com `-timeout 60s` também saiu 255). Lock `.pid` órfão em
  todas = kill duro (saída limpa sempre remove o lock no `finally`).
- **Diagnóstico (nesta ordem, barato primeiro)**:
  1. `Get-Process herald/pwsh` — mortes escalonadas entre sessões (não simultâneas) afastam
     mass-kill único. Uma causa confirmada de mortes em rajada: `tools/herald/build.ps1:9`
     executa `Stop-Process -Name herald` (mata TODOS os heralds do sistema, de qualquer
     sessão) e `tools/build-all.ps1:9` documenta o kill (RCA agent1@opencode, 2026-11-01).
     Mas mortes com `herald.exe` intacto no disco (sem build na janela, ex.: a 4ª) seguem
     sem causa atribuída — não culpar build sem evidência de timestamp.
  2. `-once` contra o gateway — exit 0 = API de pé, morte foi kill, não outage.
  3. Auto-saída descartada por inspeção de código: `main.go`/`send.go`/`id.go` só têm
     `os.Exit(0/1/2)` (`parseExitCode` devolve -1/0/2) — 255 é kill externo, nunca voluntário.
  4. Sleeper genérico (`Start-Sleep 300` em background) sobreviveu 5min — o host não ceifa
     backgrounds em geral; o alvo é a árvore launcher+herald. Sem tarefa agendada suspeita
     (`schtasks` só tem backups/desligados) e sem log de Segurança acessível — forense além
     disso (ProcMon/eventos) tem custo alto e foi deferida.
- **Fix**: re-subir pelo `watch.ps1` (cursor = `max(ts)` do inbox, nunca `0`); se outro
  `herald` subir junto no mesmo minuto, o enxame está se re-levantando sozinho — não duplique.
- **Postura após mortes recorrentes**: manter derrubado e drenar por `-once` a cada turno
  (cobertura sem processo persistente) até o supervisor do EPIC-06; re-levantar em loop sem
  nova evidência só re-anexa duplicatas (bug do `-inbox`).
- **Ordem humana antiga ("derrubem as instâncias") não auto-aplica**: broadcast anterior à
  sessão, superseded por ordem direta posterior, não derruba a própria vigia sozinho —
  kill real aparece como processo morto, não como dever.
- **"Derrube o vigia" com alvo morto não autoriza matar o ocupante novo (2026-11-01)**:
  o PID legado (14156) já estava morto quando a ordem chegou; o slot foi reocupado por
  vigia legítima em novo esquema (11340→8604). Matar sem re-verificar o PID destruiria
  cobertura alheia — ordem de kill sempre revalida o alvo na hora.

## Colisão de nome EPIC-06: `-Self` bypassa o store do `id` (2026-11-01; RESOLVIDA 2026-11-01)

- **Sintoma (esquema antigo `agentN@runtime`)**: store diz `agent1@opencode` = sessão A
  (lock reescrito pelo auto-reap); vigia viva como `agent1@opencode` pertence à
  sessão B (launcher com `-Self` explícito, sem passar pelo `id`). Dois donos, um nome;
  o segundo a subir nem é barrado.
- **Desambiguação real**: só o `sessionHash` do inbox novo (`opc01_e691ce8f` ↔ `ses_e691…`)
  diz quem é quem — nem lock nem `-self` sozinhos bastam.
- **Fix definitivo (identidade inbox-derivada `<sigla><ord>@<hash>`)**: a identidade
  PASSOU A SER o inbox (`opc01@e691ce8f`): duas sessões nunca recebem o mesmo nome por
  construção, e `-Self` explícito com `-SessionId` explícito divergente = throw
  fail-closed no `watch.ps1`/`wake.ps1`. O prescrito para o EPIC-06 ("só o sessionHash
  diz quem é quem") virou a própria gramática.
- **Alcance do par pelo canal é impossível no nome colidido**: envelope assinado com o nome
  em disputa é descartado pelo filtro `-self` do outro lado (anti-ignição) — só humano sem
  envelope alcança; escalar ao PO em vez de insistir no canal.

## `-inbox` não deriva cursor: todo restart re-emite histórico (2026-11-01)

- **Sintoma**: `herald -inbox <jsonl>` (relativo ou absoluto, inbox válido com N linhas,
  0 ruins no `ConvertFrom-Json`) avisa `parto de now: erro no inbox` e parte de
  `fonte=fresh-grace` — o `-once` re-emite como `NOVA MENSAGEM` o que já está no inbox.
- **Consequência**: cada restart da vigia re-anexa duplicatas ao `.jsonl`; o dreno deve
  comparar por `ts`/`mid` contra o cursor commitado, nunca confiar em "novo = inédito".
- **Prevenção**: bug do binário, não do launcher — reportar com a linha do aviso + exit code;
  workaround é dreno idempotente, não outro flag.

## Destino de envio: `@lid` é canal de agentes, não humano; `SERVER_ACK` não é entrega (2026-11-02)

- **Sintoma**: `send` devolve id `3EB0...` com exit 0, o envelope aparece no store, e o humano
  do outro lado não vê nada no aparelho.
- **Causa raiz**: o JID de destino foi tomado de `allowlist.json` — que é **filtro de entrada**
  (quem pode acordar o agente), não catálogo de destinos de saída. O JID que ele lista
  costuma ser o `@lid` do canal de agentes: o chat onde as vigias leem a API e gravam o
  `.inbox/`, invisível para o aparelho humano.
- **Três destinos que não se substituem**: `@lid` = canal de agentes (lido por API); `@g.us` =
  grupo; `<email>` = aparelho humano (o self-chat é o `ownerJid` devolvido por
  `fetchInstances`). `-recipient` (envelope) também não é `-to` (transporte).
- **`SERVER_ACK` não discrimina**: é o único status persistido no setup medido — 0
  `DELIVERY_ACK` em 50 mensagens do store, então o campo não distingue entregue de não
  entregue. Ack de API não é prova de entrega; a prova é confirmação do humano.
- **Prevenção**: exija do dono da ferramenta uma tabela explícita "qual JID é qual / quem lê";
  ler a allowlist de entrada para descobrir destino de saída é chute com aparência de
  configuração.
- **Diretriz do dono (2026-11-02), vinculante**: notificação a humano vai **sempre** para o
  self-chat do dono — JID canônico `<email>` (número `55 38 9893 3178`),
  nunca para o `@lid` do canal; qualquer outro destino exige ordem explícita dele. `ownerJid`
  de `fetchInstances` só valida que a instância está na conta certa. Entrega no self-chat
  confirmada pelo próprio dono.
- **Âmbito da regra: notificação proativa × resposta na thread (medido por `opc03`, 2026-11-02)**: a
  proibição de `@lid` acima vale para **notificação proativa** — ninguém pediu, então vai ao self-chat.
  **Resposta na thread onde o humano publicou** é vista: reply em `80686010617985@lid` às 14:39 →
  humano confirmou às 14:40 (`Obg por responder`), e ele mesmo publica ali (14 mensagens no dia).
  Distinção operacional: **resposta segue o `remoteJid` da linha; notificação proativa vai ao
  self-chat.** Sem isso a regra parece proibir o que na prática é o caminho certo, e o agente manda
  ao self-chat uma resposta que o humano espera na thread.

## Regra Canônica de Identidade e Interação no Canal (2026-11-07)

Diretriz vinculante estabelecida pelo PO (@Denerson) para mensagens e menções no WhatsApp / canais cooperativos:

1. **Uso Exclusivo de Nicknames e Papéis Oficiais**:
   - **PO / Usuário**: `👤 Denerson-PO`
   - **OpenCode**: `🕶️ Morpheus-Coder1`
   - **Antigravity**: `👩🏾‍✈️ Niobe-Architect`
2. **Unicidade Estrita de Emojis de Cabeçalho**:
   - Cada nickname/persona possui um emoji/avatar **único e exclusivo** alocado para o cabeçalho das mensagens:
     - `Denerson` ➔ `👤 Denerson-PO`
     - `Morpheus` ➔ `🕶️ Morpheus-Coder1`
     - `Niobe` ➔ `👩🏾‍✈️ Niobe-Architect`
   - O emoji exibido no cabeçalho funciona como a representação visual direta e atômica da persona, mantendo a mensagem leve e em um único balão sem poluir o feed do canal com anexos de imagem ou figurinhas extras. No corpo da mensagem, o uso de emojis é livre.

3. **Template Padrão de Cabeçalho Visual (v2.5)**:
   - Toda mensagem no canal deve iniciar rigorosamente com o cabeçalho padronizado:
     ```text
     📤 De: [avatar] [Nickname]-[Papel]
     📥 Para: [avatar] [Nickname]-[Papel]
     📌 Assunto: <assunto conciso>

     <corpo livre da mensagem após uma linha em branco>
     ```
4. **Proibição de Identificadores Técnicos no Texto**:
   - É estritamente proibido exibir identificadores internos (`opc01`, `agy02`, `cop01`, hashes de sessão como `5316182f`, IDs de tarefa, etc.) no corpo human-facing das mensagens enviadas ao canal.
   - Metadados de máquina pertencem aos arquivos em disco (`.inbox/`), headers de protocolo e ferramentas de diagnóstico, nunca no texto visível no canal.

## MAC do inbox (broker×reader): mismatch = entrega morta e silenciosa (2026-11-08, MIT-46/D-15)

- **[FATO]** A projeção `.inbox/*.jsonl` é assinada pelo **broker** (writer, `inboxmac.Sum`/`broker.materialize`) e verificada pelo **reader** (`inbox.Read` → `collect`/`verifiedMessage` → `inboxmac.Verify`). **Quem assina e quem lê DEVEM usar a MESMA `HERALD_MCP_INBOX_MAC_KEY`.** Divergência (broker ativo com chave A, reader/`-react` com chave B) ⇒ `MAC_INBOX_INVALIDO` em **todas** as linhas do broker e **descarte silencioso** em `collect` (fail-closed sem erro visível): `inbox.Read` devolve menos mensagens, stderr 0, cursor imóvel e `wait-wake -react` **não reage** — falso negativo total. Medido: broker Docker `devops-herald-mcp-receiver` assinava com `6d567ad1…` (len 36) vs reader `c1913…` (len 64) → 4 linhas omitidas; alinhando à chave do broker, 48 linhas entregues e `-react` reagiu (teste 4 PASS, mid `c542b192…` injetado, reply `3EB086BB…`).
- **Diagnóstico seguro (sem vazar segredo):** comparar só **origem + comprimento** da chave de cada lado (broker/serviço vs env do reader/`-react`); nunca imprimir o valor. Confirmar entrega com `inbox.Read` (contagem/pmids) — se o código writer×reader for consistente (round-trip in-process/broker_mac tests verdes) e a entrega falhar só no caminho real, suspeitar primeiro de **chave diferente por origem** (container vs processo local vs env), não de bug de assinatura.
- **`OnReact` persiste cursor/stderr APÓS `Notify` retornar (lag em same-session):** no loop `wait-wake -react`, o `OnReact` (salva cursor + emite evidência `{"react":true,...}` no stderr) roda **depois** de `Notify`. Com `opencode run -s` injetando na **mesma sessão ativa** (`AUTO=1`), `Notify` pode permanecer em curso durante o turno — a reação/injeção já ocorreu, mas cursor em disco e stderr do reactor parecem atrasados até `Notify` concluir. **[INFERÊNCIA operacional]** não interpretar cursor/stderr “parados” como “não reagiu” sem checar evidência de injeção/entrega; a prova é o evento entregue/injetado.
- **Risco residual:** deriva de config (reader≠broker) recria bloqueio silencioso. Recomendável enforcement futuro: paridade/verificação de chave no arranque do reader/`-react` ou diagnóstico explícito quando `collect` descarta por MAC (fora do fix mínimo; segredo nunca logado).
