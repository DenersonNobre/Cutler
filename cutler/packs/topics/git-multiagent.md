# Topico: Git em Ambientes Concorrentes e Multi-Agente

Escopo: operacoes de Git, contencao de index em working tree compartilhado, governanca de claims,
preencao de deadlocks de sandbox, limites de repositorios, saneamento de remotes/refs e estrategia
de branching em trunk-based.

## Estratégia de Branches (Trunk-Based, canônico)

- **Trunk único**: `main` é a única branch integrada/canônica. Deve permanecer permanentemente verde
  (gates e testes antes de integração/push autorizado).
- **Branches intermediárias de longa duração descontinuadas**: `develop`, `integration` permanente ou
  equivalentes **não fazem parte** do modelo canônico; não criar nem manter fluxos dependentes delas.
- **Branches efêmeras (fatias curtas)**:
  - `feat/<epic-ou-slice>-<slug>` (ex.: `feat/EPIC-09-worktrees-versionamento`, `feat/UC-09.01-trunk-based`)
    — vida útil máxima **48h**; integrar na `main` em fatias pequenas e remover após merge/integração.
  - `fix/<slug>` (ex.: `fix/claim-paths-overlap`) — vida útil máxima **4h**; correção pontual com
    integração rápida na `main`.
  - `support/vX.Y` — apenas quando houver necessidade real de manutenção/backport de versão suportada
    (vida útil sob demanda, controlada por política de release).
- **Nomenclatura**: `kebab-case`, sem espaços/acentos; incluir identificador de épico/UC quando aplicável.
- **Código incompleto**: usar *feature flags*/toggles declarativos (ou mecanismo reversível equivalente),
  nunca branch intermediária de longa duração.
- **Integração**: preferir commits/fatias atômicos e integração frequente na `main`; rebase/force-push
  seguem as restrições de `workflow_rules.md` (nunca em branch publicada sem autorização explícita).

## Git

- **`git update-index --assume-unchanged` (`h` em `git ls-files -v`) esconde DELEÇÃO do `git status`**: arquivo tracked apagado do disco não aparece como ` D` enquanto o bit estiver setado — o status mente "limpo" e só revela após `git update-index --no-assume-unchanged <path>`. Medido em checkout gerenciado por ferramenta (Puro marca `bin/internal/*` e shims como assume-unchanged; deleção externa ficou invisível até limpar o flag). **Diagnóstico barato**: `git ls-files -v <dir> | Select-String '^h'` lista os mascarados; `skip-worktree` (`S`, mesma saída) tem o mesmo efeito de invisibilidade — o bit explica o sintoma, não a intenção.
- **`git filter-repo` remove o remote origin automaticamente** — re-adicionar apos o filtro; usar branch `backup-pre-cleanup` + force push `--all`.
- **Lockfile de ferramenta com estado local mutavel** (ex.: `agents/.skill-lock.json`, `lastSelectedAgents`, escrito pela CLI `npx skills`): `git update-index --skip-worktree <arquivo>` mantem o arquivo versionado mas ignora as mutacoes locais — zero churn de commits sem perder o arquivo. Verificar estado com `git ls-files -v` (`S` = skip-worktree). Reaplicar em maquinas novas (o `setup-machine.ps1` reaplica apos o clone).
- **`git add -A` e footgun com untracked**: pode stagear arquivos nao intencionais (ex.: secrets em pastas novas). Padrao de commit seguro: `git add -u` (so trackeados) + abortar se `git ls-files --others --exclude-standard` nao for vazio (e o criterio do `auto-backup.ps1`).
- **Outro agente no MESMO working tree inverte o padrao acima**: com um agente concorrente commitando no mesmo repositorio, `git add -u` deixa de ser seguro e vira o footgun — ele stageia os *tracked* modificados pelo OUTRO agente (sintoma classico: ` M lib/app/app_router.dart` que nao e seu aparecendo no seu commit, e o commit alheio "desaparecendo" do `git status`). **Fix: stage sempre por path explicito** (`git add <path> <path>`, nunca `-A` nem `-u`) e rodar `git status --short` de novo IMEDIATAMENTE antes do commit, porque a janela entre o stage e o commit é onde o outro agente pode commitar por baixo (sintoma: `git commit` inclui arquivos que voce nem chegou a ver no `git diff --cached`). Corolario: analyze/lint/test vermelho num path que nao e do seu slice **nao se corrige** — filtra-se o path para provar que e externo (`flutter analyze lib/meu/modulo test/unit/meu`) e registra-se no laudo; "arrumar" o arquivo alheio cria conflito de merge e viola o slice.
- **O INVERSO do mesmo footgun: seu arquivo ja foi commitado pelo outro agente, e `git status` NAO mostra nada.** A regra acima protege contra stagear arquivo alheio; esta protege contra o outro caso real, que e silencioso: o agente concorrente rodou `git add -A` e levou uma edicao sua para o commit dele. Sintoma: voce faz `git add <seu path>` e o path **nao aparece nem no `git status --short` nem no `git diff --cached`** — o commit sai verde, a suite passa, e so quando voce compara com a lista do que a task deveria ter entregue percebe que o slice ficou partido em dois commits. **Deteccao** (barata, rode depois do stage e antes do commit): `git log --oneline -2 -- <seu path>` — se o commit mais recente NAO e o seu e o arquivo sumiu do status, ele foi varrido. **Fix**: nao tente reescrever o commit alheio (working tree compartilhado, outro agente pode estar no meio da operacao) — conserte o REGISTRO no seu commit (doc de plano/epico dizendo que a atomicidade foi quebrada e em que commit a parte ficou) e siga. Regra dura que evita tudo: em arvore compartilhada, o agente que faz stage amplo esta errado; o seu unico dever e nunca amplifier o dano e deixar o fato escrito.
- **`git commit --amend` nao e' "so o meu commit": ele grava o INDEX INTEIRO, inclusive o que o outro agente acabou de stagear.** Medido em arvore compartilhada (2026-10-24): o agente A commitou so o proprio arquivo e, minutos depois, rodou `--amend` para ajustar a mensagem; no intervalo o agente B fez `git add` em 7 paths, e o amend os levou todos para o commit de A (`8 files changed`) — o trabalho alheio saiu do `git status` e a autoria ficou errada. **Deteccao**: `git show --stat HEAD` depois de QUALQUER `--amend`; a lista de arquivos tem de ser a que voce stageou. **Fix, sem perda**: `git reset --soft HEAD~1` (desfaz o commit e devolve tudo ao index — nada se perde), `git restore --staged <paths alheios>`, recommitar so o seu path; o conteudo alheio volta intacto ao working tree. Nao re-stageie por conta propria se o outro agente estava a meio de um commit: devolver ao estado "modified" ja e' menos dano que qualquer suposicao. **Prevencao**: em arvore compartilhada `--amend` e' proibido pelo mesmo motivo que `git add -A` — os dois operam no index COMUM, nao no "seu" stage.
- **Branch de PR mergeada permanece localmente**: apos merge com `delete_branch_after_merge`, a branch local continua existindo e commits novos caem nela (orca no remoto). Sintoma: commit "some" do remote, e o `git status` fica na branch errada. Fix: antes de commitar trabalho novo, conferir a branch atual (`git branch --show-current`); se ja caiu na branch orca, mover via `git checkout develop && git reset --hard origin/develop && git cherry-pick <sha>`. `git reset --hard origin/develop` e necessario quando o local esta atras e a merge em PR criou commits divergentes.
- **`git mv A B C dest/` e atomico na validacao**: se QUALQUER fonte nao estiver rastreada (`fatal: not under version control`) o lote INTEIRO aborta e nada move. Misturar rastreados com untracked num unico comando nao funciona — separar `git mv` (rastreados) de `Move-Item` (untracked). E como costuma vir encadeado com `&&`, a falha tambem impede os comandos seguintes da linha.
- **NAO se re-inclui conteudo dentro de um diretorio gitignored como um todo**: `/Deploy/` (com barra final) ignora o diretorio inteiro e o git nao desce nele — uma unica regra `!/Deploy/migrations/` posterior NAO funciona. Para versionar apenas um subconjunto de um output dir: (a) trocar a regra do diretorio por `/<dir>/*` (ignorar so os filhos diretos, o dir continua rastreavel) e (b) negar o subdiretorio com `!/<dir>/<sub>/`. Vale para assets que sao INSUMO declarativo (migrations .ini/.sql de schema, templates) vivendo sob pasta de build/output: versionar sem `git add -f`. (app com migrations em dir de build, 2026-09-08)
- **Windows + git: casing do disco vs casing do indice — regra empirica por operacao**: o indice do git grava `solution/` minusculo (core.ignorecase) mesmo com a pasta `Solution/` no disco. Regras: (1) **TRACKED** — `git add` e a FONTE de `git mv` usam o casing do INDICE (`solution/...`); o `git mv` com casing do disco falha com `not under version control`. (2) **UNTRACKED NOVO** — `git add` precisa do casing EXATO do disco (`Solution/...`); minusculo falha silenciosamente (o add "passa" mas nada e stagedado) e o commit sai incompleto (arquivos novos fora do commit). (3) Caminho canonico em `git status` e sempre o do indice. Prevencao: antes de add/mv, rodar `git status --short` e copiar o case literal; e `git status` limpo apos todo commit (sintoma de add mal-cased = untracked restante). (refatoração com git casing Windows, 2026-09-14)
- **Git NAO serve como armazenamento de snapshot binário recorrente**: "manter o ultimo snapshot" na working tree NAO limita o repo — cada commit novo adiciona um blob permanente ao historico (1 copia por execucao acumula pra sempre no historico de todo clone/CI). Git nao tem retencao; recomprimir historico exige reescrever + force-push em todos os remotes. Para backups recorrentes, manter o artefato fora do repo versionado (gitignore) ou publicar como **Release asset** (limite de 2GB) — nunca commitar. (stack docker self-hosted, 2026-09-22)
- **Hard limit de push por arquivo no GitHub = 100MB**: `git push` de um arquivo >100MB e rejeitado com erro de "large file". O limite de arquivo de Release asset e 2GB — para distribuir binarios grandes, Release asset (ou Git LFS, com quota propria), nao commit no git. (stack docker self-hosted, 2026-09-22)
- **`.gitattributes` (`text=auto`/`eol=lf`) normaliza EOL no INDEX, nao na working tree**: arquivo com CRLF misto na arvore emite `warning: CRLF will be replaced by LF the next time Git touches it` no `git add` e **ainda assim stageia diff minimo** (o blob do `HEAD` ja era LF). O aviso NAO significa "arquivo inteiro reescrito": prove com `git diff --cached --numstat` **antes** do commit em vez de assumir — ou de descartar o `add` por medo do diff gigante (medido: arquivo com 431 CRLF em 453 linhas -> numstat `1 0`). (repo Windows com `.gitattributes`, 2026-10-17)
- **Remote https sem credencial cacheada falha no shell nao-interativo**: `git fetch`/`push` cujo helper (`credential.helper`, muitas vezes herdado do gitconfig de **sistema** e invisivel em `--get --local/--global`) nao tem credencial para o host tenta **abrir GUI** e morre com `could not read Username for 'https://...': No such file or directory` + `failed to execute prompt script`. (medido: a GUI ainda crashou por `DllNotFoundException: libSkiaSharp`, mas sem TTY o desfecho e' o mesmo). **Agente:** credencial ausente = fail-fast e reportar — nunca autenticacao interativa, nunca embutir senha/token na URL do remote (vaza em qualquer `git remote -v`; se estiver la, rotacionar o token). E `git fetch --all` **encobre** o remote que falhou: verifique **por remote** (`git ls-remote <remote>`, exit code) antes de concluir divergencia — ou sucesso. (Windows, 2026-10-17)
- **Push concorrente entre a sonda e o push: `ahead N` virou `up-to-date` sem acao propria** — `git status -sb` dizia `ahead 17` e `git ls-remote` mostrava o remoto 17 atras; minutos depois, sem nenhum push proprio, novo `git ls-remote` mostrava remoto = HEAD e os pushes retornaram `Everything up-to-date` (exit 0). Mecanismo: outro agente/sessao pushou no intervalo — `ls-remote` le o servidor, entao nao era cache stale. **Regra**: re-rodar `git ls-remote <remote> <branch>` IMEDIATAMENTE antes de cada push e comparar com o HEAD; se o remoto avancou sozinho, o push e no-op idempotente (seguro de rodar) e o laudo registra "push concorrente antecipou-se; meus pushes foram no-op" — nunca alegar autoria de commits que ja estavam no remoto. (2026-11-01)
- **Refs penduradas em object store compartilhado (`objects/info/alternates`) + `gc` no mirror**: sintoma `fatal: missing object <sha> for refs/remotes/<remote>/<branch>` em qualquer comando que enumere refs (`git for-each-ref`, `git log --all`) — e o detalhe que engana: **a enumeracao TRUNCA**. Um repo que "tinha 50 refs" tinha 956: o `fatal` aborta a listagem na primeira ref quebrada, entao o numero contado mede a corrupcao, nao o repo. Mecanismo: o consumidor guarda as refs no proprio `.git/refs`, os objetos vivem no mirror via alternates; um `gc --prune` no mirror (cujas refs proprias nao cobrem as branches extras que o consumidor buscou com `+refs/heads/*:refs/remotes/origin/*`) poda os objetos alcancaveis somente por aquelas refs. **Diagnostico preciso e barato** (sem `fsck`): `git for-each-ref --format='%(refname) %(objectname)'` -> jogar os SHAs em `git cat-file --batch-check` -> toda linha `<sha> missing` e uma ref pendurada. **Fix**: `git update-ref -d <ref>` em cada uma (zero rede, zero disco). **Nao** use `git fetch --prune` para consertar: se a branch sumiu do upstream (`git ls-remote --heads <remote>`), nao existe objeto a baixar — o fetch nao restaura nada e o `--prune` apagaria a mesma ref pagando rede. Grave nome+sha das refs removidas **antes** de apagar (o ponteiro e lixo; o sha e a unica informacao ali) e revalide com o MESMO comando que falhava. **Prevencao**: refspec do consumidor so com o que ele usa (`+refs/tags/*:refs/tags/*` + a branch de trabalho) — rastrear 900 heads de um repo grande e 900 chances de ref pendurada. (checkouts compartilhados via alternates, 2026-10-17)


## Sandbox confinada ao workspace quebra o store de claims em `.git/` (2026-10-22)

- **Sintoma**: agente em sandbox do Windows com escrita negada em `.git/` (e fora do repo) não conseguia
  avançar: `claims` não gravava o claim, o hook `commit-msg` recusava o commit por falta de claim ativo
  — **deadlock** (sem claim não há commit; sem commit, o claim não é liberado/renovado).
- **Causa raiz**: o store de claims vive em `<git-common-dir>/claims/` (decisão de desenho: invisível ao
  `git status`, compartilhado entre worktrees) e o caminho era **hardcoded** no tool Go e nos shims
  PowerShell. Duas escolhas canônicas colidem com sandbox confinada: (a) store dentro de `.git/`;
  (b) `TOPO-01` manda worktree para `%LOCALAPPDATA%\multi-agent-worktrees\` — **fora do repo**.
- **Fix**: override por ambiente `CLAIMS_DIR` (default intacto) no tool canônico Go (`tools/claims`) —
  o agente aponta o store para um diretório gravável (ex.: `%TEMP%\claims-<hash-do-repo>`) e o fluxo
  volta a funcionar **sem afrouxar a sandbox**. Prova: `TestClaimsDirOverride` (Red sem o override,
  Green com ele).
- **Trade-off que precisa ser declarado**: com `CLAIMS_DIR` o store é **local ao ambiente** — a contenção
  entre agentes de ambientes distintos deixa de ser visível; o orquestrador tem de saber disso (o claim
  volta a ser coordenação, não cerca). `TOPO-01` também precisa de fallback (worktree gitignored dentro
  do workspace) quando a escrita fora do repo for negada.
- **Prevenção**: ao desenhar estado de coordenação, não o esconda dentro de `.git/` sem oferecer escape
  por ambiente; e trate "escrita fora do workspace" como capacidade **opcional**, nunca pressuposta.

## Concorrência multi-agente — governança de worktrees e claims (2026-09-27)

- **[FATO]** `git worktree remove --force` destrói arquivos untracked sem reflog/blob recuperável; no Windows o processo com CWD aberto retém lock de diretório (exit 128). Protocolo canônico: T1 merge diff vazio → T2 status --porcelain zero → T3 kill+wait → T4 remove sem --force → T5 prune + verificação. `--force` é proibido em automação, só humano com evidência dos gates anteriores.
- **[FATO]** Sem ferramenta de claim atômico (O_EXCL), admissão de UC é manual e a taxa de falha é 100% ao longo do tempo — staging cruzado (`git add -A`/`-u`) com outro agente causa overwrite de trabalho alheio sem rastro.
- **[FATO]** LSP persistente de agente serviu 12 diagnósticos obsoletos (métodos inexistentes) após substituição do arquivo — cache do analysis server não invalidou. Gate correto: `flutter analyze`, não LSP.
- **[FATO]** A suíte de claims (`claims.exe`, `preflight.exe`) é **global** (repo de oraculo, `<workspace>`), **não** um artefato do repo do projeto. Procurá-la em `<repo>/tools/bin/` dá **falso negativo** e leva o agente a concluir (errado) que a ferramenta não existe — pulando a admissão (ARQ-01). Um laudo de review já registrou "tools/bin/claims inexistente" pelo mesmo erro de escopo. **Fix**: resolver o binário pelo caminho global (ou PATH), nunca pelo repo-alvo. (2026-09-27)
- **[FATO]** Em arvore compartilhada, trabalho **nao commitado** pode ser varrido (staging alheio) **e apagado** (reset/`clean`/`stash -u` do outro agente) — sintoma: arquivo untracked novo some do disco e modificados voltam ao HEAD (numa sessao, um `integration_test/` inteiro desapareceu). **Mitigacao**: commitar cedo, por path explicito, o que ja esta verde; o untracked e a forma mais fragil de trabalho.
- **[FATO]** O stage e **comum**, nao por-agente: `git add` **soma** ao index compartilhado, entao nao existe "meu stage". Sintoma medido: `git diff --cached --name-only` mostra 4 arquivos quando o agente pediu 2 — os 2 extras eram docs que o OUTRO agente deixou staged sem commitar, e o commit saiu com eles sob a mensagem errada. **Regra**: a conferencia do stage e um **gate** — lista com um arquivo a mais ⇒ **parar**; descartar o alheio com `git restore --staged <path>` e conferir de novo.
- **[FATO]** Um commit alheio **posterior** pode **desfazer** correcao ja commitada e verde, com mensagem que descreve o oposto do diff (`"without redundant lookup"` num diff que *adiciona* a redundancia). E pode cair **dentro de uma tag ja publicada** (`git merge-base --is-ancestor <commit> <tag>` exit 0). **Regra**: `git show` de conferencia em **todo** commit que toca `src/` — inclusive "fix de uma linha" — porque a inversao mensagem×diff e invisivel em `git log --oneline`. Tag publicada e imutavel: a correcao de release publicada e uma release **nova**.


## Poka-Yoke de Claims via Git Hook no pre-commit (2026-10-01; endurecido para fail-closed total em 2026-11-04, trial reversivel)

- **Sintoma**: Agentes pulavam a etapa de claim durante o DoR de UCs por viés de conveniência ou quando o binário claims.exe não estava no PATH da sessão do terminal, gerando trabalho e commits sem lock atômico.
- **Causa raiz**: Instruções documentais ("sempre dê claim antes de codar") dependem de conformidade estrita do agente. Na ausência de barreira mecânica intransponível, o agente racionaliza o atalho e commita sem claim.
- **Solução Poka-Yoke transversal (Pilar F0.4 da EPIC-00)**:
- **Nota 2026-11-04**: o hard gate real é `scripts/gates/gate-claim-paths.ps1` via `pre-commit` (por path, não por tag `UC` na mensagem — a descrição antiga de hook `commit-msg` com regex `(UC-\d{2}\.\d{2})` está aposentada; aquele arquivo nunca existiu em `scripts/hooks/`). No modo fail-closed total, anônimo não commita nada: exige `AGENT_ID` + claim próprio em todo staged; válvula única `ORACULO_PO_BYPASS=1`.

## Identidade de Agentes em Claims e Working Tree (`<sigla><ord>@<hash>`)

- **Princípio**: Cada sessão ativa no repositório representa um agente concorrente distinto. Múltiplas abas ou processos de um mesmo runtime (ex.: OpenCode interativo vs sessão efêmera disparada por vigia) DEVEM assinar e registrar claims com identidades inbox-derivadas discriminadas: `opc01@e66ec418`, `opc02@e691ce8f`, `agy01@7ebe41b6`, etc. (o ordinal é o slot do agente no runtime; o hash amarra a identidade à sessão: sem colisão por construção).
- **Isolamento de Claims (`claims.exe`)**:
  - O campo `-owner` não pode ser genérico (`agent@opencode`): duas sessões paralelas do mesmo runtime usando o mesmo owner sobrescreveriam ou violariam os locks uma da outra.
  - Com `opc01@e66ec418` e `opc02@e691ce8f`, cada sessão reserva sua respectiva fatia (DoR temporal) com propriedade atômica independente.
- **Rastreabilidade de Commits**:
  - Permite correlacionar o log do Git e as mensagens de progresso/result no canal WhatsApp exatamente à sessão que realizou a mudança.

  1. **Shims locais no projeto**: Criar tools/bin/claims (bash) e tools/bin/claims.cmd (batch) na raiz do projeto que buscam o binário transversal (tooling global dos oraculo — `<workspace>` ou PATH) para garantir invocação determinística em qualquer shell.
  2. **Hook de commit (commit-msg) como Hard Gate**: O hook inspeciona a mensagem de commit buscando a assinatura de UC ((UC-\d{2}\.\d{2})). Se presente, roda a validação de claims ativos. Se nenhum claim ativo cobrir o slice/UC referenciado, o commit é rejeitado com exit 1 e instrução exata de correção.
- **Princípio**: *Nunca confie apenas em disciplina procedural para regras de contenção e concorrência; converta o DoR em um portão mecânico de release no Git.*

## Stash em árvore compartilhada sequestra trabalho alheio (2026-10-30)

- **[FATO]** `git stash push -- <arquivo>` restaura o arquivo ao estado do HEAD. Numa working tree com 2+ agentes (ou agente + editor humano), se o conteúdo sujo daquele arquivo é trabalho em progresso de **outro** autor, o stash é indistinguível de uma deleção: no editor vivo do outro autor o arquivo "regride" sem erro, sem aviso e sem trilha no `git status` dele — a mudança existe, só que no stash alheio.
- **Sintoma medido**: ciclo de promotes com gate de árvore limpa exigiu stash de tracked sujo não próprio; a correção de tabela feita minutos antes pelo agente-par sumiu do disco durante o ciclo (3 promotes encadeados = janela de sequestro longa). O pop posterior restaurou íntegro **por sorte**: nenhum re-save concorrente no intervalo — um re-save do editor do par teria gerado conflito de pop ou lost update silencioso.
- **Regra endurecida**: stash só sobre arquivos **cuja propriedade você confirmou** (diff seu, ou diff alheio com ciência do dono registrada no canal de coordenação). Para liberar gate de árvore limpa contra trabalho alheio em andamento, as opções corretas nesta ordem: (1) esperar o commit do dono; (2) pedir ao dono que ele mesmo commit/stash; (3) adiar o seu trabalho que exige o gate. Stash unilateral é último recurso e exige pop imediato.
- **Prevenção estrutural**: automação que stasha deve registrar os paths stashados e fazer pop no mesmo bloco (`finally`); janela stash→pop de vários minutos é o vetor do incidente.
- **Atualização (PROMOTE-SCOPE-01, 2026-11-02)**: a pressão de stash descrita acima nasceu do gate de árvore **inteira** limpa no `promote`. Ele deixou de julgar a árvore inteira e passou a julgar **escopo**: suja em `tools/<Tool>`, `tools/shared`, `tools/shared-ps`, `tools/.releases` ou `tools/promote.ps1` **recusa**; suja fora disso é **avisada nominalmente** e a promoção prossegue. Consequência direta: sujeira de outro agente em pacote que o tool promovido nem usa **deixa de ser motivo** para tocar em trabalho alheio. A regra endurecida continua valendo para o que está **dentro** do escopo — ali, esperar o commit do dono ou pedir que ele mesmo commite/stash segue sendo a ordem correta.

## Co-edição convergente sem claim na mesma fatia (2026-11-01)

- **[FATO]** Em árvore compartilhada ativa, outra sessão pode editar arquivos da SUA fatia reivindicada sem claim visível — detecta-se pelo diff contendo texto que você não escreveu, ou por `M`/stash nomeado com a sua fatia em paths que você não tocou. Medido: reescritas repetidas do mesmo arquivo (gate + harness + template) e um `stash` nomeado com a fatia alheia guardando trabalho misto das duas sessões.
- **Conduta (não ampliar o dano)**:
  1. Manter o que é compatível e verde (a convergência pode ser legítima); nunca reverter ou sobrescrever o trabalho alheio para "retomar".
  2. Fazer stage estritamente por path explícito só dos próprios arquivos e conferir com `git diff --cached --name-only` antes de commitar.
  3. Registrar o fato na mensagem do commit (quem convergiu, o que foi mantido e por quê) — o registro é a auditoria.
  4. **Commit rápido é o circuit breaker**: stage e worktree são ambos varríveis (`checkout --` reseta o index também; stash nomeado some com tudo) — só o commit congela o estado. Em janela de contenção, commitar assim que verde, sem acumular.
- **Prevenção**: quem chega sem claim numa fatia ocupada aborta (ARQ-01); quem detém o claim anuncia a titularidade no canal ao detectar a colisão.

## Identidade do gate de paths vive no processo do commit (2026-11-01)

- **[FATO]** Gate de paths por claim identifica o autor via variável de ambiente (`AGENT_ID`). Cada chamada de shell de ferramenta é um processo novo: exportar a identidade numa chamada não existe na seguinte — o commit é bloqueado como "sem identidade" mesmo com claim ativo e válido.
- **Fix**: exportar a identidade **no mesmo comando** do commit (`$env:AGENT_ID="<ordinal>"; git commit ...`). Medido: dois bloqueios seguidos pelo mesmo motivo antes do ajuste.
- **Prevenção**: contrato de boot de sessão inclui o export; hook que barra sem identidade deve dizer exatamente isso (fail-closed com instrução, não só "violação").

## Health global vermelho por culpa de outra fatia: escalar, não invadir (2026-11-01)

- **[FATO]** Gate estrito de saúde (zero erros para commitar) reprovou uma fatia por manifestos desatualizados de OUTRA fatia (fontes refatoradas sem re-promote dos binários). A fatia bloqueada estava 100% verde no próprio escopo.
- **Opções corretas, nesta ordem**: (1) aguardar o dono corrigir; (2) pedir ao dono que corrija; (3) reportar bloqueado com a evidência exata (quais checks, de quem é a causa). **Proibido**: corrigir fora da própria fatia, ou assinar aceite unilateral no mecanismo de aceite do gate para "destravar" — aceite sem o dono é o gate validando a declaração.
- **Prevenção**: refatoração que toca N ferramentas declara no próprio DoD o re-promote de todas (manifest + hash), senão o vermelho vaza para as fatias vizinhas no primeiro commit seguinte.

## `-add-paths` é flag booleana, não lista (2026-11-05)

- **[FATO]** `claims.exe claim -slice X -owner Y -paths <1 path> -add-paths <4 paths>` responde
  `[PASS] paths adicionados` mas **não persiste nada**: `-add-paths` é booleana, então os 4 paths
  viram args posicionais ignorados e o `-paths` de 1 path (já contido) vira no-op. Medido: store
  seguiu com 6 paths e o `pre-commit` barrou o commit seguinte como fora da fatia.
- **Fix**: os paths novos vão em `-paths` e a flag fecha o comando —
  `claim -slice X -owner Y -paths <novos> -add-paths`.
- **Prevenção**: depois de ampliar, conferir o store (`(Get-Content <claims>/*.json | ConvertFrom-Json).paths`)
  antes do commit; PASS sem mudança no store é no-op, não ampliação.

## `reap` só remove STALE; `claim` recicla na admissão (2026-11-28)

- **[FATO]** Slice bloqueado por dono morto (subagente que errou no launch + PC reiniciado, PID ausente):
  `reap -force` respondeu `nenhum claim orfao` enquanto o `status -json` dizia `ativo` (heartbeat + TTL
  ainda não vencidos). Minutos depois, com state `STALE`, novo `claim` no mesmo slice reciclou e passou
  (`[PASS]`), sem reap — mecanismo UC-09.01, não favor.
- **Método**: com slice bloqueado, conferir `status -json` (state), PID vivo e idade do heartbeat.
  Se `ativo`, aguardar a expiração em vez de forçar; se STALE, `claim` recicla sozinho. `reap -force`
  continua ato humano — na maioria dos casos a expiração resolve sem ele.

## Promoção multi-remoto exige ancestry, não só árvores iguais (2026-12-13)

- **[FATO]** PR promovido por rebase pode deixar branches com árvores idênticas, mas ancestry divergente; o PR seguinte pode listar alterações antigas ou acusar conflito apesar do conteúdo já existir no destino.
- **Preflight**: após fetch, comparar `merge-base`, SHAs remotos e diff de paths. Não inferir integração por nome de branch, status local ou igualdade de tree isoladamente.
- **Promoção protegida**: quando a política permitir, preservar a branch de origem como ancestral via merge. Se as histórias já divergiram, reconciliar em branch/PR efêmero, resolver para a árvore exata já testada e confirmar tree SHA e diff budget; nunca force-push nem reescrever branch publicada para reparar ancestry.
- **Espelho**: consultar refs e CI por SHA em cada remoto separadamente. Check verde no mesmo nome de branch não prova que o outro remoto recebeu o mesmo commit.
- Caso observado: Cutleria UC-00.05; evidências locais ficam no handoff do projeto.

