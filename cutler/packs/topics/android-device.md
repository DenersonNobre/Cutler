# Device lab Android (ADB, OEMs) — instalacao, permissoes e vigilia

Conhecimento transversal para E2E/instalacao em device fisico Android via ADB
(complementa a skill `flutter-device-e2e`, que cobre a conducao do teste).
Vale para qualquer app, Flutter ou nativo.

## MIUI recusa `adb install` com `INSTALL_FAILED_USER_RESTRICTED` (intermitente por sessao)

- **Sintoma medido**: `adb install -r -t app-debug.apk` retorna
  `Failure [INSTALL_FAILED_USER_RESTRICTED: Install canceled by user]` em
  rajada; o **mesmo comando, sem mudar nada no aparelho**, retorna `Success`
  em outra sessao (logcat: `PACKAGE_ADDED`). Sem correlacao com configuracao.
- **Causa**: o instalador MIUI recusa *aquela sessao* de instalacao (fluxo de
  verificacao/confirmacao), nao ausencia de caminho, cabo ou permissao. Erro
  com o device em `device` nao e bloqueio de ambiente.
- **Fix (nesta ordem, custo crescente)**:
  1. Retentar o `adb install` puro (a intermitencia resolve sozinha parte das vezes).
  2. `adb shell settings put secure adb_install_need_confirm 0` (persiste; suprime o pedido de confirmacao por instalacao).
  3. `adb push <apk> /data/local/tmp/x.apk` + `adb shell pm install -r -t /data/local/tmp/x.apk` (via alternativa que passou quando o streamed install recusava).
- **Regra de metodo**: `INSTALL_FAILED_*` com o device em `device` se resolve
  **retentando e lendo o logcat**, nunca declarando "ambiente bloqueado" a
  partir da string de erro. Atribuicao sem reteste ("falta habilitar X") e
  especulacao apresentada como causa — e se refuta no proximo `Success`.

## `pm clear` revoga permissoes de runtime (falso negativo de GPS/camera)

- **Sintoma**: apos `adb shell pm clear <applicationId>`, o primeiro acesso a
  recurso com permissao de runtime abre o **dialogo nativo** — que o
  `integration_test` nao consegue tocar — e o teste falha por motivo errado.
- **Fix**: reconceder logo apos o clear, antes de rodar:
  `adb shell pm grant <applicationId> android.permission.ACCESS_FINE_LOCATION`
  (e `ACCESS_COARSE_LOCATION`). Reinstalacao com `-r` preserva dados e grants;
  o clear nao.
- **Regra**: todo reset de estado via `pm clear` termina em regrant das
  permissoes que o fluxo exige; teste que falha no dialogo nativo testa o
  reset, nao o app.

## Tela apagando no meio de fluxo longo

- `adb shell settings put system screen_off_timeout 1800000` (30 min) antes de
  suites longas (build + install + execucao passam de 10 min). Tela apagada
  congela frames e o host interpreta como stall.
