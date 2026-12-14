# EPIC-00 — Fundação, versionamento e segurança

Status: proposta | Dependências: nenhuma | Prioridade: crítica

## Objetivo

Preparar o repositório e um experimento reproduzível para provar Cutler como fonte local de inteligência verificável, com recuperação, segurança e versionamento desde o primeiro dia.

## Decisões da fundação

- Stack do protótipo de busca: Go CLI com biblioteca padrão; decisão restrita ao experimento, não compromisso do produto final.
- Protocolo de agentes: MCP é candidato para a etapa seguinte; o primeiro experimento não precisa ser MCP.
- Corpus e formato das fontes, com proveniência e paths relativos.
- Busca textual como baseline; embeddings/RAG só após avaliação comparativa.
- Dataset de avaliação com perguntas, respostas esperadas, referências e perguntas sem resposta.
- Política Git: `develop` integra trabalho; branches efêmeras partem dela; `main` recebe somente releases oficiais taggeadas.
- Política de backup: Gitea no GitLan como remoto privado principal; definir cópia adicional independente do host/disco do GitLan. Push de branches privadas é checkpoint/backup, não release.
- Política de publicação: repositório público separado e extraído por manifesto aprovado; nunca espelhar histórico privado completo.
- DevSecOps: bloqueio de segredos, revisão de dependências/licenças/proveniência e avaliação de risco por mudança.
- CI/CD: CI em branch/PR para build, testes, avaliação do corpus e gates de segurança; CD preparado para releases taggeadas, publicação ativada somente após aprovação do destino e do bundle.
- Fronteiras que permitem implantação remota futura sem construir cloud ou multiusuário agora.

## Pilares

- **F0.1 Topologia:** separar monorepo/site/produto e definir layout de pacote.
- **F0.2 Toolchain/build:** build reproduzível e comando documentado.
- **F0.3 Avaliação/testes:** fixture de perguntas, fontes e critérios de correção.
- **F0.4 Git e backup:** `develop`, branches efêmeras, `main` apenas para releases, remoto privado e cópia independente.
- **F0.5 Execução local:** instalação sem paths do autor, cloud ou credenciais de serviço.
- **F0.6 CI/CD e DevSecOps:** pipeline automatizado, scan de segredos, dependências, licenças e proveniência; publicação por tag após aprovação.
- **F0.7 Contratos do domínio:** fontes, conhecimento, proveniência, lacunas e limites de confiança.
- **F0.8 Documentação e governança:** README, ADRs, plano, release notes e configuração de exemplo.

## Casos de uso

### UC-00.01 — Aprovar decisões técnicas e de operação
Como PO, quero comparar stack, protocolo, backup e pipeline contra o caso de uso para escolher uma base sustentável.

Aceite: decisões registram critérios e trade-offs; serviço remoto e RAG permanecem candidatos, não requisitos prévios.

### UC-00.02 — Proteger e versionar o trabalho desde o início
Como mantenedor, quero commits locais, pushes privados frequentes e backup fora do host principal para reduzir risco de perda sem confundir backup com publicação.

**Status:** Concluído com ressalvas documentadas em `docs/plan/state/UC-CURRENT.md`. O usuário relata download direto do bundle e manifesto pela Web do OneDrive; essa origem remota é observação do usuário, não atestado independente de portal/API pelo agente. QA validou localmente os bytes baixados: tamanho/hash conferem com o manifesto, `git bundle verify` passou, clone/restauração local passou, `HEAD` e `develop` resolveram para `9ebc61ec658236f37bba2249ca33760ea2687417` e `git fsck --full` passou. O bundle contém todas as refs e não é criptografado.

Aceite: checkout usa branch de trabalho apropriada; push privado não cria release; main/tag representam somente versão oficial; plano de restauração é documentado.

**Runbook de recuperação (verificado em 2026-12-12):**

1. Definir `$backupDir` para um diretório temporário em uma máquina com acesso ao remoto e credencial fornecida pelo Git Credential Manager; criá-lo com `New-Item -ItemType Directory -Force $backupDir`; executar `git clone --mirror http://gitea.lan/BonuSoft/Cutleria "$backupDir\Cutleria.git"`.
2. Validar os objetos com `git -C "$backupDir\Cutleria.git" fsck --full --no-reflogs` e conferir `git -C "$backupDir\Cutleria.git" rev-parse refs/heads/develop`.
3. Evidência desta verificação: o clone mirror de `origin` concluiu, `fsck` terminou com exit code 0 e `develop` resolveu para `95472114e0151b4bab4ac1a1684be5914272a1fb`, igual ao checkout local e ao remoto no momento do teste.

**Limite da prova do espelho GitLan (distinto do bundle Cutleria):** esse espelho foi criado no mesmo computador do checkout. Isso prova que o remoto pode ser clonado e que os objetos recebidos passam na verificação Git; não prova backup independente, cópia fora do host/disco do GitLan ou recuperação durante indisponibilidade do Gitea. A separação física do host de `A:` e a configuração/restore do backup GitLan ainda precisam ser confirmadas. Esse limite trata somente da prova do espelho GitLan; não descreve o bundle Cutleria baixado pelo usuário da Web do OneDrive e validado localmente, documentado abaixo.

**Execução pré-merge (2026-12-12):** a execução reportada em 20:32:31 validou bundle, clone, `HEAD`/`develop` e `git fsck --full`, mas o bundle corresponde ao commit `08b70b95d9b62b68757d0425aebe058898ab99b8` e não inclui o script então untracked.

**Execução pós-merge (2026-12-12):** a tarefa diária das 19:00 executou às 21:56:55 com resultado `0x00000000`. O bundle `cutleria-20261212-215658.bundle` passou `git bundle verify` local e contém quatro refs e a história completa. O manifesto associa `HEAD` e `develop` ao commit `9ebc61ec658236f37bba2249ca33760ea2687417` e registra árvore limpa; clone de restauração, conferência de `HEAD`/`develop` e `git fsck` passaram.

**Cópia obtida pela Web do OneDrive e validada localmente (2026-12-12):** o usuário relata ter baixado bundle e manifesto da Web do OneDrive. QA confirmou tamanho e SHA-256 esperados, `git bundle verify` (exit 0; quatro refs, história completa), `git clone --no-local`, `HEAD`/`develop` em `9ebc61ec658236f37bba2249ca33760ea2687417` e `git fsck --full` (exit 0). O agente não autenticou portal/API; a origem remota permanece observação do usuário. A integridade e a restauração da cópia recebida foram verificadas localmente. O bundle inclui todas as refs e não é criptografado.

**Hardening e Red/Green em `%TEMP%`:** `scripts/backup-git-harness.ps1` usa um repositório temporário e exige a cópia legada preservada pelo SHA-256 completo `DD831BF1EC9CC996265B59D3449CB5104438632067273947ABEEEF5042BBCB1F`. O Red executou uma cópia isolada desse arquivo e comprovou que um bundle órfão mais novo podia consumir a retenção e remover pares íntegros. O Green do candidato abortou antes de promover ou reter quando encontrou bundle/manifesto órfão, preservando o par bom para triagem manual. O harness também confirmou a forma legada conhecida de `restore_test` com bytes/SHA/resultado de validação corretos e retenção normal de dois pares válidos sem tocar em arquivo não relacionado. No Windows PowerShell 5.1, Red/Green com junction aninhada confirmou que tanto o cleanup do backup quanto o cleanup do harness preservam a raiz e o alvo externo; a limpeza ocorre após retirar a junction. O harness concluiu com exit 0; não executou a tarefa real nem gravou em OneDrive.

**Inventário com atributos Hidden:** a execução WinPS 5.1 também reproduziu o caso em que o script original ignora bundle e manifesto esperados marcados `Hidden`, prossegue com retenção e remove o par bom. O candidato enumera arquivos de primeiro nível com `-Force`, sem recursão; classifica nomes esperados ocultos como pares/anomalias e trata bundle/manifesto reparse como inválidos sem ler seus alvos. No Green, o par bom e ambos artefatos ocultos permaneceram intactos, sem promoção ou retenção.

**Tags Cloud Files:** a revisão do destino existente identificou tags Cloud Files (`0x9000601A`) usadas pelo OneDrive. Produção consulta `FileAttributeTagInfo` via handle com `FILE_FLAG_OPEN_REPARSE_POINT`, sem ler conteúdo para classificar a tag. No destino autorizado, permite apenas a família `IO_REPARSE_TAG_CLOUD` (base `0x9000001A`, variantes 1..F) em ancestrais e arquivos; rejeita junction/symlink/qualquer outro tag. `TestMode` sob `%TEMP%` permanece sem reparse permitido. O harness testa a função extraída do candidato: `0x9000601A` permitido e `0xA0000003` rejeitado; não acessa o OneDrive real.

**Diretório com nome de artefato:** Red em WinPS 5.1 comprovou que o script original ignorava um diretório `cutleria-<timestamp>.bundle` junto a manifesto oculto e removia o par bom. O candidato enumera entradas do primeiro nível com `-Force` sem `-File` e sem recursão; Green abortou antes de promover/reter e preservou diretório, manifesto e par íntegro.

### UC-00.03 — Validar mudanças automaticamente em CI
Como mantenedor, quero verificar pushes em branches `feat/**` e `develop`, além de PRs para `develop`, com verificações reproduzíveis de Go e segurança, para gerar status no SHA de trabalho e detectar falhas no fluxo de integração.

**Status:** CI funcional e integrado em `develop`. No SHA `12454e4`, os runs remotos de `push` e `pull_request` passaram (1m23s e 1m36s); o runner executou `govulncheck v1.10.0` com Go `1.27.5`. A branch `develop` está protegida: push direto desabilitado e status `Cutler CI / verify (pull_request)` exigido antes do merge. O Gate 2.5 foi aprovado para a configuração do runner. Cleanup efetivo de jobs e egress externo ainda não foram auditados.

**DoR:**

- Gitea `1.22.6`; runner `gitlan-runner`, versão `0.6.1`, estado Idle, escopo Global e label `ubuntu-latest`, conforme captura fornecida pelo PO.
- O `go.mod` mantém `go 1.24` como diretiva de linguagem; a toolchain da pipeline é Go `1.27.5`. `govulncheck v1.1.4` entrou em panic nessa toolchain; a versão `v1.10.0` passou no runner com Go `1.27.5`. A execução local anterior com Go `1.27.3` encontrou GO-2026-7038 na biblioteca padrão, corrigida em `1.27.5`, e nenhum finding alcançável nas dependências externas.
- O workflow deve usar apenas `runs-on: ubuntu-latest` (sintaxe simples suportada pela versão instalada). Não usar `workflow_dispatch` nem `permissions`: Gitea 1.22 ignora essas configurações.
- Gate 2.5 revisado/aprovado para o artefato local: runner Global `gitlan-runner` v0.6.1; jobs em `gitlan_net`, `privileged=false`, `valid_volumes=[]` e `auto_remove=true`; socket Docker montado somente no serviço do runner. Os runs remotos passaram; ainda falta auditar cleanup efetivo e acesso externo.
- Branch protection verificado via API: `develop` bloqueia push direto e exige `Cutler CI / verify (pull_request)`; `required_approvals=0`, então não há aprovação humana obrigatória configurada. Merge via PR permanece permitido.
- O gatilho cobre `push` em `feat/**` e `develop`, e `pull_request` para `develop`. Os dois contextos passaram no SHA `12454e4`. O PR #2, dos arquivos transversais da raiz, também passou no contexto de PR antes de ser integrado.
- Nenhum segredo de deploy, credencial de publicação ou token de registro é necessário ou permitido neste workflow.
- O token de registro do usuário permanece pendente de redefinição antes de novos registros; seu valor não deve ser compartilhado nem usado pelo CI.

**Aceite:** pushes para `feat/**` e `develop`, além de PRs para `develop`, disparam a pipeline no módulo `cutler` com toolchain Go `1.27.5`, mantendo `go 1.24` no `go.mod` como diretiva de linguagem. Verifica `gofmt`, executa `go test ./...`, `go vet ./...`, `go build ./...`, `go mod verify` e `govulncheck v1.10.0 ./...`; Gitleaks `8.30.1` executa `gitleaks git . --redact --no-banner --exit-code 1`. A política de dependências rejeita módulos externos até revisão manual de licença, proveniência e segurança; não há scanner automático de licença. Falha em qualquer controle deixa a execução vermelha. Evidência remota: `push` e `pull_request` passaram no SHA `12454e4`; o PR #2 também passou antes da integração. `develop` exige o status `Cutler CI / verify (pull_request)` e não aceita push direto; não exige aprovação humana (`required_approvals=0`). Ainda falta confirmar cleanup efetivo de jobs e egress externo. O evento `pull_request` verifica o commit head do PR, não um merge-preview; o evento `push` em `develop` verifica a integração somente após o merge. Não afirmar que este workflow valida a árvore combinada antes do merge.

**Limites de validação atuais:** os runs remotos de `push` e `pull_request` no SHA `12454e4` passaram com Go `1.27.5` e `govulncheck v1.10.0`; o status obrigatório de PR está configurado na proteção de `develop`. Cleanup efetivo de jobs e egress externo ainda não foram auditados. O workflow valida o head do PR, não um merge-preview; avaliar futuramente se o produto precisa validar também a árvore combinada pré-merge.

**Cenários:**

```gherkin
Cenário: validar push na branch efêmera no próprio SHA
  Dado que o Gate 2.5 está validado
  E há um push para uma branch feat/**
  Quando o CI processa esse push
  Então os controles executam sobre o SHA da branch e publicam seu status

Cenário: validar o head de um PR para develop
  Dado que o Gate 2.5 e o branch protection estão validados
  E o PR tem um SHA com status de CI
  Quando o CI recebe o evento pull_request
  Então format, test, vet, build, mod verify, govulncheck e Gitleaks validam o head do PR
  Mas o evento não valida um merge-preview

Cenário: validar a integração já aplicada em develop
  Dado que uma alteração foi integrada em develop
  Quando o CI recebe o evento push para develop
  Então executa os mesmos controles sobre o estado pós-merge
  Mas não prova que o merge-preview teria passado antes da integração

Cenário: impedir merge quando o gate do head falha
  Dado que uma verificação falha, há uma vulnerabilidade, um segredo é encontrado
  Ou aparece módulo externo sem revisão manual
  Quando o status da execução pull_request fica vermelho
  Então o branch protection configurado não permite o merge do PR
```

**Limite do scan de segredos:** o checkout usa `fetch-depth: 0` e Gitleaks varre o histórico/refs disponíveis no clone, não apenas o diff da PR. Um segredo antigo pode bloquear uma PR que não o introduziu; investigar a origem e não mascarar o achado sem triagem.

**Tasks:**

1. Criar `.gitea/workflows/ci.yaml` com triggers push em `feat/**` e `develop`, PR para `develop` e `runs-on: ubuntu-latest`; instalar/pinar toolchain Go `1.27.5` e executar format, testes, vet, build, `go mod verify` e `govulncheck`, mantendo a diretiva `go 1.24`. Commit: `ci(cutler): validate Go changes on Gitea`.
2. Instalar Gitleaks `8.30.1` por SHA oficial e verificar o checksum; bloquear módulos externos até revisão manual de licença, proveniência e segurança; não incluir segredos de deploy. Commit: `ci(security): gate secrets and dependency policy`.
3. Atualizar status e evidências deste UC e `cutler/LEARNINGS.md` junto da integração. Commit conforme o slice concluído.

**Arquivos alvo:** `[NEW]` `.gitea/workflows/ci.yaml`; `[MODIFY]` este épico e `cutler/LEARNINGS.md`.

**Limite desta fatia:** somente CI de verificação. Não publicar artefatos, não fazer deploy, não acessar segredos de release e não espelhar o monorepo privado.

### UC-00.04 — Reproduzir avaliação em ambiente limpo
Como mantenedor, quero um comando que avalie fontes e perguntas versionadas sem paths do autor, serviço remoto ou API paga.

**Status:** Concluído em 2026-12-12, incluindo rejeição portável de paths drive-qualified e traversal.

**DoR:**

- Usar somente a biblioteca padrão do Go e a busca lexical existente.
- Percorrer todas as perguntas e grupos do fixture versionado, sem omitir perguntas internas do repositório.
- Emitir JSON determinístico com a pergunta, grupo, caminhos esperados/encontrados e trechos com linhas.
- Falhar com erro tipado se fixture/pergunta/grupo for inválido ou uma busca falhar; não emitir relatório parcial como sucesso.
- Não chamar modelo, rede, API ou incluir paths absolutos. O resultado mede recuperação lexical, não correção de resposta de IA ou confiança.

**Aceite:** em checkout limpo, o comando documentado executa as perguntas do fixture, inclui Q07, reproduz os mesmos bytes na mesma árvore e relata os trechos e caminhos esperados/encontrados. Fixture inválido e erro de busca retornam falha tipada sem relatório parcial. Build e testes do módulo passam.

**Comando documentado:** a partir da raiz do monorepo, `Push-Location cutler; go run ./cmd/cutler-eval -repo ..; Pop-Location`.

**Evidência TDD:** os testes do avaliador foram escritos antes da implementação; `go test ./internal/evaluation` falhou com `undefined: Evaluate`, `undefined: errorCode` e `undefined: Report`, depois passou. No primeiro hardening, o teste direcionado falhou em Windows porque o resultado era `search_failed`, não `expected_source_invalid`; `filepath.VolumeName` corrigiu essa plataforma. Após remover o skip do teste, o mesmo caso voltou a falhar em Linux (`golang:1.27.3-alpine`) com `search_failed`, provando que `filepath.VolumeName` sozinho não basta entre sistemas. A detecção explícita da sintaxe ASCII `<letra>:` foi adicionada. Um novo teste para `./C:outside.md` falhou antes do fix tanto em Linux quanto em Windows (`search_failed` em vez de `expected_source_invalid`); mover a normalização `path.Clean` antes da validação de volume/prefixo fez os casos drive-relative, drive-qualified, absoluto e traversal passarem nos dois sistemas.

**Evidência do checkout limpo:** no commit `8ae4860`, antes da detecção de drive Windows independente da plataforma, `go test ./...`, `go vet ./...` e `go build ./...` passaram. `go run ./cmd/cutler-eval -repo ..` incluiu oito perguntas, inclusive Q07, que esperava e recuperou `README.md`; o JSON não continha paths absolutos, score lexical nem confiança.

**Evidência após o hardening portável:** no worktree atual, `go test ./...`, `go vet ./...`, `go build ./...` e `git diff --check` passaram. O teste direcionado `go test ./internal/evaluation -run TestEvaluateRejectsDriveQualifiedOrTraversingSources -count=1` passou em Windows e em Linux (`golang:1.27.3-alpine`). A saída local continuou com oito perguntas, Q07 recuperou `README.md`, sem paths absolutos; SHA-256: `0EB3CC8674C75F083B1D1A2DA400CDD5D8AD956C1A868A0D2BC0BCECED84811B`.

**Arquivos alvo:** `[NEW]` `cutler/cmd/cutler-eval/`; `[NEW]` `cutler/internal/evaluation/`; `[MODIFY]` `cutler/README.md`; `[MODIFY]` este épico e `cutler/LEARNINGS.md`.

### UC-00.05 — Publicar bundle curado em release oficial
Como mantenedor, quero publicar somente artefatos aprovados por uma tag oficial, para manter o histórico e o conteúdo privado fora de publicação pública.

**Status:** Concluído em 2026-12-13 como prévia privada. `main` no Gitea e no GitHub está no SHA `17907eeffb14dd3858baa2b634799a334fc21f3b`; a tag `v0.1.0-rc.1` aponta para esse SHA. Após a execução malsucedida `49118503145` não criar Release nem assets, a tag foi substituída para apontar ao commit corrigido; o workflow `49122685389` concluiu a publicação dos quatro assets. A Release foi observada como prerelease e não draft; o repositório GitHub estava privado e a API informou um colaborador em 2026-12-13. O pacote, manifesto, proveniência e hashes foram verificados, conforme evidência em `docs/plan/state/UC-CURRENT.md`. EPIC-00 permanece aberto por outros casos de uso.

**Aceite:** apenas a tag SemVer aprovada no manifesto pode iniciar a prévia privada; o pacote contém somente os destinos da allowlist curada e publica manifesto, proveniência e SHA-256 como assets separados. CI falho, tag inválida ou fora de `main`, manifesto ausente/inválido ou aprovação ausente não publica nada. O workflow GitHub valida o mesmo SHA antes do job publicador; somente esse job recebe `contents: write`, sem segredo de deploy.

**Cenários:**

```gherkin
Cenário: publicar somente o bundle aprovado
  Dado que CI está verde no Gitea, a tag SemVer aprovada aponta para `main` e o manifesto identifica os paths permitidos
  Quando a mesma tag é sincronizada ao GitHub privado
  Então o workflow verifica o SHA, reconstrói o pacote curado e publica somente os assets aprovados

Cenário: não publicar release sem aprovação ou bundle válido
  Dado que a tag, o status de CI, o manifesto ou a aprovação estão ausentes/inválidos
  Quando o workflow de release é iniciado
  Então nenhum asset é publicado e a falha é registrada
```

**Tasks:**

1. Definir manifesto, proveniência e destino de distribuição com o PO/EPIC-06. Aprovado pelo PO em 2026-12-13 para prévia privada `v0.1.0-rc.1`, direitos reservados e audiência dos colaboradores do repositório.
2. Implementar allowlist e empacotador determinístico; a variante distribuída do fixture remove o grupo `repository_policy`, a Q07 e referências ao README raiz/plano. O fixture interno do avaliador permanece intacto.
3. Criar workflow GitHub isolado para tags aprovadas, com validação no mesmo SHA, CI, e `contents: write` apenas no job publicador. O workflow não publica em Gitea.
4. Habilitar checks e proteção de `main` no Gitea/GitHub. Proteção no Gitea, promoção por PR, CI verde, gate de checksum e verificação dos assets da prévia privada foram concluídos. A tentativa `49118503145` falhou antes de criar Release/assets; após a correção, a tag passou a apontar para o SHA informado acima e `49122685389` publicou a prévia. A verificação não aprova distribuição pública.

**Arquivos alvo:**

- `[NEW]` `.github/workflows/release.yaml` — verifica tag e SHA, executa empacotamento e validador no job somente leitura; o job publicador verifica o digest transferido e publica os assets aprovados.
- `[MODIFY]` `.gitea/workflows/ci.yaml` e `.github/workflows/ci.yaml` — checks de pull request e push em `main`; ambos executam o teste regressivo; o GitHub declara `contents: read`, e o teste não usa token nem segredo.
- `[NEW]` `scripts/verify-release-archive.sh` — valida o sidecar com basename e compara o ZIP ao SHA-256 esperado, a partir de qualquer diretório de trabalho.
- `[NEW]` `scripts/test-verify-release-archive.sh` — testa o mesmo validador em CWD separado, com digest divergente e ZIP alterado.
- `[NEW]` `cutler/cmd/cutler-package/main.go` e `main_test.go` — empacotador determinístico, validação do manifesto, allowlist e proveniência; testes de falhas e origem imutável.
- `[NEW]` `cutler/docs/distribution/publication-manifest-v1.json` — versão aprovada, escopo, direitos e paths de origem/destino com hashes.
- `[NEW]` `cutler/docs/distribution/README-preview.md` e `fixtures/product-intelligence-v1.json` — README de prévia e fixture sanitizado compatíveis com o CLI distribuído.
- `[MODIFY]` `cutler/docs/plan/epics/epic-00-fundacao.md` — estado do UC e allowlist explícita de arquivos-alvo.
- `[MODIFY]` `cutler/docs/plan/state/UC-CURRENT.md` — estado da tentativa de release, causa-raiz e evidências Red/Green.
- `[MODIFY]` `cutler/LEARNINGS.md` — aprendizado do sidecar com basename e CWD.
- `[MODIFY]` `README.md`, `cutler/docs/plan/epics/epic-06-distribuicao-e-packs.md` e `CHANGELOG.md` — política transversal, decisão de distribuição e histórico do tema.

Os paths do bundle em si são definidos pela allowlist no empacotador e manifesto. Este UC exige Gate 2.5 para credenciais, permissões, isolamento e aquisição de blobs; a publicação usa runner hospedado GitHub, não o runner global Gitea.

### UC-00.06 — Completar a fundação da raiz do monorepo
Como mantenedor, quero arquivos transversais de orientação, configuração e histórico na raiz, para que os componentes do monorepo compartilhem convenções sem misturar governança do repositório com decisões específicas do Cutler.

**Status:** Concluído e integrado no merge `31ce8fe` (PR #2). A evidência registrada em UC-00.03 informa que o CI do PR passou antes da integração. Na verificação registrada à época, os seis arquivos transversais exigidos estavam rastreados; `AGENTS.md`, `LEARNINGS.md` e `CHANGELOG.md` mantinham os escopos definidos neste UC, e o changelog começava em `Unreleased`. `git show --check` no commit de inclusão `b511fe8` não apontou problemas de whitespace. `cutler/` conserva suas próprias especificações e aprendizados.

**DoR:**

- O `README.md` da raiz é a referência existente para layout, privacidade/publicação e política Git.
- O Cutler já possui `README.md`, `LEARNINGS.md`, `SPEC.md`, `DESIGN.md` e plano próprios em `cutler/`; documentos locais não devem duplicar essas decisões.
- `.gitignore` cobre somente artefatos de build/cache, arquivos de ambiente e resíduos locais pertinentes às stacks atuais ou previstas, preservando fontes e dados do projeto.
- A revisão confere as convenções do EditorConfig, normalização de finais de linha, limites entre os componentes e o diff Markdown/configuração.

**Aceite:**

- A raiz contém `AGENTS.md`, `LEARNINGS.md`, `.gitignore`, `.gitattributes`, `.editorconfig` e `CHANGELOG.md` com os escopos definidos no DoR.
- `AGENTS.md` complementa as regras globais com o mapa e os limites específicos do monorepo, sem copiá-las.
- `LEARNINGS.md` da raiz registra somente conhecimento transversal; aprendizados de produto permanecem em `cutler/LEARNINGS.md`.
- `CHANGELOG.md` tinha uma seção `Unreleased`, sem inventar histórico de releases, na verificação original deste UC.
- `git diff --check` passa; não há necessidade de executar testes de produto para esta fatia documental.

**Arquivos alvo:** `[NEW]` `AGENTS.md`; `[NEW]` `LEARNINGS.md`; `[NEW]` `.gitignore`; `[NEW]` `.gitattributes`; `[NEW]` `.editorconfig`; `[NEW]` `CHANGELOG.md`; `[MODIFY]` este épico.

**Deixados para depois:** `CHECKPOINT.md` não é necessário como fonte adicional de estado; se criado, seu papel é servir como índice/entrada breve para agentes, apontando aos registros canônicos sem duplicar seu conteúdo. `LICENSE` depende de decisão de licenciamento e distribuição; `SECURITY.md` depende de uma política de divulgação e contato; `CONTRIBUTING.md` pode ser criado quando houver fluxo para colaboradores externos.

## Saída

Repositório Git local e remoto privado configurados; política e teste de restauração definidos; decisão de stack/protocolo registrada; CI e DevSecOps desenhados; corpus piloto pronto e DoR para EPIC-01. Nenhum código de produto antes da aprovação do quarteto arquitetural.
