# Handoff atual — UC-00.05

**Status:** Concluído em 2026-12-13 como prévia privada. `main` no Gitea e no GitHub está no SHA `17907eeffb14dd3858baa2b634799a334fc21f3b`; `v0.1.0-rc.1` aponta para esse SHA nos dois remotos. A primeira execução, `49118503145`, falhou antes de criar Release ou assets. Só depois dessa falha a tag foi substituída para apontar ao commit corrigido; o workflow `49122685389` publicou quatro assets. A Release foi observada como prerelease e não draft, o repositório estava privado e a API informou um colaborador em 2026-12-13. Os bytes do pacote e seus metadados foram verificados conforme a evidência abaixo. A conclusão deste UC não fecha EPIC-00 nem autoriza distribuição pública; EPIC-06 permanece aberto.

## Interfaces

- Destino: GitHub Release privada em `DenersonNobre/Cutleria`; a release herda o acesso do repositório. Em 2026-12-13, a API informou um colaborador; essa contagem é observação datada, não uma garantia permanente de acesso.
- Fonte de verdade e gate principal: Gitea `BonuSoft/Cutleria`; a promoção oficial deve partir de `main` após CI aprovado.
- Artefato: ZIP de fonte do `cutler-search`, sem histórico Git e sem conteúdo operacional do monorepo; o manifesto, provenance e SHA-256 são assets separados.
- Aquisição de fontes: `git ls-tree` confirma modo `100644`/`100755` e tipo blob; `git cat-file blob <blob-sha>` fornece os bytes, sem ler fontes ou manifesto da working tree. A validação de `HEAD` e árvore limpa limita o empacotamento ao commit examinado.
- Versão aprovada pelo PO: `v0.1.0-rc.1`; indicação de direitos: reservados, sem concessão de licença aberta.
- A `main` do Gitea bloqueia push direto e exige `Cutler CI / verify (pull_request)`; CI de PR e de `push` passaram no SHA promovido. O GitHub privado foi sincronizado no mesmo SHA; GitHub Free não oferece branch protection para este repositório privado.
- O workflow GitHub aceita somente a versão aprovada, commit ancestral de `main`, repositório privado e ator `DenersonNobre`; ele não consulta o status do Gitea. Em 2026-12-13, `v0.1.0-rc.1` apontava ao SHA `17907eeffb14dd3858baa2b634799a334fc21f3b`; o run `49122685389` publicou os assets.

## Arquivos

- Empacotador: `cutler/cmd/cutler-package/`; manifesto: `cutler/docs/distribution/publication-manifest-v1.json`; workflow: `.github/workflows/release.yaml`.
- Allowlist: `cutler/go.mod`; `cutler/cmd/cutler-search/{main.go,main_test.go}`; `cutler/internal/search/{search.go,search_test.go}`; `cutler/docs/architecture/{SPEC.md,DESIGN.md}`; README e fixture curados, mapeados explicitamente a `cutler/README.md` e ao caminho de fixture esperado pelo CLI.
- O fixture curado remove `repository_policy`, Q07, a fonte README da raiz, `docs/plan/README.md` e metadados de avaliação internos. O fixture original de UC-00.04 não foi alterado.
- Excluídos: `cutler/cmd/cutler-eval/`, `cutler/internal/evaluation/`, `cutler/LEARNINGS.md`, `cutler/docs/plan/state/**`, `cutler/docs/plan/experimento-valor-v1.md`, `cutler/docs/plan/epics/**`, `cutler/docs/plan/README.md` e histórico Git.

## Pendências

- Nenhuma pendência restante para UC-00.05: a prévia privada foi publicada e os quatro assets foram verificados em 2026-12-13.
- EPIC-00 continua aberto por outros casos de uso da fundação. EPIC-06 continua aberto; distribuição pública depende de decisão separada sobre audiência, licença e proveniência.

## [EVIDÊNCIA] Publicação e verificação — 2026-12-13

### Leitura

- Gitea e GitHub `main`: SHA `17907eeffb14dd3858baa2b634799a334fc21f3b`; a tag `v0.1.0-rc.1` apontava para o mesmo SHA nos dois remotos.
- A execução anterior `49118503145` falhou na validação de checksum e não criou Release nem assets. A tag foi substituída somente depois dessa falha. A execução bem-sucedida foi `49122685389`.
- O repositório GitHub foi observado como PRIVATE; a Release como prerelease e não draft; a API informou um colaborador nessa data.
- A consulta não autenticada da Release e dos quatro endpoints diretos de assets retornou HTTP 404. Isso confirma que esses endpoints não estavam acessíveis anonimamente no GitHub nessa verificação; não permite inferir sobre cópias fora do serviço.

### Verificação

- Foram publicados quatro assets: ZIP curado, manifesto, proveniência e sidecar SHA-256.
- SHA-256 do arquivo: `421bb53f61f7c01abca4eca0dd132f97693103aae95fa2807866b47ce25c8d54`. SHA-256 do manifesto: `1e400a30a309630dcd31586ebb7289799d3ffbd971829ec563327ebaaf46c45c`.
- O `source_commit` e os hashes da proveniência correspondem ao commit e aos artefatos publicados. O manifesto contém nove destinos permitidos; todos os nove arquivos extraídos correspondem aos hashes declarados.
- O pacote extraído exatamente do asset passou `go test ./...`, `go vet ./...`, `go build ./...` e uma consulta do CLI.
- O Red/Green da regressão de sidecar e os testes do empacotador permanecem registrados nas seções seguintes. A validação da regressão automatizada usa o mesmo helper chamado pelo job de verificação.

### Confirmação

- A evidência confirma somente a prévia privada aprovada, com direitos reservados. Não comprova autorização para distribuição pública.
- UC-00.05 está concluído; EPIC-00 permanece aberto por outros UCs, e EPIC-06 permanece aberto até nova decisão de distribuição pública.

## Evidência de regressão do checksum

- **Red (fixture inicial):** comando `bash scripts/test-verify-release-archive.sh`, exit code 1, executado com o CWD diferente do diretório dos assets. O sidecar continha o basename `curated preview.zip`. Captura local: `%TEMP%\uc0005-release-archive-red.txt`. Saída literal:
  ```text
  sha256sum: 'curated preview.zip': No such file or directory
  curated preview.zip: FAILED open or read
  sha256sum: WARNING: 1 listed file could not be read
  ```
- **Green:** o mesmo comando passou depois de validar o sidecar dentro do diretório dos assets. O teste chama `scripts/verify-release-archive.sh` — o mesmo script chamado pelo job somente leitura `verify` — com ZIP sintético e basename `-curated preview.zip` (espaço e hífen inicial), a partir de CWD diferente; também rejeita SHA esperado divergente e ZIP alterado após gerar o sidecar. O validador também aceitou o ZIP real baixado do run `49118503145` com SHA-256 `421bb53f61f7c01abca4eca0dd132f97693103aae95fa2807866b47ce25c8d54`.
- **Fluxo de confiança:** `.gitea/workflows/ci.yaml` e `.github/workflows/ci.yaml` executam o teste; o GitHub declara `contents: read`, e o teste não usa token nem segredo; `.github/workflows/release.yaml` usa o helper antes do upload no job `verify`, também somente leitura. O job `publish` continua sem checkout/helper local, exige `digest-mismatch: error` no download e compara o SHA-256 do ZIP baixado ao output do job `verify` antes de criar a Release.
- **Causa-raiz:** o primeiro Gate 3 viu a correção inline sem teste automatizado, insuficiente para impedir regressão. O helper agora centraliza a validação exercida diretamente pelo teste e pelo workflow.

## Evidência de testes do empacotador

- **Red original registrada no handoff anterior:** os testes precederam a implementação e falharam por símbolos ainda inexistentes (`buildReleasePackage`, `approvedVersion`, `releaseProvenance`, `manifestFile`). Os logs exatos dessa execução não estão disponíveis; não são reproduzidos aqui como saída literal.
- **Red desta correção:** `go test ./cmd/cutler-package -run 'TestBuildReleasePackageRejects(DirtyWorkingTree|CommitDifferentFromHead)' -count=1` falhou: árvore suja e SHA divergente retornaram `nil`, evidenciando ausência das duas barreiras.
- **Red de aquisição:** `go test ./cmd/cutler-package -run TestReadGitBlobUsesCommittedBytesAfterWorkingTreeSymlinkSwap -count=1` falhou na compilação com `undefined: readGitBlob`.
- **Red de integração do workflow:** `go test ./cmd/cutler-package -run TestBuildReleasePackageAcceptsManifestRelativeToAbsoluteRepositoryRoot -count=1` falhou com `manifest path escapes repository root`, reproduzindo `-repo "$GITHUB_WORKSPACE"` junto com manifesto relativo.
- **Green deste contrato:** o mesmo teste direcionado passou após resolver manifesto relativo a partir de `repoRoot` e validar que o caminho resultante é o manifesto aprovado.
- **Green local:** `go test ./cmd/cutler-package -count=1` passou após a implementação, incluindo symlink na working tree, symlink Git (modo não regular), árvore suja, SHA divergente e hash de origem.
- **Segurança (follow-up focado):** Gate 2.5 aprovou a aquisição por blobs, confiança média. As chamadas Git desabilitam `refs/replace`; o gate não auditou novamente workflow, permissões ou configuração remota.
- **Verificações da preparação:** no workflow `49118503145`, passaram formatação Go, política e verificação de módulos, testes, vet, build, govulncheck, Gitleaks e empacotamento antes da falha no job publicador. A correção foi posteriormente integrada e o workflow `49122685389` publicou a Release. Os testes locais e remotos da correção passaram conforme essa execução; a validação dos bytes do pacote extraído está registrada acima.

## Próximo UC

- Seguir o próximo UC priorizado em EPIC-00. Para qualquer distribuição pública, obter nova decisão de audiência, licença e proveniência em EPIC-06.
