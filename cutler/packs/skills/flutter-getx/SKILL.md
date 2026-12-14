---
name: flutter-getx
description: >
  Use when building or maintaining a Flutter app that uses GetX (package:get) — state (Rx*/Obx),
  dependency injection (Get.put/lazyPut/find, bindings), routing (GetPage/GetMaterialApp/named
  routes) and GetX-specific testing (Get.testMode, Obx rebuild rules). Covers DI binding pitfalls,
  GetView vs Get.find, the improper-use-of-GetX rebuild trap, RouteAware refresh-on-return,
  GetResponsiveView breakpoints, GetConnect auth, and the GetX CLI on Windows. For the general
  Flutter/Dart material that used to sit here (VSA layering, sealed Result, SQLCipher migrations,
  sqflite FFI, widget/unit testing, Supabase, Dart Frog, Docker/CI) load
  agents/rules/topics/flutter.md instead.
---

# Flutter + GetX — referência da skill

Escopo desta skill: **o que é próprio do GetX**. O conhecimento geral de Flutter/Dart que
coexistia aqui foi movido para `agents/rules/topics/flutter.md`, que é onde a referência
transversal deve viver (tópico = conhecimento; skill = workflow/escopo).

## When to Use

- App Flutter **que depende de `package:get`** — estado `Rx*`/`Obx`, DI, rotas.
- Dependência cross-module em navegação híbrida/Desktop, onde `Get.find()` falha.
- Bug de rebuild do GetX ("improper use of a GetX has been detected").
- Testes de controller/widget em projeto GetX (`Get.testMode`, `Get.reset`).
- `get init`/`get create page` no Windows, e lint que conflita com o que a CLI gera.

**NÃO** é o destino para VSA genérica, `Result<T>`, SQLCipher, sqflite FFI, Supabase, Dart Frog ou
Docker/CI — esses estão em `agents/rules/topics/flutter.md`.

## GetX: DI, estado, rotas

### DI

- `Get.lazyPut` **recria a instância a cada injeção** (comportamento padrão). Para singleton usar
  `Get.put()`; para recriar se for removida da memória usar `fenix: true`.
- Preferir `GetView<T>` (acesso via `controller.`) em vez de `Get.find<T>()` no build.
- Resolver dependências no `onInit()` com `late final` + `Get.find()` evita injeção no construtor.
- **Binding não registrado na rota = controllers perdem referência** — vincular o Binding no `GetPage`
  (`binding: Binding()`).
- **DI lazy é atrelada a rotas e só resolve o módulo ativo.** Dependência cross-module: checar
  `Get.isRegistered<T>()` e invocar `Binding().dependencies()` manualmente antes do `Get.find<T>()`.
  Para controller persistente em navegação híbrida/Desktop, preferir `Get.put(Controller())` no
  `build()` em vez de `Get.find()`.
- `Get.snackbar()` falha em testes unitários sem árvore visual (falta `OverlayContext`) — encapsular
  a chamada e checar `Get.overlayContext` antes, ou testar propriedades reativas
  (`state.value`, `items.length`); usar `Get.testMode = true`.
- **Método `update` colide com `GetxController.update()`** — renomear para `edit()`.

### Estado

- `Rxn<String>()` é nullable; `''.obs` (`RxString`) tem sempre valor — escolher conforme nulabilidade.
- **`RxList<T>` NÃO expõe `assignAll()`** (diferente de `Rx<List<T>>`) — usar `items.value = data`.
- `late final` em serviços singleton impede reinicialização entre grupos de teste — unificar grupos
  ou usar `setUpAll` para init única.
- **Ler campos Dart planos dentro de `Obx` dispara `[Get] the improper use of a GetX has been
  detected`** — ler a coleção/estado REATIVO dentro do builder
  (`controller.dataset.any((i) => i.id == x.id)`), nunca uma cópia plain.
- **Refresh-on-return**: `didChangeAppLifecycleState` NÃO dispara em `Get.toNamed`/`Get.back` —
  padrão canônico é `RouteObserver<ModalRoute>` global (registrado em
  `GetMaterialApp.navigatorObservers`) + `StatefulWidget with RouteAware` (subscribe em
  `didChangeDependencies`, refresh em `didPopNext`). É a exceção ao "nunca StatefulWidget/setState" —
  o wrapper RouteAware precisa de `State`.

### Rotas / CLI (Windows)

- `get init` **falha no Windows** (terminal interativo não funciona em scripts) — usar
  `get create page` manualmente após `flutter create`.
- Re-rodar `get create page` **duplica rotas em `app_routes.dart`** — recriar o arquivo ou re-rodar
  `get init`.
- Após criar módulos GetX o app pode abrir o contador demo: `main.dart` ainda é o template — conectar
  `GetMaterialApp(initialRoute: AppPages.INITIAL, getPages: AppPages.routes)`. `flutter analyze`/`test`
  passam mesmo com o app desconectado das rotas.
- `GetView` com campos Rx não-const quebra construtor `const` em `GetPage` — remover `const` do
  `GetPage`.
- Renomear pastas de controllers com `Move-Item` falha com paths aninhados — usar Python
  `shutil.move` ou recriar com `get create page`.
- **Responsividade nativa GetX**: `GetResponsiveView` com `alwaysUseBuilder: true` e breakpoints
  phone `<600` / tablet `600-1200` / desktop `≥1200` — alternativa ao `LayoutBuilder` (camadas) quando
  se quer telas separadas por forma.
- Lints que conflitam com GetX: `constant_identifier_names: false` (CLI gera SCREAMING_CASE) e
  `unnecessary_overrides: false` (onInit/onClose).

### Networking

- **`GetConnect`** (nativo GetX): já inclui JSON decoding, timeout e headers default — sem
  `dart:convert` no consumer; auth via `httpClient.addRequestModifier<dynamic>` injetando
  `Authorization: Bearer` lendo o token de `GetStorage()`.

### Testes em projeto GetX

- `Get.testMode = true` + `Get.reset()` no `tearDown`; fluxos de dialog/rota exigem `testWidgets` +
  `GetMaterialApp(home: Scaffold())` e `Get.back(result: true)` programático — plain `test()` estoura
  com "Null check operator used on a null value".
- Widget tests de layout (viewport, overflow, SharedPreferences, I/O real) **não** são específicos de
  GetX: ver "Testes Flutter/Dart" em `agents/rules/topics/flutter.md`.

## GetX Architecture Guide: Command Pattern & Clean Architecture
- **Avoid Imperative Loaders**: Never pollute GetxControllers with loading = true/false booleans.
- **Use the Command Pattern**: Implement a generic reactive Command class that wraps UseCases. It should hold RxBool isExecuting, RxBool canExecute, and an Rx<Result> to enforce Unidirectional Data Flow (UDF).
- **Domain vs Presentation**: Do not place UI side effects (e.g., Get.snackbar) inside UseCases. UseCases return a Result<T,E> and the Presentation layer (View or Controller's command listener) reacts to it.
