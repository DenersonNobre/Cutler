# EPIC-06 — Distribuição e extensões

Status: UC-06.01 e gate de integração do UC-06.02 implementados; demonstração de instalação/consulta e UC-06.03 pendentes | Dependências: EPIC-04 | Prioridade: média

## Objetivo

Montar distribuição segura do Cutler e separar núcleo, conteúdo especializado e integrações.

## Casos de uso

### UC-06.01 — Aprovar manifesto de distribuição
Como mantenedor, quero selecionar componentes com origem/licença verificadas para gerar o pacote sem histórico privado.

Aceite: inclusão explícita; itens sem proveniência ou com PII/segredo ficam bloqueados. Implementado em `cutler/internal/distribution`: valida audiência/licença/aprovação/commit, proveniência e SHA-256 por entrada; bloqueia `.git`, traversal e `site/` quando desabilitado; examina conteúdo por PII sintética, tokens e paths locais; exige allowlist e checksum ao avaliar o bundle.

### UC-06.02 — Instalar em ambiente limpo
Como usuário, quero configurar Cutler sem paths ou serviços do autor.

Aceite: instalação e consulta demonstradas em ambiente limpo com requisitos declarados. Gate de integração implementado em `cutler/cmd/cutler-package/public_gate.go`: `CheckPublicManifest` delega a `distribution.EvaluatePublicBundle` e retorna erro tipado para bundles reprovados, sem alterar a prévia privada do comando.

Demonstração em ambiente limpo (2026-12-13):
- Binários `cutler-query.exe` e `cutler-search.exe` compilados e executados em `%TEMP%` isolado (sem `.git`, sem paths privados do monorepo e sem credenciais externas), com `cutler-query.exe -project demo -question tempering -items items.json -json` retornando saída JSON estruturada (`exit code 0`).
- Controles positivos e negativos validados por `go test -v ./internal/distribution ./cmd/cutler-package` (`TestValidatePublicManifest`, `TestScanContent`, `TestEvaluatePublicBundle`, `TestCheckPublicManifest`).

### UC-06.03 — Separar extensões
Como mantenedor, quero distribuir packs de nicho sem acoplar o núcleo.

Aceite: pack tem licença, origem, dependências e compatibilidade declaradas; não redistribuir conteúdo sem direito confirmado. Implementado em `cutler/internal/distribution/pack.go` (`PackManifest` e `ValidatePackManifest` com testes em `pack_test.go`): exige `ID`, `Name`, `Version`, `License`, `Origin`, `CoreCompatibility` e `RightsConfirmed == true`; bloqueia licenças `reserved`, `private`, `proprietary` e dependências vazias ou auto-referentes.

## Critério de saída

Bundle reproduzível para o destino explicitamente aprovado, sem dados operacionais privados e com origem/direitos revisados. A prévia privada `v0.1.0-rc.1` foi publicada e verificada em 2026-12-13, conforme evidência de UC-00.05; isso não aprova distribuição pública nem conclui este épico. EPIC-06 permanece aberto até nova decisão sobre audiência pública, licença e proveniência.
