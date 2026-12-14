# Ciclo de release do produtor (biblioteca interna)

Profundidade para o fluxo "Produtor" do SKILL.md. Fonte: modelo verificado em
2026-10 para libs internas sem registry — não depende de pub.dev nem de CI
obrigatória.

## melos single-package (a lib É o root do repo)

Scaffold canônico: `agents/templates/flutter/pubspec-lib-melos.yaml` (no repo
de oraculo). Campos que importam e por quê:

```yaml
melos:
  useRootAsPackage: true      # root do repo é o pacote (sem subdirs de membros)
  versionPrivatePackages: true  # OBRIGATÓRIO: default false PULA package
                                # publish_to: none SEM erro algum
  command:
    bootstrap:
      enforceLockfile: true    # bootstrap não re-resolve por cima do lock
    version:
      branch: main             # release só a partir de main
```

Ciclo:

1. `puro flutter pub get` e suíte verdes no estado a releasear.
2. `melos version` (interativo) ou `melos version --yes --conventional-commits`
   em headless — bump no `pubspec.yaml` + criação da **tag anotada**.
   - **A 1ª tag é manual** (`git tag -a vX.Y.Z -m ...`): o comando exige uma
     tag anterior como ponto de partida.
   - `fetchTags: true` (default) exige `origin` alcançável — sem rede o
     comando falha antes de versionar.
3. **Validação pelo consumidor (obrigatória, custo zero de infra)**: com a tag
   só local, o app consumidor roda o ciclo de override (ver `gates.md`) para
   resolver **a tag do git local**, compila e roda a suíte. Só depois:
4. `git push origin main --follow-tags` — a tag chega ao servidor já validada.

## Regras SemVer pré-1.0 com caret

- `^0.x.y` = `>=0.x.y <0.(x+1).0` — o **minor é o breaking**, o patch é fluente.
- Breaking: bump manual do minor (`0.1.3` → `0.2.0`). Cada consumidor edita a
  constraint à mão (a faixa do caret não cobre) — release note precisa dizer isso.
- Patch compatível: bump patch; consumidores sobem com
  `puro flutter pub upgrade <lib>` — decisão explícita por app, nunca global.
- **Rotular mudança de API como `fix:`** = patch que flui para a frota inteira
  no próximo upgrade. Mudança de API sempre bumpa minor (pré-1.0) — é a
  embalagem do version que comunica o breaking, não o CHANGELOG.
- **Tag imutável**: nunca `git tag -f`, nunca deletar tag publicada. Ruim →
  nova patch corretiva + nota no CHANGELOG (fix-forward).

## CI da lib (sem gerenciador de SDK no runner)

Template: `agents/templates/flutter/ci-lib.yml`. Três eixos:

1. **SDK pinado**: o runner não tem Puro — baixa o tarball stable na versão do
   `.puro.json` e usa o pin como gate (mesma versão em toda a frota).
2. **`flutter pub get --enforce-lockfile` + `analyze --fatal-infos` + `test`**:
   se o env pinado reescreve o lock, a CI falha — o lock é contrato, não
   sugestão.
3. **Tag == version do pubspec** (só em push de tag): `v0.2.0` no ref e
   `version: 0.2.0` no pubspec precisam casar — pega tag cutada na versão errada.

## CI do consumidor

Template: `agents/templates/flutter/ci-app.yml`. Além do SDK pinado:

1. **Higiene do lock commitado**: `pubspec_overrides.yaml` ausente e lock sem
   `file:`/URL de drive local/`source: path` (lido do `git show HEAD:pubspec.lock`,
   não do workspace — o workspace pode ter override local legítimo).
2. **Auth de dep git privada fora do checkout**: `git config url."http://$TOKEN@<host>/".insteadOf`
   — o pub clona a lib por fora do checkout da pipeline, então o token precisa
   valer para o clone gerado pelo resolvedor, não só para o checkout.

## Promoção ao segundo consumidor

Regra: funcionalidade pedida por um 2º app **sai do 1º app para a lib**
(promoção — vira API da lib com testes e release própria), nunca é copiada
app→app. Cópia diverge em duas codebases e recria o fork que o regime de
git+tag existe para evitar.
