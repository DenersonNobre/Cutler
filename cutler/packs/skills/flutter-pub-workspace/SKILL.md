---
name: flutter-pub-workspace
description: >
  Use when structuring a multi-package Flutter/Dart monorepo with native pub
  workspaces (no melos), or pinning the Flutter/Dart SDK with Puro on Windows.
  Covers the root placeholder package with workspace members and resolution:
  workspace, bare-name cross-member dependencies, the single root lockfile, where
  to run pub get / flutter commands, adding members, .puro.json env pinning,
  .vscode/settings.json SDK paths, the shared pub cache, and SDK-mismatch
  diagnosis from pubspec.lock.
---

# Flutter/Dart Monorepo (pub workspaces) + Puro — Referência

## When to Use

- Estruturando um projeto multi-package Flutter/Dart sem melos (pub workspaces nativos).
- Pinnando o SDK Flutter/Dart do projeto com Puro e configurando o editor.
- Diagnosticando erro de SDK/versão ("blame a machine antes de blamar o código").
- Adicionando um terceiro package ao workspace.

## Pub workspaces (substitui melos)

- **Root é um package placeholder** que só orquestra: `pubspec.yaml` na raiz com
  `name: <root>` e `workspace: [<lib>, <app>]` — não é app, não tem lib própria.
- **Membros declaram `resolution: workspace`** no próprio `pubspec.yaml` — sem
  dependency path/git e sem melos.
- **Dependência cross-member é por nome puro**: `nome_do_lib:` sem versão e sem path
  (a resolução vem do workspace).
- **Lockfile único na raiz**: `pubspec.lock` e `.dart_tool/package_config.json`
  só existem no root; os membros não têm lockfile próprio.
- **Pacotes do workspace NÃO aparecem no `pubspec.lock`** — se procurou e não
  achou, não é bug; é o mecanismo.
- Onde rodar cada comando:
  - `dart pub get` — na raiz (resolve todo o workspace).
  - `flutter run` / `flutter test` / `flutter analyze` — **dentro do package do
    app** (membro que é app), não na raiz.
- Adicionar um membro: criar o package com `resolution: workspace`, incluir o nome
  na lista `workspace:` da raiz, rodar `dart pub get` na raiz.

## Puro (gerenciador de SDK Flutter/Dart, Windows)

- **`.puro.json` na raiz do repo** é o vínculo de ambiente:
  `{"env": "stable"}` — o nome referencia um ambiente Puro que pinna o SDK.
- **Editor resolve o SDK via Puro**: `.vscode/settings.json` com
  `dart.flutterSdkPath` / `dart.sdkPath` apontando para
  `<Puro>/envs/<env>/flutter`.
- **Pub cache compartilhado entre ambientes**: `<Puro>/shared/pub_cache` (fora dos
  envs) — trocar de env não re-baixa packages.
- **O lockfile captura o SDK resolvido**: bloco `sdks:` do `pubspec.lock`
  (ex.: `dart: ">=3.10.3 <4.0.0"`, `flutter: ">=3.38.4"`). Antes de culpar uma
  incompatibilidade de SDK, conferir `pubspec.lock` `sdks:` e o `.puro.json` —
  o resolved pode ser MAIS novo que a constraint do `pubspec.yaml`.
- Verificar o env ativo: `puro env` / `puro versions`; o SDK usado pelos comandos
  `flutter`/`dart` é o do env, não o instalado globalmente.

## Gotchas

- Rodar `flutter` da raiz do workspace (placeholder) falha ou age no lugar errado —
  os comandos do app rodam no diretório do membro-app.
- Misturar `resolution: workspace` com dependency `path:` no mesmo workspace é
  receita de conflito de resolução — manter um estilo só.
- Barrel do package compartilhado re-exportando deps de terceiros
  (`export 'package:get/get.dart'`) faz o app importar um símbolo só, mas acopla
  o app ao conjunto de deps do lib — decidir consciente do trade-off.
- Sem CI no repo, a versão resolvida fica só no lockfile — fixar o env do Puro é
  o que dá reprodutibilidade entre máquinas.

## Checklist

- [ ] Root placeholder com `workspace:` listando todos os membros.
- [ ] Cada membro com `resolution: workspace`.
- [ ] Deps cross-member por nome puro (sem version/path).
- [ ] `dart pub get` na raiz OK; app roda `flutter run/test/analyze` no membro.
- [ ] `.puro.json` no repo; `.vscode/settings.json` apontando o SDK do env.
- [ ] `pubspec.lock` versionado (é a trava do SDK + deps).
