# Helpers (test/integration)

Snippets prontos para E2E em device. Copie para dentro do arquivo de teste.

## Toque robusto (fecha o teclado antes)

```dart
Future<void> settle(WidgetTester tester, [int s = 2]) =>
    tester.pumpAndSettle(Duration(seconds: s));

Future<void> tocar(WidgetTester tester, Finder f) async {
  FocusManager.instance.primaryFocus?.unfocus(); // teclado virtual desloca o alvo
  await tester.pumpAndSettle();
  await tester.ensureVisible(f);
  await tester.pumpAndSettle();
  await tester.tap(f, warnIfMissed: false);
  await tester.pumpAndSettle();
}
```

## Voltar por tipo (independente de idioma)

```dart
Future<void> voltar(WidgetTester tester) async {
  final back = find.byType(BackButton); // pageBack() busca byTooltip('Back') -> quebra em pt-BR
  expect(back, findsWidgets, reason: 'botao de voltar no AppBar');
  await tester.tap(back.first);
  await tester.pumpAndSettle();
}
```

## Reset de estado antes de rodar

```bash
adb -s <device> shell pm clear <applicationId>   # ex.: br.app.vendas.vendas
```

## Diagnostico quando um `expect` falha

Imprima o texto visivel para saber em que tela voce parou:

```dart
debugPrint(
  'TELA: ${tester.widgetList<Text>(find.byType(Text)).map((t) => t.data).whereType<String>().toList()}',
);
```

## Heartbeat durante a espera (distingue stall real de link perdido)

`flutter test` no device fala com o host pelo observatory sobre adb (wifi e
lento e cai). Se o host imprime o teste e depois silencia por dezenas de
minutos ate `did not complete` + `No tests were found`, o teste NAO travou:
o host perdeu o device. Um stall real de rota falha em segundos, no deadline
da espera. Sem heartbeat no device, os dois casos sao indistinguiveis no host.

```dart
Future<void> esperarPor(
  WidgetTester tester,
  Finder alvo, {
  Duration limite = const Duration(seconds: 30),
}) async {
  debugPrint('[E2E] esperarPor $alvo (limite ${limite.inSeconds}s)');
  final fim = DateTime.now().add(limite);
  var ultimoBeat = DateTime.now();
  while (DateTime.now().isBefore(fim)) {
    if (alvo.evaluate().isNotEmpty) {
      debugPrint('[E2E] OK $alvo');
      return;
    }
    if (DateTime.now().difference(ultimoBeat).inSeconds >= 10) {
      ultimoBeat = DateTime.now();
      debugPrint('[E2E] ... aguardando $alvo.');
    }
    await tester.pump(const Duration(milliseconds: 100));
  }
  debugPrint('[E2E] TIMEOUT $alvo.');
  fail('timeout de ${limite.inSeconds}s esperando $alvo.');
}
```

Regras: toda espera tem deadline e termina em `fail()` (nunca loop aberto);
o heartbeat vai ao logcat (`adb logcat -d | Select-String '\[E2E\]'`), que
sobrevive a perda do host; rode com `--no-uninstall` para pericia post-mortem
e `adb shell settings put system screen_off_timeout 1800000` para a tela nao
apagar no meio do fluxo.

## Dump `disabled` nao prova `onPressed` nulo

`ButtonStyleButton.debugFillProperties` emite `FlagProperty('enabled', ...,
ifFalse: 'disabled')`: um `IconButton` com `(..., disabled, disabled, ...)` no
`toString()` pode ter `onPressed` valido — o dump sugere, nao prova. Antes de
concluir "botao desabilitado", leia o campo:

```dart
final botao = tester.widget<IconButton>(find.byKey(const Key('sua-chave')));
debugPrint('[E2E] onPressed null? ${botao.onPressed == null}');
```
