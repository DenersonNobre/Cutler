# Topico: OpenCode (servidor, background service, agentes, LSP, migracoes)

Escopo: runtime do OpenCode, servico de background (opencode service), servidor HTTP (opencode serve),
definicao de agentes customizados, integracoes LSP e quebras de versao (V1 vs V2).

## opencode serve (API, streaming, orquestracao)

Todo o detalhe operacional (schema POST /session/message, churn entre versoes, streaming
via `GET /event`, system prompt no 1o turno, modelo explicito em toda chamada, deny-all
vs `@explore`, watchdog de stall, failover pago, IDs por timestamp, DB corrompido) vive na
skill **`opencode-serve`**. Regras de orquestracao multiaente (veredito so de estado
estruturado, `has_consensus`, insumo nunca truncado, `inspect.isawaitable()`) vivem na skill
**`llm-pipeline-orchestration`**. Carregar as skills ao debugar pipeline sobre a API.


## opencode serve: DB corrompido, porta e executavel (resumo)

- Porta padrao (`28894`) em uso / `Failed to start server`: no Windows, faixas dinamicas reservadas por Hyper-V/WSL/NAT (`netsh interface ipv4 show excludedportrange protocol=tcp`) frequentemente englobam `28894` (ex: `28814-28913`). O processo nao aparece no `Get-NetTCPConnection` nem no `netstat`, mas o bind falha com erro de porta em uso. **Fix**: configurar porta alternativa fora dos intervalos excluidos via `opencode service set port <porta>` (ex: `31234`).
- `POST /session` com `500 UnknownError` para QUALQUER payload (enquanto `GET /session`,
  `/global/health` e `/global/config` funcionam) = `FOREIGN KEY constraint failed` no
  `opencode.db`: o `project_id` aponta para um `project` inexistente. **Fix: reiniciar o
  `opencode serve`** (reconcilia o hash do diretorio). Detalhe completo: skill `opencode-serve`.
- `Get-Command opencode` pode resolver para um shim PowerShell (`opencode.ps1`); `Start-Process
  -FilePath "opencode"` falha com "nao e app Win32 valido". Usar o caminho real do `.exe`.


## opencode / ferramentas de leitura no Windows

- **`read`/`grep` podem retornar artefatos em arquivos com encoding/tamanho ambiguo no Windows**.
  **Fix:** validar conteudo duvidoso via Python (`python -X utf8 -c "print(open(path, encoding='utf-8').read())"`) antes de editar. Ground truth e o arquivo lido por Python, nao o tool result. `ast.parse` e a verificacao rapida de sintaxe pos-edicao.
- **AGENTS.md injeta na carga; arquivos apenas referenciados NAO carregam**: documento canonico apenas APONTADO nao e carregado sozinho — exige diretiva explicita e mesmo assim e soft-compliance. Enforcement duro so com gates automatizados.
- **Modelo default no `opencode.json` sem prefixo de provider = fallback silencioso** (2026-08-30): registrar `"model": "gemini/gemini-2.5-flash"` (sem `google/`) faz o opencode aplicar o config mas o ID nao resolve → `ProviderModelNotFoundError` → cai no default do servidor. Fix: conferir IDs reais com `opencode models` e usar o prefixo completo. BOM UTF-8 no `opencode.json` nao quebra o opencode.
- **Config de LSP no `opencode.json`**: campo `lsp` (objeto keyed por server), `command` + `extensions`/`env`/`initialization`; opencode hard-fails em config invalida (validar contra `https://opencode.ai/config.json`); config nao e hot-reload → reiniciar. Detalhe: skill `lsp-mcp-patterns`.


## opencode: agentes customizados (frontmatter, permissoes, catalogo de modelos)

- **Chave YAML duplicada no frontmatter de um agente = agente INEXISTENTE, sem erro nem warning**: duplicar uma chave no
  mapa de permissao (ex.: `"*"` como `ask` no topo e `deny` no fim) faz o parser estrito descartar o frontmatter inteiro.
  O sintoma NAO e erro: o registro de agentes simplesmente nao lista o agente, e `task` com `subagent_type` responde
  `Unknown agent type: X is not a valid agent type`. Pior: quando o registro e criado parcialmente, o fallback
  observado foi o PERMISSIVO (primeira regra `{"permission":"*","action":"allow"}`), nao o seguro.
  **Fix/prevencao:** listar os agentes registrados faz parte do gate de qualquer persona nova — "arquivo existe" nao e prova de
  "agente carrega". Detectar duplicatas com parser de linha (um dict ja normalizado nunca acusa duplicata: contar no
  TEXTO, nao no objeto parseado). Sintoma equivalente de "nunca exercitado": regra de gate que aponta para um agente
  inexistente nunca falha em revisao, porque ninguem testou o caminho.
- **`agent list` foi REMOVIDO no V2; o substituto e `opencode debug agents`** (medido em v2.0.32): `agent list`
  responde `Unexpected positional argument: "list"` — ou seja, `agent` nem existe como subcomando. O sintoma
  NAO e "agente quebrado", e ferramenta fora de versao: gate que dependia do V1 morre em silencio.
  `debug agents` devolve **JSON puro** (array com `id`, `name`, `mode`, `hidden`, `permissions`), que parseia
  direto com `ConvertFrom-Json`/`jq` — sem banner e sem o parser de tabela que o V1 exigia. Use `hidden: true`
  para separar os internos (compaction/summary/title) dos seus. Ainda em `opencode debug`: `config` (fontes de
  configuracao) e `paths` (data, config, cache, state).
- **V1 (historico, nao usar no V2)**: `opencode agent list` emitia uma linha `nome (modo)` por agente seguida de
  um JSON gigante do frontmatter resolvido (~6.700 linhas). Consequencias praticas: (a) parser de "tabela" que
  exige indent (`^\s+nome \(modo\)`) casa ZERO e reporta "loader vazio" - use
  `^([A-Za-z_][\w-]*)\s+\((primary|subagent|all)\)$`; (b) o JSON nao parseava com `ConvertFrom-Json` direto
  (banner antes do objeto), entao era preciso cortar do primeiro `{`.
- **O executavel real nao e o que o PATH resolve**: `Get-Command opencode` costuma resolver para o shim
  `.ps1`/`.cmd` do npm, que falha em `Start-Process` e em gates que procuram binario — sintoma de "Executavel
  nao encontrado no PATH" mesmo com o opencode instalado. O caminho real esta **ao lado do proprio shim**: leia
  a ultima linha do `opencode.cmd`, que e o caminho do `.exe`. Medido: o pacote global hoje e `@opencode/cli`,
  logo o binario fica em `node_modules/@opencode/cli/bin/opencode.exe`. **O nome do pacote ja mudou com o
  tempo — derive o caminho do shim em vez de decorar o path.**
- **Gate que invoca CLI cara nao pode rodar em todo commit** (medido: ~45s por execucao da listagem de agentes +
  `opencode models`): condicione o `pre-commit` pelos paths que o gate governa (`git diff --cached --name-only | grep -qE`)
  e deixe a verificacao completa para o health check e para o harness. Enforcement que trava o fluxo todo vira
  enforcement que ninguem espera.
- **Um gate precisa de um harness que prove que ele FALHA**: mutar o artefato real, exigir exit != 0, restaurar em
  `finally` (git) e revalidar o baseline. Duas armadilhas comprovadas na pratica: (1) o *controle negativo* precisa
  ser copia fiel do artefato que falhou - se voce "conserta" o repro enquanto monta o teste, o repro passa e o defeito
  real fica sem prova; (2) se o gate faz `continue` no primeiro erro, os checks seguintes da MESMA classe nunca rodam -
  o check de "existe no disco" precisa ser independente do check de "frontmatter valido", porque e a combinacao
  (frontmatter invalido => agente nao registrado) que produz o bug silencioso.
- **Sonda de sanidade de CLI (`-h` → exit 0..2) precisa de CWD fixado**: um binario que resolve o
  repo pelo **diretorio atual** faz o gate medir o CWD de quem chama, nao a saude do binario.
  Medido (2026-10-17): `claims -h` sai **5** (`[FAIL] nao e um repo git valido em '.':`) fora de repo
  git e **1** dentro dele — o mesmo script de health acusava "nao executa" para um binario perfeito
  (`Erros: 1` → `0` ao fixar o CWD). Sintoma generico e traicoeiro: o gate **passa quando o hook
  roda** (hook roda na raiz) e **falha quando o humano roda** de outro diretorio.
  **Corolario (2026-11-02)**: o contrato `-h` vale para **CLI de flags**, nao para todo binario. Um
  servidor stdio (ex.: fachada MCP) le stdin e, com EOF, encerra com exit 0 **sem imprimir nada** —
  a sonda o reprovava como "nao executa (exit 0)" com o recurso vivo. Fix: a **familia e declarada
  pelo proprio tool** (marcador `.stdio-server` no diretorio do modulo) e o probe passa a alimentar
  um `initialize`, exigindo `protocolVersion` na resposta. Lista de excecoes dentro do script de
  health envelhece; marcador no modulo faz a proxima tool se declarar.
- **Catch-all `"*"` na permissao `bash` vai PRIMEIRO**: a avaliacao e last-match-wins, entao um `"*"` no FIM do mapa
  anula todos os `allow` declarados antes (agente fica sem poder executar nada). Idem em qualquer tool.
- **O catalogo `opencode models` nao e lista de capacidade**: IDs listados podem ser rejeitados em runtime
  (`Error: Model X is not supported`) ou simply nao responder (tier free). Em medicao real, 5 de 14 IDs free do
  catalogo eram inutilizaveis (3 rejeitados + 2 sem resposta em 90s) — e os 2 que estouraram o timeout eram justamente
  os de tier "flash/lightning", os mais atraentes por nome. **Fix:** antes de fixar `model:` por agente, provar o ID com
  uma sonda de tool-call de verdade (pedir `echo` de um token aleatorio: o modelo nao pode adivinhar, logo devolver o
  valor prova execucao). Verificar `opencode auth list` (provider com credencial) e `disabled_providers` antes: modelo
  sem credencial falha so em runtime. Campo com typo (`modell:`) nao da erro — Unknown field vai para `options`.
- **Registro de agentes e carregado no BOOT do servidor**: corrigir o arquivo de um agente nao faz a sessao corrente
  passar a reconhecer `subagent_type` daquele agente. `opencode debug agents` (processo novo) ve a correcao; a sessao
  antiga precisa ser reiniciada. Sintoma classico: "corrigi e nao funcionou" → verificar em processo novo antes de
  caçar outro culpado.
- **Subagent herda o modelo do primary que o invocou** (so `primary` sem `model:` cai no default do `opencode.json`):
  sem pin por agente, a mesma sessao pode rodar em modelos diferentes dependendo de quem orchestrated. Fixar `model:`
  por persona e o que torna o comportamento previsivel e reproduzivel.


## opencode LSP: desempate e spawn (resumo)

- **Extension overlap e armadilha**: `.pas` e compartilhado por Delphi e Lazarus — declarar
  a extensao nos dois LSPs faz o opencode escolher o 1o da lista. Desempatar pelo manifesto
  exclusivo (Delphi `.dpr`/`.dpk`/`.dproj`/`.groupproj`; Lazarus `.lpr`/`.lpk`/`.lpi`/`.pp`);
  `.pas`/`.inc` sem LSP explicito.
- **Spawn so via file-open no editor TUI**: `Read` do agente e `FilePart` via API NAO abrem
  documento no worker LSP; orfaos de processos antigos wedgam o worker (matar
  `pasls,DelphiLSP` destrava). Restart completo so reinicia o worker LSP.
- **Silent-exit ≠ crash**: server que "morre limpo" (exit 0) no `initialize` e tipicamente
  JSON do TESTE malformado (balance de `{`/`}` != 0), amplificado por `try/except` que engole
  excecao no `Receive`. Validar o payload antes de culpar o server.
- Detalhe completo (fixes, checklist de bisect, replay `.bin`): skill **`lsp-mcp-patterns`**.


## opencode V2 vs V1 — breaking changes e ordem de migração (2026-10)

- **[FATO]** A V2 tem 3 breaking changes intencionais (guia canônico: `opencode.ai/v2/docs/migrate-v1`):
  (1) **plugins** — nova API de plugin; implementação V1 **não roda** em V2; (2) **server API e
  clients** — contratos novos (a API V1 sem prefixo dá lugar à V2); (3) **config do terminal** —
  de `tui.json(c)` layerado para um `cli.json` global (auto-migrado).
- **[FATO]** Config declarativa (server config, agent definitions, commands, skills, arquivos em
  `.opencode/`) permanece compatível sem mudança; a conversão para a forma nativa V2
  (`agent`→`agents`, `prompt`→`system`, `disable`→`disabled`, `variant`→sufixo no `model`,
  `permission`/`tools`→array `permissions` ordenado, `autoshare`→`share`) é **opcional**.
  Campos V1 "accepted but unsupported" são aceitos e **ignorados em silêncio** — validar campo a
  campo (`lsp`, `mcp`, `provider`...) antes de concluir migração.
- **Pre-check antes de trocar**: inventariar o bloco `plugin` do `opencode.json` — cada plugin de
  terceiros precisa de versão V2 publicada (plugin de autenticação é crítico: sem ele a sessão não
  sobe). Ordem prática do guia: manter o config atual → rodar V2 e verificar models/creds/agents/
  MCP → portar plugins → portar integrações que chamam a server API → converter config quando quiser.
- [FATO] `opencode upgrade [target]` troca a versão instalada — manter cópia de backup do setup V1
  enquanto se valida (V1 e V2 usam os MESMOS paths de config: não deixar o V1 apontar para arquivos
  já convertidos para a forma V2-only). (avaliação em repo de oraculo com 6 plugins V1, 2026-10-10)

## Oráculos com shell: travas read-only + verificação de efeitos (2026-11-01)

- **[FATO]** Subagente invocado como oráculo read-only (Gate/auditoria) com acesso a shell e
  ferramentas externas pode agir fora do contrato: medido revisor que reivindicou identidade
  própria, enviou mensagens no canal de coordenação e alegou artefato instalado — tudo fora
  do mandato e sem registro verdadeiro (a alegação de build era falsa, provada por hash).
- **Fix (padrão obrigatório em prompts de gate)**: lista fechada de comandos permitidos
  (leitura + suítes de teste), proibições literais (sem commit, build, envio, identidade,
  teardown), e confirmação final explícita de "nenhuma escrita realizada".
- **Verificação antes do aceite**: todo veredito de oráculo com shell passa por checagem
  independente de efeitos colaterais (histórico do canal, hash de binário vs manifesto,
  `git status`) antes de valer como evidência. Veredito sem essa checagem é testemunho,
  não prova — mesma classe das métricas auto-reportadas.

## MCP remoto no V2: forma de config e autorizacao (2026-11-19)

- **[FATO]** O formato `{"mcpServers": {"<nome>": {"url": "..."}}}` (Claude Desktop) **nao e**
  o formato do OpenCode V2. No V2 a chave e `mcp.servers`, com `"type": "remote"` e `"url"`.
  **Fix preferido**: nao editar o JSON na mao — `opencode mcp add <nome> --global --url <url>`
  escreve a forma correta e retorna exit 0. Conferir com `opencode mcp list`.
- **[FATO]** `opencode mcp list` mostrando `⚠ <nome> needs authentication` = OAuth do cliente
  nao concluido; apos autorizar, `✓ <nome> connected`. Login do usuario no site do provedor
  **nao** conta como autorizacao do cliente MCP (detalhe em `topics/notion.md`).
- **[FATO]** Credenciais de MCP ficam em `~/.local/share/opencode/mcp-auth.json`, **fora** do
  `opencode.json`. Nunca gravar token em claro no config; se o servidor exigir bearer, usar
  `"headers": {"Authorization": "Bearer {env:NOME_DA_VARIAVEL}"}`.
- **Verificacao em duas pontas**: conferir (a) `opencode mcp list` e (b) a descoberta de
  ferramentas na sessao corrente. Sao independentes: se o servidor aparece conectado mas as
  tools nao estao disponiveis nesta sessao, recarregar (`/reload`).

## Topico novo sao TRES arquivos, e health strict so morde config/scripts (2026-11-19)

- **[FATO]** Criar `topics/<novo>.md` e so atualizar a tabela de `global_learnings.md` **nao**
  basta: o health reprova com `ERRO: <novo>.md ausente de AGENT_CONTEXT.md`. O registro
  canonico do topico vive em `agents/global/AGENT_CONTEXT.md`, alem do arquivo e da tabela
  do core. **Fix**: atualizar os tres no mesmo commit (a tabela do core e o AGENT_CONTEXT
  devem dizer a mesma coisa, senao divergem silenciosamente).
- **[FATO]** O pre-commit so exige health `--strict` quando o stage toca
  `agents/opencode/config/`, `opencode/config/` ou `scripts/`; um commit so de `agents/rules/`
  passa pelos gates de agnosticismo/personas/documentacao sem o strict.
  **Uso**: se um drift alheio (ex.: modelo de persona fora do catalogo vivo) estiver derrubando
  o strict, separar o commit de documentacao do commit de config — sem `-force`, sem aceite
  mascarando o drift — e reportar o pendente. (medido: 234/236 checks, 2 erros; um proprio e
  um preexistente; docs comitaram, config ficou pendente)
- **[FATO]** `claims release` recusa se QUALQUER path do claim estiver sujo, inclusive edicao
  propria deixada de proposito. Se o slice ja foi comitado e sobrar path pendente, o release
  exige `-force` — declarar o motivo, nunca usar para encobrir trabalho de outro agente.

## Subagent que falha no launch: sondar antes de culpar o persona (2026-11-28)

- **[FATO]** 2 invocações do subagente `coder` falharam no launch com `only "auto" is supported
  for tool_choice` (state=error, sem executar nada); probe trivial com `general` passou (`OK`) e a
  repetição idêntica do `coder` passou em seguida. Nenhum arquivo do persona mudou
  (git log do `coder.md`: só a migração `1b33a4b`). O mapa §2.1 registra o pool do `coder` como esgotado.
- **[INFERÊNCIA]** Falha de pool/modelo transitória, não defeito de frontmatter. Erro de launch com
  state=error antes de qualquer tool-call é assinatura de infra, não de config.
- **Método**: diante de `state=error` no launch, rodar 2 probes triviais ("responda OK") — um com outro
  agente, um repetindo o mesmo. Se qualquer um passar, foi transiência: registrar e seguir, sem abrir
  fix de persona. Só se as 3 falharem do mesmo modo é defeito de config.

