---
name: flutter-device-e2e
description: >
  Verificar um app Flutter num dispositivo real ou emulador por integration_test:
  subir o app REAL (SQLite/SharedPreferences reais), dirigir todas as telas por
  assercao computada (o modelo NAO le screenshot), entrar com dados e conferir o
  efeito (ex.: o dashboard reflete a venda). Use quando pedirem "execute no
  device/tablet", "inspecione as telas", "entre com dados", "verifique o
  dashboard", ou ao validar qualquer fluxo ponta a ponta num app Flutter. Cobre os
  gotchas que quebram E2E em device: teclado virtual deslocando o alvo do toque,
  BackButton localizado (pageBack() hardcoded em 'Back'), limpeza de estado entre
  runs e o placement do arquivo que mantem o gate sem device verde. NAO use
  automacao por ADB (input tap/text) — e antipattern no Flutter.
license: MIT
compatibility: Flutter >= 3.38, Dart >= 3.10; pacote integration_test (SDK); device Android/iOS via flutter test -d.
---

# flutter-device-e2e

Verificacao funcional de um app Flutter num device, dirigida por `integration_test`
e conferida por **assercao computada** (nao por screenshot).

## Quando usar

- Pedidos como "execute no device/tablet", "inspecione todas as telas", "entre com
  dados", "verifique o dashboard".
- Validar um fluxo ponta a ponta (registro -> home -> CRUDs -> dashboard) com
  **persistencia real**.

**Nao use** automacao por ADB (`input tap`/`input text`): no Flutter (Impeller/Skia)
o layout e desvinculado dos widgets nativos; o IME e assincrono, toques cegos
perdem foco/caracteres e o teclado muda as coordenadas. O `integration_test` e o
caminho sancionado.

## Pre-requisitos

- Device conectado: `flutter devices` / `adb devices -l`.
- Segredos por `--dart-define` (o `.env` nao entra no bundle do device).
- `integration_test` no `dev_dependencies`:

```yaml
dev_dependencies:
  flutter_test:
    sdk: flutter
  integration_test:
    sdk: flutter
```

## Placement (para o gate `flutter test` continuar verde)

`flutter test` (sem device) varre `test/**/*_test.dart`; um E2E ali **falha** (sem
plugin nativo). Coloque em `test/integration/` **sem** o sufixo `_test`:

```
integration_test/app_flow.dart   # fora do glob do gate; roda sob demanda
```

## Estrutura minima

`app.main()` sobe o app REAL (banco e prefs reais). Dirija por `find`/`tap` e
confira por `expect`.

```dart
IntegrationTestWidgetsFlutterBinding.ensureInitialized();
await app.main();
await tester.pumpAndSettle(const Duration(seconds: 3));
expect(find.byKey(const Key('registro_nome')), findsOneWidget);
```

## Gotchas que quebram E2E em device

1. **Teclado virtual desloca o alvo do toque** — com `resizeToAvoidBottomInset`, um
   `tap` logo apos `enterText` deriva um Offset que "would not hit test on the
   specified widget" (o botao foi empurrado/coberto). Feche o foco antes de tocar.
2. **`WidgetTester.pageBack()` quebra em app localizado** — ele procura hardcoded
   `find.byTooltip('Back')`; com locale pt-BR o tooltip e "Voltar". Volte pelo
   **tipo** (`find.byType(BackButton)`), independente de idioma.
3. **Estado persistente entre runs** — zere o app antes:
   `adb -s <device> shell pm clear <applicationId>`.
4. **Texto duplicado** — `find.text` pode achar 2 (ex.: rotulo do botao + titulo
   do dialogo). Use `findsWidgets` quando o texto aparece em mais de um lugar.
5. **Layout responsivo muda as telas** — ex.: um `AuthScaffold` troca de coluna
   unica para split `55/45` quando `largura >= 600`. Rode num device/superficie
   representativo.
6. **Silencio longo + `did not complete` = link perdido, nao stall** — um stall
   real falha no deadline da espera; dezenas de minutos sem evento no host e
   `No tests were found` indicam queda do observatory sobre o adb. Use espera
   com deadline + heartbeat `debugPrint` (visivel no logcat sem o host).
7. **Dump `disabled` nao prova botao desabilitado** — o `toString()` do
   `IconButton` imprime flags de diagnostico; `onPressed` nulo so se prova
   lendo o campo (`tester.widget<IconButton>(...).onPressed == null`).

Helpers prontos (toque com unfocus, voltar por tipo): `references/helpers.md`.

## Rodar

```bash
flutter test integration_test/app_flow.dart -d <device> \
  --dart-define=SECRET_KEY=<dev> --dart-define=APP_ENV=DEV
```

Uma execucao faz build + install + roda no device; conte ~1-2 min por iteracao.

## Interpretar

- Verde = o fluxo real passou. Cada `expect` e uma evidencia estruturada.
- **O E2E acha o que o widget test nao acha**: a suite de widget mocka callbacks e
  nao enxerga navegacao real (ex.: double-pop `onSaved` + `maybePop`) nem o banco
  real. Use-o como gate final de fluxo.
- Ao achar um bug, escreva a assercao do **comportamento correto** (nao do bug) e
  re-rode apos o fix — o E2E vira o teste de regressao.
