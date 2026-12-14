# LEARNINGS — Cutler

## 2026-12-13 — Abrir caminhos confinados sem janela TOCTOU

- Em Go 1.24+, prefira `os.OpenRoot` e operações relativas ao root para abrir arquivos confinados; validar com `EvalSymlinks` antes de uma abertura posterior deixa uma janela TOCTOU entre a checagem e o uso.

## 2026-12-12 — Bundle Git não inclui mudanças fora das refs

- **Sintoma:** uma execução de `git bundle create --all` validou restauração, mas o manifesto registrou uma árvore suja e o script recém-criado não apareceu no bundle.
- **Causa:** bundle Git preserva objetos alcançáveis pelas refs incluídas; arquivos untracked ou alterações não commitadas do working tree não são adicionados.
- **Mitigação:** versionar e commitar a automação antes de criar o snapshot que deve preservá-la; registrar `working_tree` no manifesto e não tratar restauração dos commits como backup de alterações locais.
- **Limite:** bundle validado localmente no diretório OneDrive não comprova que o upload remoto terminou nem que o armazenamento é independente do host.

## 2026-12-12 — Retenção deve fail-closed diante de artefatos órfãos

- **Sintoma:** selecionar bundles somente por nome pode contar um arquivo sem manifesto como backup válido e remover pares íntegros mais antigos.
- **Mitigação:** exigir manifesto com nome, tamanho, SHA-256 e resultado de restauração compatíveis; se bundle ou manifesto esperado estiver órfão/inválido, preservar tudo e abortar promoção/retensão até triagem manual. Promover manifesto primeiro e bundle por último como marcador de par completo.
- **Compatibilidade:** aceitar apenas as formas de `restore_test` explicitamente conhecidas, mantendo validação de bytes e SHA dos bundles legados.
- **Limpeza temporária no Windows PowerShell 5.1:** validar só a raiz não protege de reparse points aninhados. Enumerar diretórios um nível por vez, nunca descer por itens marcados `ReparsePoint`, e preservar a raiz inteira se qualquer link aparecer ou se a enumeração falhar. O harness confirmou as guards do script e do próprio harness com junction aninhada, preservando a raiz e o alvo externo.
- **Inventário de backups no Windows PowerShell 5.1:** `Get-ChildItem` sem `-Force` omite arquivos Hidden; por isso um bundle/manifesto anômalo podia escapar do gate de retenção. Enumerar somente o primeiro nível com `-Force`, não seguir reparse points e considerar inacessibilidade de inventário como falha fechada.
- **OneDrive usa reparse tags Cloud Files:** o atributo `ReparsePoint` sozinho não identifica junctions; alguns itens sincronizados usam `IO_REPARSE_TAG_CLOUD` e variantes. Consultar `FileAttributeTagInfo` com `FILE_FLAG_OPEN_REPARSE_POINT` lê a tag sem abrir o conteúdo. No destino autorizado, permitir apenas a família Cloud Files conhecida; rejeitar outros tags. Em `TestMode` temporário, continuar rejeitando qualquer reparse.
- **Limite:** testes de retenção deste UC operam somente em `%TEMP%`; não comprovam sincronização OneDrive.

## 2026-12-12 — Volume drive-relative requer validação após normalização

- **Sintoma:** `C:arquivo.md` não é caminho absoluto; além disso, `./C:arquivo.md` contorna uma checagem de prefixo feita antes da normalização.
- **Mitigação:** normalizar com `path.Clean` primeiro e depois rejeitar caminhos absolutos, volumes reconhecidos por `filepath.VolumeName`, a sintaxe ASCII `<letra>:` e traversal.
- **Evidência:** os testes para `C:outside.md` e `./C:outside.md` reproduziram falhas no Linux; o segundo também falhou em Windows antes da normalização. Ambos passaram nos dois sistemas após a correção.

## 2026-12-12 — Recuperação lexical e qualidade de resposta são medidas distintas

- **Observação:** o executor local percorre as perguntas do fixture e compara caminhos de fontes esperados com os trechos recuperados; ele não consulta um modelo nem pontua respostas geradas.
- **Aprendizado:** a presença da fonte no top 3 é uma medida reproduzível de recuperação, não prova que um modelo respondeu corretamente ou que RAG agrega valor. O score lexical existente não é confiança.
- **Uso:** manter os resultados do executor como evidência de recuperação; avaliar respostas de modelo separadamente, com as condições e revisão humana previstas no protocolo.

## 2026-12-12 — Busca lexical baseline e forma das palavras

- **Contexto:** execução manual do CLI contra o corpus do Cutler, usando a pergunta `qual problema Cutler agente`.
- **Observação:** a busca localiza termos literais e oferece trechos com linhas, mas não normaliza singular/plural (`agente` não encontra `agentes`). O melhor contexto esperado não ficou em primeiro lugar nesta consulta.
- **Aprendizado:** busca lexical determinística é um baseline auditável, mas pode perder relevância por flexão e por ranking linha a linha. A avaliação com perguntas e gabarito deve medir recuperação de fonte e qualidade da resposta antes de adicionarmos stemming, ranking semântico ou RAG.
- **Limite da evidência:** esta observação é uma execução manual de uma consulta, não uma comparação controlada entre modelos nem prova de qualidade geral.

## 2026-12-12 — Ranking lexical por seção

- **Sintoma:** perguntas sobre licença e política de branches traziam trechos periféricos ou cortavam bullets posteriores; termos comuns como `do` e `Cutler` empatavam com termos discriminativos.
- **Causa:** o protótipo pontuava cada linha por contagem literal, incluindo stopwords, sem agregar termos por seção nem limitar resultados repetidos do mesmo arquivo.
- **Mitigação:** remover stopwords da consulta, ponderar termos pela frequência nas seções permitidas, pontuar a melhor janela de até 12 linhas por seção e retornar no máximo um resultado por arquivo. Corrigir o gabarito Q05 (licença em aberto), separar correção da premissa RAG (Q04) do critério de adoção (Q08) e manter as perguntas no fixture.
- **Enforcement:** testes unitários de ranking discriminativo, seção distribuída, desempate determinístico, limites e proteções existentes; verificação manual reproduzível dos oito queries do fixture.
- **Prova negativa e limite:** os dois novos testes falharam antes da implementação. Oito queries internos verificam localização de evidência, não qualidade de resposta de modelo, generalização nem justificativa para RAG; o piloto A/B anterior teve contaminação de contexto e não deve ser tratado como resultado válido.

## 2026-12-12 — Gate de fontes do fixture no top 3

- **Reprodução Red:** no worktree detached do baseline `4940afe`, apliquei somente o novo teste `TestSearchReturnsFixtureExpectedSourceFilesInTopThree` e o fixture atualizado. Comando: `go test ./internal/search -run TestSearchReturnsFixtureExpectedSourceFilesInTopThree -count=1` (executado no módulo `cutler/`). Resultado: `CUTLER-Q02` falhou por não trazer `cutler/README.md`; `CUTLER-Q05` falhou por não trazer `cutler/docs/architecture/SPEC.md`; `CUTLER-Q08` falhou por não trazer `cutler/docs/architecture/SPEC.md` entre os três primeiros arquivos.
- **Correção:** o teste percorre todas as perguntas do fixture, lê o root via `runtime.Caller` com descoberta ascendente, remove o fragmento `#anchor` para comparar o caminho do arquivo nos três primeiros resultados e deixa a resposta do gabarito fora da asserção.
- **Limite:** a asserção automatizada comprova presença do arquivo-fonte, não correção semântica de cada linha ou resposta do modelo; o texto de Q08 é neutro para não antecipar o critério esperado. Uma sonda isolada da condição A, sem documentos e no agente `isolated_eval` sem ferramentas, usou `openrouter/nvidia/nemotron-3.5-lightning:free`; o modelo reconheceu a lacuna (“Não há no presente mensagem nenhuma informação sobre o critério que o Cutler utiliza para decidir entre RAG e busca lexical”) e o OpenCode reportou custo `0`. A tentativa anterior com OpenCode Go recebeu HTTP 429. Naquela sonda inicial, nenhuma condição B nem comparação A/B foi executada.

## 2026-12-12 — Laços da busca e helpers de teste

- **Causa:** a revisão estática identificou laços aninhados em `queryWeights`, na descoberta do root e na validação fixture-driven, acima do nível de controle permitido pelo padrão do projeto.
- **Correção:** extraí a contagem/frequência por fonte, procura de root por ancestral e assertivas por pergunta para helpers separados. Cada método mantém no máximo um laço; o comportamento de ranking e os critérios do fixture não mudam.

## 2026-12-12 — Proporcionalidade e avaliação incompleta

- **Observação:** a rodada A/B v2 foi iniciada em perfil isolado, mas parou com 11 de 16 respostas com conteúdo; Q06-A ficou vazia e Q07/Q08 não foram executadas. Não houve revisão humana ou comparação. A revisão upstream do modelo também não estava disponível nos metadados.
- **Aprendizado:** controles de avaliação devem evitar erros concretos que possam mudar uma decisão; o rigor deve acompanhar impacto e reversibilidade. Uma avaliação pequena não deve virar bloqueio ao protótipo nem justificar tecnologia por si só.
- **Decisão atual:** busca lexical permanece baseline; RAG continua sem decisão por falta de evidência comparativa utilizável. Não aproveitar pontuações ou respostas parciais como prova.
- **Próximo passo:** usar o baseline e só planejar nova comparação curta se a escolha de recuperação semântica se tornar uma decisão próxima e material, definindo antes o critério de adoção e os requisitos mínimos de controle do modelo.

## 2026-12-12 — Prova de restauração não comprova backup independente

- **Observação:** um `git clone --mirror` do remoto Gitea para diretório temporário local e `git fsck --full --no-reflogs` passaram; o `develop` restaurado correspondeu ao checkout no commit `9547211`.
- **Aprendizado:** clone restaurável prova a disponibilidade do remoto e a integridade dos objetos recebidos, mas não prova que exista uma cópia fora do host/disco do servidor nem que seja possível recuperar durante sua indisponibilidade.
- **Limite e próximo passo:** o mirror de prova ficou na mesma máquina do checkout. Confirmar separação física e backup/restore do GitLan antes de marcar F0.4 como concluído.

## 2026-12-12 — Não usar token de registro para descobrir runner

- **Observação inicial:** a captura do PO confirmou o runner Global `gitlan-runner` ativo/Idle, v0.6.1, label `ubuntu-latest`, mas não mostrava mapeamento, mounts nem limpeza.
- **Evidência posterior:** Gate 2.5 revisado/aprovado para o artefato local: jobs na rede `gitlan_net`, `privileged=false`, `valid_volumes=[]`, `auto_remove=true`; socket Docker montado somente no serviço do runner. Isso valida a configuração inspecionada, não o comportamento de um job real.
- **Aprendizado:** Gitea 1.22 ignora `permissions`; não colocar segredos de deploy/publicação ou tokens em CI. O primeiro run remoto ocorreu, mas cleanup efetivo e egress ainda não foram auditados; release continua exigindo Gate 2.5 próprio.
- **Tratamento do incidente:** um token de registro do usuário foi exibido em uma saída durante a investigação. Não foi usado nem salvo em arquivos; permanece pendente de redefinição antes de novos registros. Impacto em runners já registrados não foi verificado.

## 2026-12-12 — Diretiva Go não limita a toolchain de CI

- **Observação:** `cutler/go.mod` preserva `go 1.24` como diretiva de linguagem. A política oficial de releases do Go suporta as duas majors mais recentes. Um scan local com Go `1.27.3` encontrou `GO-2026-7038`, que afeta Go `1.27.0` até `1.27.4` e foi corrigida em `1.27.5`.
- **Decisão:** fixar a toolchain da pipeline em Go `1.27.5`, mantendo a diretiva `go 1.24`; a versão da toolchain e a versão da linguagem cumprem papéis distintos.
- **Evidência do scanner:** a primeira execução remota usou `govulncheck v1.1.4` e Go `1.27.5`, mas terminou em panic (`unexpected expr: *ast.KeyValueExpr`), sem produzir um scan válido. Com `govulncheck v1.10.0` e Go local `1.27.3`, o scanner executou e encontrou GO-2026-7038 na biblioteca padrão, corrigida em Go `1.27.5`; não foram encontrados caminhos alcançáveis nas dependências externas. Depois, `v1.10.0` passou no runner com Go `1.27.5` nos runs de `push` e `pull_request` do SHA `12454e4`.

## 2026-12-12 — Gitleaks varre histórico disponível e a política bloqueia módulos externos

- **Evidência local:** Gitleaks `8.30.1`, obtido por SHA oficial e checksum verificado, executou `gitleaks git . --redact --no-banner --exit-code 1` e passou com 0 achados.
- **Limite:** `.gitea/workflows/ci.yaml` usa `fetch-depth: 0`; o scanner percorre histórico e refs disponíveis no clone, então um achado anterior à PR também pode bloqueá-la. A configuração local do runner passou pela revisão Gate 2.5; cleanup efetivo e egress das execuções remotas ainda precisam ser verificados.
- **Política de dependências:** `go mod verify` valida integridade; módulos externos são rejeitados até revisão manual de licença, proveniência e segurança. Não há scanner automático de licença no workflow.

## 2026-12-12 — Gitea 1.22 não valida merge-preview neste workflow

- **Revisão estática:** no Gitea `1.22`, o evento `pull_request` verifica o head do PR, sem merge-preview; o evento `push` para `develop` verifica a árvore integrada apenas depois do merge. Portanto, o workflow não prova que a combinação das alterações passaria antes da integração.
- **Decisão pendente:** avaliar se o produto precisa de uma alternativa que valide também a árvore combinada pré-merge; não reportar o CI atual como prova dessa integração.
- **Limites de validação:** runs remotos de `push` e `pull_request` passaram no SHA `12454e4`. `develop` agora exige o status `Cutler CI / verify (pull_request)` e bloqueia push direto. Cleanup efetivo de job e egress externo ainda não foram verificados.

## 2026-12-12 — Push em branch efêmera como fonte direta de status CI

- **Evidência observada:** após abrir o PR #1 no Gitea `1.22.6`, o status combinado do SHA estava vazio e a tabela `action_run` do repositório 10 tinha zero registros. Isso comprova que não houve execução para esse PR; não identifica por si só a causa.
- **Causa posteriormente confirmada:** antes da correção, os logs do Gitea mostraram `ci.yaml` rejeitado por YAML inválido; não há evidência de que um bug do evento de PR tenha causado a ausência inicial de execução.
- **Decisão operacional:** adicionar push em `feat/**`, além de push em `develop` e PR para `develop`, para gerar status diretamente no SHA da branch efêmera. Após corrigir o YAML e atualizar o `govulncheck`, os dois eventos passaram no SHA `12454e4`; a proteção de `develop` passou a exigir o contexto `Cutler CI / verify (pull_request)` e bloquear push direto.
- **Limite:** isso não cria merge-preview. O evento de PR valida o head e o push em `develop` verifica somente a árvore pós-merge; não reportar prova pré-merge de integração.

## 2026-12-12 — Runner endurecido e primeiros jobs remotos

- **Configuração revisada/aprovada para o artefato local:** runner Global `gitlan-runner`, v0.6.1; jobs executam em `gitlan_net` com `privileged=false`, `valid_volumes=[]` e `auto_remove=true`; socket Docker é montado somente no serviço do runner.
- **Limite:** aprovação do Gate 2.5 cobre a configuração inspecionada. Os runs remotos passaram após atualizar para `govulncheck v1.10.0`; cleanup real e egress ainda precisam ser comprovados. Os status de `push` e `pull_request` apareceram e passaram no mesmo SHA. A branch `develop` exige o status do PR e bloqueia push direto.
- **Visibilidade do repositório:** a SPEC indicava remoto privado, mas consulta à API mostrou visibilidade pública. A configuração foi corrigida para privada e verificada após a alteração.

## 2026-12-12 — Gitea descartou workflow por escalar `run` inválido

- **Causa reproduzida:** após o push `3cad2d0`, os logs do Gitea registraram `ignore invalid workflow "ci.yaml": yaml: line 79: did not find expected key`. A linha 79 era apenas o fim do arquivo; a causa era o comando Gitleaks em `run: "${RUNNER_TEMP}/gitleaks" git ...`, cujo escalar YAML terminava após o caminho do executável e deixava os argumentos soltos.
- **Correção e evidência:** representar o comando completo como escalar de bloco (`run: >-`), preservando as aspas de shell em torno do caminho. O parser Go `yaml.v3` reproduziu a falha antes da alteração e passou depois dela.
- **Limite:** este diagnóstico explica por que não houve `action_run` no primeiro push e PR. Depois da correção, Gitea criou os jobs; o runner real iniciou a execução, que então falhou no scanner de vulnerabilidades antigo.

## 2026-12-12 — govulncheck antigo entrou em panic com Go 1.27

- **Causa observada:** os dois primeiros jobs remotos chegaram a `Check Go vulnerabilities`, onde `govulncheck v1.1.4` terminou em panic `unexpected expr: *ast.KeyValueExpr` com Go `1.27.5`.
- **Mitigação local:** `govulncheck v1.10.0` instalou e executou com Go `1.27.3`. O scan encontrou GO-2026-7038 na biblioteca padrão (corrigida em Go `1.27.5`), nenhum finding alcançável nas dependências externas e seis advisories não alcançáveis nos módulos requeridos.
- **Evidência remota:** `govulncheck v1.10.0` passou no runner com Go `1.27.5`, em runs de push e pull request no SHA `12454e4`. O finding local `GO-2026-7038` era específico do Go `1.27.3`, corrigido na toolchain do CI.

## 2026-12-12 — Proteção de develop exige CI de pull request

- **Configuração verificada pela API do Gitea:** regra `develop`, push direto desabilitado, status obrigatório `Cutler CI / verify (pull_request)`, zero aprovações obrigatórias. A API confirmou branch protegida, `user_can_push=false` e `user_can_merge=true`.
- **Efeito esperado:** alterações entram por PR com CI verde; a regra não exige aprovação humana adicional. O workflow verifica o head do PR, sem merge-preview.

## 2026-12-12 — Download reportado do OneDrive e restauração local

- **Origem reportada:** o usuário baixou bundle e manifesto diretamente da Web do OneDrive para `%TEMP%\cutleria-onedrive-restore-proof`. O agente não autenticou portal/API; a origem remota é relato do usuário, não atestação independente.
- **Verificação local da QA:** tamanho e SHA-256 conferiram com o manifesto e o valor esperado; `git bundle verify` terminou com exit 0 (quatro refs e história completa); `git clone --no-local` e `git fsck --full` passaram; `HEAD` e `develop` resolveram para `9ebc61ec658236f37bba2249ca33760ea2687417`.
- **Limite:** isso prova integridade e restauração dos bytes fornecidos, mas não sincronização de execuções futuras. O bundle inclui todas as refs e não é criptografado.

## 2026-12-13 — Fixture interno precisa de variante curada no bundle

- **Evidência:** o fixture interno de busca inclui política do monorepo e fontes do plano; os testes de `cutler-search` leem esse fixture diretamente.
- **Risco:** copiar o fixture inteiro para uma distribuição de `cutler/` expõe conteúdo fora do produto e mantém dependência no README da raiz e em documentos que não devem ser publicados.
- **Mitigação:** o pacote gera-se por allowlist com fixture separado, sem o grupo `repository_policy`/Q07, e valida os testes depois da extração. O fixture usado pela avaliação interna permanece intacto.
- **Limite:** a prévia é privada, experimental e de direitos reservados; isso não decide licença para distribuição pública.

## 2026-12-13 — Sidecar SHA-256 com basename depende do CWD

- **Sintoma:** a validação da Release falhou ao procurar o ZIP pelo basename no diretório de trabalho do runner, embora ZIP e sidecar estivessem presentes em outro diretório.
- **Causa:** o sidecar gerado dentro da pasta de assets registra o nome relativo do ZIP; `sha256sum --check` resolve esse nome em relação ao CWD do processo.
- **Mitigação:** validar o sidecar dentro do diretório dos assets e, em separado, comparar o SHA-256 do ZIP ao valor esperado. O teste do validador executa de um CWD diferente e rejeita digest esperado divergente e ZIP alterado.
