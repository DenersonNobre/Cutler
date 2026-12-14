---
name: flutter-internal-lib
description: >
  Use when consuming or releasing an internal Dart/Flutter library across
  separate repos via git+tag: declaring the dependency (git url + tag_pattern +
  committed pubspec.lock), SemVer ^0.x.y caret semantics, resolved-ref identity
  gates, offline pubspec_overrides.yaml cycles, melos single-package versioning
  of the library, and CI templates for producer and consumer. Also for "lib
  interna", upgrade de dependencia git, tag de release, lock com URL local.
---

# Biblioteca interna entre repos: git+tag + lock

## When to Use

- Adicionar ou upgrar dependência `git:` de biblioteca interna num app consumidor.
- Cortar release/tag de biblioteca Dart interna versionada com melos.
- Diagnosticar `resolved-ref` divergente da tag, lock com URL local/`file:`,
  ou `pub get` que reescreve o `pubspec.lock`.
- Montar CI de produtor ou consumidor sem gerenciador de SDK no runner.

## Modelo (regra do regime)

Para 1-N bibliotecas internas e 2-N apps na mesma rede, **sem registry**: o
consumidor declara a dep com `tag_pattern` e **commita o `pubspec.lock`**. O
lock é a trava do build (versão exata resolvida); a constraint `^0.x.y` é só a
faixa de aceitação. Sem lock commitado não há reprodutibilidade — o resolvedor
re-avalia a faixa em cada máquina.

```yaml
dependencies:
  <lib>:
    git:
      url: http://<git-host>/org/<lib>.git
      tag_pattern: v{{version}}
    version: ^0.1.0        # pre-1.0: ^ prende o minor (>=0.1.0 <0.2.0)
```

**Proibido** como dependência persistente: `path:` cross-repo, a lib como
membro de `workspace:`/melos do app, ou subtree/submodule co-desenvolvida —
todos recriam live-tree (mudança local propaga silenciosamente para outros
repos) ou fork. O lock não ancora `path:`.

## Consumidor — fluxo

1. Declarar a dep (bloco acima) no `pubspec.yaml` do app.
2. `puro flutter pub get` → resolve a tag e grava `resolved-ref` no lock.
3. Rodar os gates (ver `references/gates.md`): higiene do lock, identidade da
   tag, ausência de override local, env pinado.
4. Commitar `pubspec.yaml` + `pubspec.lock` **juntos** (constraint e trava).

Upgrade: patch flui com `puro flutter pub upgrade <lib>` (decisão explícita por
app); breaking pré-1.0 bumpa o minor da lib e **não flui** — edite a constraint
à mão. Sempre gates + commit depois.

## Produtor — fluxo (resumo)

1. `melos version` (single-package; config exata e ciclo completo em
   `references/release-cycle.md`) → bump no pubspec + tag anotada local.
2. **Release com consumidor-verificador**: validar a tag local no app real
   (via override offline, que resolve a tag do git local) **antes** de pushar.
3. `git push origin <tag>` — a tag nasce compilada por um consumidor real.

## Gotchas (o que quebra na prática)

- **`resolved-ref` é o SHA do OBJETO-TAG anotado, não do commit.** Comparar com
  a linha `^{}` (peelada) de `git ls-remote --tags` compara o valor errado —
  usar a linha não-peelada. `scripts/check-tag-identity.ps1` faz essa comparação.
- **Tag é âncora imutável**: nunca mover/force-tag. Tag ruim se conserta
  fix-forward (nova patch + nota no CHANGELOG) — git não tem yank.
- **`^0.x.y` pre-1.0**: mudança de API rotulada como `fix:` vira patch e flui
  para toda a frota no próximo upgrade — defeito de rotulagem que só aparece
  quando o consumidor sobe de versão.
- **Override offline (`pubspec_overrides.yaml`, gitignored)**: mesmo apontando
  via git+tag para o clone local, ele troca o transporte e **reescreve a URL do
  lock** enquanto ativo — nunca commitar o lock nesse estado. Ciclo de
  upgrade/release: remover override → `pub get` (lock volta à URL canônica) →
  gates → commit → recriar o override.
- **`flutter` nu do PATH ignora o `.puro.json`** do projeto (o shim fixa outro
  env): usar sempre `puro flutter`. O lock é trava do SDK também —
  `pub get --enforce-lockfile` como gate; se ele altera o lock sob o env
  pinado, é defeito (nunca "restaurar em silêncio").
- **melos single-package**: `versionPrivatePackages: true` é obrigatório (o
  default `false` **pula** package `publish_to: none` sem erro) e a 1ª tag é
  manual (o comando exige tag anterior).
- **2º consumidor**: peça pedida por um 2º app sai do 1º app **para a lib**
  (promoção), nunca copiada app→app — cópia recria fork.

## Gates

Enforcement mínimo sem CI — cada gate com **prova negativa versionada**
(fixture corrompida que faz o gate falhar):

1. **Higiene do lock** — sem URL local/`file:` e sem `source: path`, por campo
   `source:` (o descritor git contém `path: "."`; grep por substring `path:`
   acusa falso positivo).
2. **Identidade da tag** — `resolved-ref` == linha não-peelada de
   `git ls-remote --tags <url> refs/tags/v<versão>`.
3. **Env pinado** — `puro flutter --version` x o pin do `.puro.json`.
4. **Override ausente** no CI — `pubspec_overrides.yaml` não pode existir.

Detalhe de cada um e uso do script: `references/gates.md`.

## Checklist

- [ ] Dep com `tag_pattern: v{{version}}` + constraint `^0.x.y`; sem `path:`.
- [ ] `pubspec.yaml` e `pubspec.lock` commitados juntos.
- [ ] `resolved-ref` confere com a tag não-peelada no servidor (script).
- [ ] Lock sem URL local/`file:`; `pubspec_overrides.yaml` gitignored.
- [ ] Comandos via `puro flutter`; gates verdes antes do commit.
- [ ] Lib: `melos version` de `main`, tag validada por consumidor antes do push.
- [ ] Tag nunca movida; breaking pré-1.0 bumpa minor (constraint editada à mão).

## Arquivos desta skill

- `references/release-cycle.md` — ciclo de release do produtor: melos
  single-package, CI da lib, regras SemVer, promoção ao 2º consumidor.
- `references/gates.md` — os 4 gates, prova negativa, uso do script e ciclo do
  override.
- `scripts/check-tag-identity.ps1` — gate de identidade de tag (com `-SelfTest`
  sem rede; `Get-Help` para uso).
- Templates canônicos (fora da skill, no repo de oraculo):
  `agents/templates/flutter/` — `ci-lib.yml`, `ci-app.yml`,
  `pubspec-lib-melos.yaml`, `pre-commit-flutter`, `gitignore-flutter.template`.
