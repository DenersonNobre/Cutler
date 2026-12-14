# Flutter / Dart — aprendizados transversais

Conhecimento técnico verificado em projetos Flutter/Dart que vale para qualquer repo da stack
(triage da regra de ouro: exclusivo de um repo → `LEARNINGS.md` daquele projeto).

## Formatação de Campos ao Digitar e Máscaras Dinâmicas com `kortex_lib/brlib` (2026-11-25)

- **Aproveitamento de Formatters Canônicos**: Em projetos que utilizam a suíte Kortex, evite criar formatters customizados ou depender de bibliotecas externas avulsas para formatação de dados brasileiros. Utilize `package:kortex_lib/brlib/brlib.dart`.
- **Máscaras Prontas**:
  - `DocumentInputFormatter`: detecta o comprimento dos dígitos digitados e alterna perfeitamente entre máscara de CPF (`<cpf>`) e CNPJ (`00.000.000/0000-00`).
  - `PhoneBrInputFormatter`: lida nativamente com 10 e 11 dígitos para telefones celulares e fixos.
  - `CepInputFormatter`: formata instantaneamente CEPs (`00000-000`).
  - `CurrencyInputFormatter`: formatação monetária segura em tempo real (R$).
  - `DateInputFormatter(format: 'dd/MM/yyyy')`: formata datas durante a digitação no padrão brasileiro.

## Upsert SQLite Resiliente em Flutter/Sqflite (`ConflictAlgorithm.replace`) (2026-11-25)

- **Armadilha de Raw SQL `ON CONFLICT`**: Queries manuais `db.execute('INSERT ... ON CONFLICT(key) DO UPDATE...')` falham em versões antigas do SQLite ou geram divergências de sintaxe entre compilações móveis (Android NDK / iOS) e desktop FFI (`sqflite_common_ffi`). Android 10 (API 29) embarca SQLite 3.22.0; `ON CONFLICT(...) DO UPDATE` exige 3.24+ — o host/FFI moderno não detecta a quebra.
- **Padrão Seguro**: Utilize sempre o método nativo `db.insert(table, map, conflictAlgorithm: ConflictAlgorithm.replace)`. O sqflite executa o upsert de forma atômica e compatível com qualquer versão do engine subjacente.
- **Caveat do `INSERT OR REPLACE` / `replace`**: substitui a linha inteira (não faz merge parcial de colunas). Só é seguro quando o mapa contém **todas** as colunas relevantes e a tabela não depende de `rowid` estável referenciado por FKs. Se precisar de merge parcial, prefira update-then-insert transacional.

## Cifragem de campo PII em SQLite (at-rest, fail-closed) (2026-11-25)

- **Quando usar**: PII sensível persistida em SQLite local sem full-db encryption. É mitigação de campo, não substituto de SQLCipher/criptografia de disco quando o requisito exigir DB inteiro.
- **Padrão**: porta `ICipher` (encrypt/decrypt retornando `Result<String, ValidationError>`), impl AES-GCM 256 com chave 32 bytes gerada uma vez e persistida em `flutter_secure_storage` (opções endurecidas: iOS `first_unlock_this_device`, Android `encryptedSharedPreferences: true`).
- **Formato versionado**: prefixar ciphertext (`enc:v1:<base64(iv+ciphertext)>`) para permitir rotação/migração futura; `decrypt` rejeita payload sem prefixo conhecido.
- **Fail-closed**: repo falha com código de domínio se cifrador ausente/indisponível ao salvar ou ler campo protegido; nunca persistir PII em claro por fallback silencioso. A coluna no SQLite armazena só o ciphertext.
- **Wiring**: instanciar cifrador no composition root (`AppServices`) e injetar em rotas/repos; consumidores não criam cifrador ad hoc.
- **Testes**: fake cipher determinístico para repo/controller; cobrir round-trip, IV aleatório (ciphertexts diferentes), payload inválido fail-closed, e ausência de cifrador. Repositórios em memória/test double devem espelhar a mesma invariante de fail-closed.
- **Capacidade**: expor flag/capability derivada da presença real do cifrador; ao mudar flag para disponível, atualizar testes que assumiam indisponibilidade e documentar residual (LGPD base legal/retenção, full-db, iOS, Keystore por fabricante).

## Composition Root Enxuto (`AppServices`) e Route Bindings por Módulo (2026-11-24)

- **Evitar Saco de Gatos de Repositórios na Raiz**: O composition root raiz do aplicativo deve se chamar `AppServices` e conter **exclusivamente** infraestrutura, serviços de hardware e plataforma (`database`, GPS, biometria, secure storage). Nunca instanciar ou concentrar dezenas de repositórios de domínio em um único objeto de composição raiz.
- **Route Bindings nos Módulos (`*Routes.fromDatabase`)**: Cada bounded context/módulo é dono de seus próprios repositórios e controllers. O módulo expõe uma factory de rotas (ex.: `CustomersRoutes.fromDatabase(db)`) que constrói seus repositórios sob demanda e escopa as controllers via `appScopedRoute` com descarte determinístico no pop.
- **Resultado**: A classe raiz do app e o `main.dart` permanecem puramente declarativos e enxutos (~10-15 linhas), sem tocar em regras de negócio.

## Armadilha: SQLite FFI em `testWidgets` e Deadlock na Zona `FakeAsync` (2026-11-24)

- **Sintoma**: Testes de widget (`testWidgets`) congelam ou falham por timeout (ex.: 10 minutos) quando o app shell é instanciado com uma conexão real do `sqflite_common_ffi` (`databaseFactoryFfi`).
- **Causa Raiz**: O Flutter Test roda `testWidgets` sob a zona síncrona `FakeAsync` para controlar o avanço virtual do tempo. O driver SQLite FFI despacha operações de I/O em isolate ou thread pool nativo do SO. O microtask loop do `FakeAsync` não avança enquanto aguarda conclusões assíncronas externas de isolates nativos sem intervenção explícita.
- **Soluções Recomendadas**:
  1. Em testes de widget do app shell / smoke tests, mantenha a conexão de banco opcional no container de serviços (`AppServices.database?`) e execute com `database: null`, injetando fakes puros em memória.
  2. Para testes que exigem banco real integrado, prefira testes normais de unidade/integração (`test(...)`) fora do `testWidgets`.
  3. Caso o `testWidgets` necessite estritamente do banco real, envolva as inicializações assíncronas do banco em `await tester.runAsync(() async { ... })`.

## Convenção `I-` para abstrações em Dart (decisão de dono, 2026-10-06)

- Toda interface/classe abstrata — incluindo `sealed` — leva prefixo `I`
  (`IResult`, `IFailure`, `IController`, `IModalPresenter`); classes concretas
  não levam (`Success`, `Failure`, `ValidationFailure`).
- Prevalece sobre o idioma Dart (Effective Dart desaconselha prefixo húngaro)
  por decisão explícita do dono; vale para os repos Flutter/Dart dele, não como
  regra geral. Em repo sem essa decisão registrada, seguir o idioma Dart (sem `I`).
- Efeito prático que motivou o registro: base selada `IResult` × subtipo `Failure`
  × payload `IFailure` não colidem, o que elimina nomes-workaround do tipo
  `FailureResult` e devolve a simetria `Success`/`Failure`.

## Convenção de Barrels com prefixo `.` (decisão de dono, 2026-10-09)

- Em projetos Flutter/Dart, arquivos de barrel utilizam prefixo de ponto no nome:
  `.<nome>.dart` (ex.: `.index.dart` por pasta, `.domain.dart`, `.config.dart`,
  `.migrations.dart`, etc.). Na estrutura canônica POC (`kortex/poc/lib`), cada
  pasta de camada expõe seu barrel como `.index.dart` (`domain/.index.dart`,
  `data/.index.dart`, `commands/.index.dart`, `features/.index.dart`).
- **Motivação**: garantir que o barrel de exportação da camada/módulo seja sempre o primeiro
  arquivo ordenado visualmente na listagem de arquivos da IDE/árvore de diretórios, facilitando
  a identificação imediata da fronteira pública da pasta.
- Consumidores externos e barrels guarda-chuva importam/re-exportam o barrel pontuado
  (ex.: `export 'domain/.index.dart';` ou `import '.../domain/.index.dart';`).

### Limite medido (2026-11-20): dotfile NÃO embarca no `dart pub publish`

- **Prova diferencial:** `dart pub publish --dry-run` listou todos os `*.dart` da camada e **omitiu o barrel pontuado**; renomeando o MESMO conteúdo para nome sem ponto, ele apareceu no archive. Nome — não conteúdo, não `.gitignore` — é o critério de exclusão.
- **Consequência:** barrel público que reexporta via dotfile quebra o pacote publicado (o `export` aponta para arquivo inexistente no archive).
- **Escopo da convenção acima:** prefixo `.` vale para código **não publicado** (apps, monorepos internos — ordenação e fronteira visual continuam valendo); **pacote publicado no pub.dev usa barrel sem ponto**.

## Integração CQRS com `Command` de biblioteca interna (decisão de dono, 2026-10-09)

O padrão `Command<TSuccess, TFailure, TParam>` de biblioteca interna (`package:<lib>/core/patterns/command.dart`) fornece a ponte ideal entre a reatividade da UI do Flutter e as mutações (Commands) dos UseCases:

1. **Eliminação de Boilerplate no Controller**:
   - `Command` encapsula a ação assíncrona e gerencia nativamente `isExecuting` (`Observable<bool>`), `canExecute` (`Observable<bool>`) e `result` (`Observable<IResult<TSuccess, TFailure>?>`).
   - Elimina a necessidade de criar campos manuais `isLoading = false.obs` ou múltiplos `try/catch` para cada botão/ação de formulário.
   - Chamadas concorrentes são ignoradas nativamente enquanto uma execução já está em curso.

2. **Padrão de Ligação (Wiring)**:
   - O Controller injeta a Facade de Casos de Uso (`IUseCases`) do módulo.
   - Para cada mutação (salvar, excluir, parcelar), o Controller declara um `Command` apontando para o método da facade:

```dart
class CartoesController extends GetxController {
  final ICartoesUseCases uc;

  // Command reativo de biblioteca interna encapsula a mutação
  late final salvarCommand = Command<Cartao, IFailure, Cartao>(
    (cartao) => uc.save(cartao!),
    mapException: (error, _) => DatabaseFailure(error.toString()),
  );

  CartoesController(this.uc);

  @override
  void onClose() {
    salvarCommand.dispose();
    super.onClose();
  }
}
```

3. **Consumo na View**:
   - Botão de ação liga o estado reativo (`salvarCommand.isExecuting` para spinner de progresso, `salvarCommand.canExecute` para habilitação).
   - O disparo aciona `salvarCommand.run(cartao)` de forma limpa e sem acoplamento a frameworks de mensageria.

## Migração GetX → Flutter/Dart nativo (dependência zero de `package:get`)

Mapeamento verificado (2026-09) ao remover GetX de um kernel multi-package:

| GetX | Substituição nativa |
|------|---------------------|
| `Rx<T>` / `.obs` | `ValueNotifier<T>` (público, para `ValueListenableBuilder`) |
| `GetxController` | `ChangeNotifier` (ou classe pura só com `ValueNotifier`s) |
| `GetxService` | interface pura (classe sem mixin/base) |
| `Get.theme` / `Get.mediaQuery` | `Theme.of(context)` / `MediaQuery.of(context)` |
| `Get.dialog` / `Get.bottomSheet` | `showDialog` / `showModalBottomSheet` |
| `Get.to` / `Get.back` | `Navigator.push` / `Navigator.pop` |
| `Get.snackbar` | `ScaffoldMessenger.of(context).showSnackBar` |
| `GetConnect` / `GetHttpClient` | `package:http` (`http.Client`) com wrapper próprio |
| `ever()` | `ValueNotifier.addListener` |

Pitfalls verificados:

- **`BuildContext` deixa de ser global**: todo método que usava `Get.` para temas/diálogos/
  navegação passa a exigir `required BuildContext context` como parâmetro. **Quebra de contrato**
  — apps consumidores precisam propagar context. Fazer como breaking change intencional, nunca
  silencioso.
- **Remover `get` do pubspec NÃO basta**: rodar `flutter pub get` no pacote (ou o LSP acusa
  `package:http/http.dart` target inexistente até o lock resolver) e varrer o repo inteiro com
  grep por `package:get` + `Get.` + `.obs` + `Rx<` + `Getx` antes de declarar concluído.
- **Kernel com `ChangeNotifier`**: se os campos são `ValueNotifier` públicos, `extends
  ChangeNotifier` sem `notifyListeners()` é contrato MORTO — a UI não reage. Escolher UM
  mecanismo: ou `notifyListeners()` nos setters (ListenableBuilder) ou ValueNotifiers públicos
  (ValueListenableBuilder), nunca os dois desconectados.

## Injeção de presenter para navegação (DIP em controller de UI)

Ao centralizar `showDialog`/`showModalBottomSheet`/`Navigator.push` num `IController`, extrair a
entrega para uma **port injetável** (interface `IModalPresenter` + adapter implícito no
construtor). Vantagens: teste de widget com fake presenter (sem navegar de verdade), OCP para
novo estilo de modal, SRP mantido. O `switch` expression exaustivo do Dart força cobertura de
todos os estilos (sem `else`).

## `@immutable` em domínio puro: `package:meta`, nunca `package:flutter/foundation`

- **Sintoma**: gate de DIP reprova `domain/*.dart` importando `package:flutter/foundation.dart`
  usado **só** para a anotação `@immutable` — o domínio (que não pode depender de framework)
  acaba acoplado ao Flutter por causa de um metadata, e `flutter analyze` fica verde o tempo
  todo: o único denunciante é o gate estático.
- **Causa raiz**: `package:flutter/foundation.dart` re-exporta `package:meta`, então o atalho
  "importa foundation" resolve e compila — mas viola a régua de pureza do domínio.
- **Fix**: `import 'package:meta/meta.dart';` nos arquivos de domínio **+** declarar `meta:`
  como dependência direta do pacote no pubspec (dependência usada não deve viver só como
  transitiva). Com workspace pub a resolução não muda: `meta` já está no lock como transitivo,
  o `pub get` só grava a declaração e o lock sai sem churn.
- **Prevenção**: a régua é a **camada**, não a anotação — states/UI continuam com
  `package:flutter/foundation.dart` sem problema. Fechar com `flutter analyze` + gate de DIP
  na mesma rodada.

## `package:postgres` 3.x: DSN de teste precisa de `?sslmode=disable`

- **Sintoma**: testes de integração contra um Postgres efêmero (container/serviço de CI,
  sem TLS) falham com `Server does not support SSL, but it was required (default
  configuration)` — e o `dart test` morre na conexão antes de executar SQL algum.
- **Causa raiz**: o default do pacote é `SslMode.require` (`resolved_settings.dart`:
  `settings?.sslMode ?? ... ?? SslMode.require`), mesmo para `localhost`. O
  `Pool.withUrl(dsn)` faz o parse da URL e o `connection_string.dart` **aceita** `sslmode`
  na query string (`disable|allow|prefer|require|verify-ca|verify-full`).
- **Fix**: `?sslmode=disable` no DSN de **teste** (só loopback/ambiente efêmero — nunca em
  DSN de produção exposto). Mudança só no DSN; nenhum código precisa mudar.
- **Prova de que o fix age**: após aplicar, o erro **muda** (ex.: de SSL para `28P01`
  auth) — o handshake TLS deixou de ser exigido e a conexão chegou à autenticação.
  Troca de erro = mecanismo exercitado; é a evidência barata antes de ter as credenciais
  certas.
- **Prevenção**: ao montar DSN de teste para esse pacote, já nascer com `sslmode=disable`
  e deixar a anotação do porquê no workflow.

## `puro` + Flutter web no Windows: `run`/`build` falham com "SDK root directory not found: /A:/..."

- **Sintoma**: `flutter run -d chrome` (ou build web) falha com
  `SDK root directory not found: /A:/<caminho-do-sdk>/bin/cache/flutter_web_sdk/.` — só em
  alvos **web**; Windows desktop e CLI (`analyze`/`test`) funcionam.
- **Causa raiz**: o Puro materializa o `bin/cache/` como **symlinks** para o cache compartilhado
  (`shared/caches/<hash>/`) e, desde Dart 3.11/Flutter 3.41, o tool monta o path do web SDK
  errado quando o diretório é um link (issue conhecida: pingbird/puro#156). O wrapper
  (`bin/flutter.bat` → `puro flutter %*`) **re-sincroniza o cache a cada invocação** — apagar o
  link e copiar o conteúdo não basta: o link volta antes da compilação. A flag
  `--skip-cache-sync` **não** cobre esse relink (medido: `LinkType` volta a `SymbolicLink`).
- **Fix que funciona (bypass total do Puro)**:
  1. renomear o link (`flutter_web_sdk` → `flutter_web_sdk.symlink.bak`, o alvo não é tocado) e
     `robocopy` do conteúdo para diretório **real** (comparar contagem de arquivos + bytes);
  2. invocar a ferramenta **sem** o wrapper: `dart.exe <sdk>\bin\cache\dart-sdk\bin\...`
     → `dart <sdk>\packages\flutter_tools\bin\flutter_tools.dart run -d chrome` (o `.puro.json`
     do projeto segue valendo para seleção de env).
- **Prova**: com o diretório real e o Puro fora do caminho, o run serviu com hot-reload
  (`Flutter run key commands`) e `LinkType` permaneceu vazio — a hipótese do symlink fica
  confirmada; as tentativas anteriores não a testavam porque o wrapper re-sincronizava antes.
- **Reversão**: apagar o diretório real e renomear `flutter_web_sdk.symlink.bak` de volta.
  Alternativas: fork `puro2` (corrige o bug), downgrade do SDK (quebra paridade com o pin da CI)
  ou alvo desktop Windows (não sofre do bug).

## `puro` no Windows: engine download falha em silêncio sem `7z` no PATH (2026-11-20)

- **Sintoma:** `puro create <env> <versão>` baixa o framework, "extrai" o engine e crasha depois em `dart.exe pub upgrade` com `ProcessException: O sistema não pode encontrar o arquivo especificado` — o `dart-sdk/` nunca foi materializado no cache compartilhado.
- **Causa raiz (dupla):** sem `7z` no PATH, o Puro cai no `powershell Expand-Archive`; se o módulo `Microsoft.PowerShell.Archive` carregado vier do **PowerShell 7 da Store**, a extração aborta (`MethodCountCouldNotFindBest` em `ExtractToDirectory` com 3 args) — e o Puro **loga como verbose e segue em frente** em vez de abortar (falha de unzip não é fatal no `createEnvironment`).
- **Fix:** `7z` no `PATH` do usuário (o Puro prefere `where 7z` ao `Expand-Archive`); recriar o env do zero. Validação: `dart.exe` existe em `<env>\flutter\bin\cache\dart-sdk\bin\` e `puro ls` mostra `versão / hash` completos em vez de só o hash.
- **Diagnóstico diferencial (todos descartados por evidência antes do fix):** versão inexistente (`ls-versions` lista + HEAD no storage retorna 200 com o tamanho cheio); disco cheio (centenas de GB livres); `assume-unchanged` escondendo deleção (ver `git-multiagent.md`); Acesso Controlado a Pastas (log operacional do Defender, IDs 1123/1124, mostrava só bloqueios em pastas do OneDrive — nada do Puro).
- **Prevenção:** em máquina Windows com Puro, `7z` no `PATH` é pré-requisito, não opcional.

## Flutter 3.50 deprecia `package:material.dart` — pin 3.47.x preserva zero-deps (2026-11-20)

- **Sintoma:** `flutter analyze` verde local, CI vermelha com infos `deprecated_member_use` pedindo `package:material_ui/material_ui.dart` ("deprecated após v3.47.0-0.0.pre") — e `analyze` sai com exit != 0 **até para `info`**, reprovando o gate.
- **Causa raiz:** o substituto não existe no SDK (só como pacote externo) — migrar quebraria RNF de zero dependências; e o env local padrão ainda era 3.47.x (onde `material.dart` é limpo), mascarando a divergência.
- **Fix:** pinar toolchain e CI na última versão sem a depreciação (3.47.x) até o RNF permitir a migração ou o substituto vir no SDK. Migração futura é mecânica: `dart fix --apply` reescreve os imports via `fix_material.yaml` (a depreciação é na declaração `library`, verificada pela equipe com testes golden — PR flutter/flutter#192957).
- **Prevenção:** toda divergência `analyze` local-verde × CI-vermelha começa comparando as **versões do SDK** dos dois lados (`flutter --version` no runner e no dev); `flutter analyze` local nunca prova nada sobre outra versão.

## `flutter analyze` da raiz entra em pacotes aninhados e falha só na CI (2026-11-20)

- **Sintoma:** `flutter analyze` na raiz do pacote acusa N erros em arquivos de um subdiretório que tem o próprio `pubspec.yaml` (ex.: `example/`, `poc/`): `Undefined name 'X'`, `The name 'Y' isn't a type`, `The function 'Z' isn't defined`. **Localmente tudo verde**; na CI o mesmo comando falha com **exatamente os mesmos N erros** (medido: 59 = 59).
- **Causa:** o analyzer resolve imports pelo `package_config.json` **mais próximo que exista**. Localmente o subdiretório tem o seu (gerado por `flutter pub get` local), então `package:sub/...` resolve; em clone novo ou na CI esse `.dart_tool/` não existe, o analyzer cai no contexto da raiz e todo `package:sub/...` fica sem resolução — os símbolos parecem indefinidos. **Erro ambiental, não de código.**
- **Reprodução local (paridade com a CI):** apague os `.dart_tool/` dos pacotes aninhados (`Remove-Item -Recurse -Force sub\.dart_tool`) e rode o `analyze` da raiz: o número de issues reproduz o da CI. É como achar isso *antes* do push, em vez de descobrir no runner.
- **Fix (as duas partes, obrigatórias):** (1) no `analysis_options.yaml` da raiz, excluir o pacote aninhado (`- sub/**`), para que a raiz analise só o próprio código; (2) dar a cada aninhado o seu próprio job de CI (`working-directory: sub` + `flutter pub get` + `flutter analyze` + `flutter test`) — é lá que os imports dele resolvem. Sem o (2), o aninhado fica sem cobertura; sem o (1), a raiz reclama de código que é de outro pacote.
- **Prevenção:** o `format check` da CI deve listar os subdiretórios explicitamente (`dart format --output=none --set-exit-if-changed lib test sub/lib sub/test`), senão o formatação do aninhado escapa do gate.

## `flutter test` ignora vazamentos por padrão: como ligar o gate de leak tracking (2026-11-20)

- **Sintoma:** um `ValueNotifier` deliberadamente não descartado **passou** no `flutter test` — o gate de leak não reprovava nada. Ao ligar o tracking, apareceram 3 vazamentos (1 real do pacote sob teste, 1 do teste, 1 do probe).
- **Causa (medida no SDK):** `leak_tracker_flutter_testing` sobe com `LeakTracking.phase = const PhaseSettings.ignored()` — **vazamentos são ignorados por padrão**. O reporter padrão (`expect(leaks, isLeakFree)`) só reprova com o tracking ligado.
- **Como ligar (contrato do `flutter_tools`, medido):** o `flutter_tools` chama `test_config.testExecutable(<main do teste>)` — o `test/flutter_test_config.dart` do projeto precisa expor
  ```dart
  Future<void> testExecutable(FutureOr<void> Function() testMain) async {
    LeakTesting.enable();
    await testMain();
  }
  ```
  **assíncrona e `await` no main**. Sem o `await`, o runner encerra antes dos testes se registrarem (`No tests were found`); com assinatura síncrona, nem compila (`Method not found: 'testExecutable'`). Dependência: `leak_tracker_testing` como dev-dependency **direta** (`flutter_test` não a reexporta).
- **Armadilha do próprio probe:** um teste que vaza de propósito **reprova a suíte** — o reporter roda no `tearDown` do **arquivo**, não no fim do teste, então a asserção dentro do corpo chega cedo demais. O padrão canônico (do próprio `leak_tracker`) é `LeakTracking.start(...)` + `await forceGC()` + `LeakTracking.collectLeaks()` + `LeakTracking.stop()` **dentro** do teste.
- **O que o tracker enxerga:** só objetos que chamam `LeakTracking.dispatchObjectCreated`/`dispatchObjectDisposed` (os tipos do framework fazem isso sozinhos). Classes da sua lib só entram no rastreio se **dependerem** de `leak_tracker` em produção — o que conflita com o requisito "zero dependências"; nesse caso, a alternativa é asserção explícita de descarte (`isDisposed`) nos testes.
- **Prevenção:** gate de leak em `test/flutter_test_config.dart` versionado (aplica-se a toda a suíte e à CI sem tocar no workflow) + uma prova negativa que afirme que o tracker **detecta** (senão o gate é verde por vacuidade).
- **Camada 2 obrigatória — classe própria não é `ChangeNotifier` (2026-11-20):** o tracker só vê o que o framework registra. Um controller/objeto com ciclo de vida próprio (`dispose` + flag `isDisposed`) **escapa** do `LeakTesting`, e o gate fica verde com o vazamento vivo. Fecha-se com gate de ciclo de vida: `track(obj)` num registro, e `setUp`/`tearDown` globais registrados **no próprio `flutter_test_config.dart`** (importando `setUp`/`tearDown` de `package:flutter_test/flutter_test.dart`) afirmando `isDisposed` de todos os registrados.
  ```dart
  Future<void> testExecutable(FutureOr<void> Function() testMain) async {
    LeakTesting.enable();
    setUp(resetTrackedControllers);
    tearDown(expectAllTrackedDisposed); // lê isDisposed, estado real
    await testMain();
  }
  ```
  **Atribuição de falha (medida):** o `tearDown` roda por teste, então o vazamento é atribuído ao teste que vazou (não ao arquivo) — é o que torna o gate diagnosticável.
- **Prova negativa por camada, dos dois lados:** (a) sintética — objeto vivo reprova **e** o descartado aprova (asserção de ausência sem par de presença passa por vacuidade); (b) **mutação em teste real** — remover um `dispose()` verdadeiro e ver a suíte reprovar com o tipo do objeto. Só (a) não prova que o gate está ligado ao ciclo real.
- **"Config importada" ≠ "config executada":** `LeakTesting.enabled` é público — uma asserção de uma linha separa as duas coisas e evita o gate decorativo.
- **Pré-requisito de desenho:** o gate depende de a classe expor estado de descarte (`isDisposed`). Biblioteca que oferece `dispose` sem expor esse estado não é auditável por teste; expor é o primeiro passo.

## TDD de widget: provar controller sem device

- Teste de `showModalView`-like: fake presenter retorna valor controlado; assertar delegação
  (`expect(presenter.list, [...] )`) e configuração de estado do controller.
- `FutureOr` em assinaturas (`List<FutureOr<void> Function()>`) exige `import 'dart:async'`
  tanto no código quanto no teste.

## Calisthenics em controller de UI: `ValueNotifier` público substitui getter/setter

Campos reativos como `ValueNotifier` público **não** precisam de par getter/setter — elimina
boilerplate, expõe observabilidade real e satisfaz "no getters/setters". Tipos primitivos
agrupados em VO imutável (`ModalState` com `copyWith`) satisfaz "wrap primitives" e reduz nº de
instance variables que o controller precisa manter.

## LEARNINGS.md do repo aponta para cá

Promoção local→global de fatos Flutter que se provarem em 2+ repos vai para
`topics/flutter.md`. Fatos específicos de um código permanecem no `LEARNINGS.md` do projeto.

## Preparo para Play Store

Deixar um app Flutter pronto para publicação — identificador imutável em 3
pontos (applicationId/namespace/MainActivity + bundle-id iOS), keystore de
upload + `key.properties` com fallback avisado no gradle, AAB via `--target`,
verificação de assinatura por keytool e políticas datadas (target API,
closed testing) — na skill `flutter-playstore-prep`
(`agents/skills/flutter-playstore-prep/`).

## Gotchas de widget (pegados por widget tests, 2026-09)

- **`SnackBar` NÃO aceita `width` junto com `margin`**: assertion
  `'width == null || margin == null'` ao construir. `width` só é válido com
  `behavior: floating` E `margin` nulo. Se quer width fixa, perde a margin custom; se quer
  "top margin" (snackbar no topo), abra mão da `width`. Não dar os dois.
- **`Visibility(visible: cond, child: x!)` crasha mesmo com `cond: false`**: argumentos são
  avaliados antes do construtor — `x!` em nullable dispara `Null check operator used on a
  null value` no build (não em runtime do render). Fix idiomatic: children condicionais
  (`if (cond) ...`) em vec/lista, nunca `Visibility` com `!` no child.
- **Testar dialogs por resultado de pop**: capturar `Future<bool?> result;` na closure do
  `onPressed` (`result = showDialog<bool>(...)`), tapar o botão e `expect(await result(), ...)`
  — helper que retorna `Future<Future<bool?> Function()>` (getter sobre `late`) funciona e
  evita `StateError: no element` quando o widget-host foi 'built sem a key procurada'.
- **SnackBar em teste de widget**: `MaterialApp` já provê `ScaffoldMessenger`; basta
  `home: Scaffold(...)` + `await tester.pump()` para o SnackBar entrar na árvore.
  `find.byIcon`/`find.text` no conteúdo do snackbar funcionam após 1 frame.
- **`null as Widget` LANÇA e não é no-op** (null-safe): `(null as Widget)` dispara
  `Type 'Null' is not a subtype of type 'Widget'` (cast em tipo NÃO-nulo rejeita null). Toda
  vez que vir `(cond ? Widget : null) as Widget` ou `? : null` em campo não-nulo, é bug real
  (é o padrão do `(subtitle != null ? Container(...) : null) as Widget` que crashava TODO
  CardTile-like sem subtitle). Sempre estruturar com `Widget?` + children condicionais.
- **`Widget?` nullable + `!` no build**: padrão `field!.prop`/`builder!()` com campo nullable
  (até com default) crasha em runtime quando o estado omitido é legítimo. Enquanto o campo tiver
  valor default, tornar o parâmetro NÃO-nulo com o default (`String label = 'Localizar'`) e
  dropar o `!`; se a omissão é intenção, guard + render condicional. Callbacks que o builder
  exige deveriam ser `required` tipados, nunca `Function?` + `!`.
- **`AsyncSnapshot.{waiting,withError,withData}` são const-eligible (SDK atual)**: usar
  `const AsyncSnapshot<String>.waiting()` diretamente em testes elimina o lint
  `prefer_const_constructors` sem hack (não criar instâncias via função helper — o lint pega).
- **Dart: `$` em string literal exige `\$` em QUALQUER contexto, inclusive antes de espaço**:
  `'R$ 5'` e `'... prefixo R$'` (dólar antes de fechamento) são ambos
  `Error: A '$' has special meaning inside a string` — o linter aponta até `$`+espaço.
  Escapar `R\$` sempre (ou usar `r''` raw). (compilação de teste de money/currency, 2026-09)
- **Precedência `&&` com `||` sem parênteses**: `if (j < len && fmt[j]=='/' || fmt[j]=='M')`
  NÃO é `(j<len && fmt[j]=='/') || ...` para o programador — avalia `(a&&b) || c || d`, e o
  guard `j<len` deixa de proteger `fmt[j]` quando `c`/`d` são avaliados → RangeError em runtime.
  Sempre parentizar; guardar o índice em TODA condição que o lê. (DateInputFormatter, 2026-09)
- **Input de moeda/máscara: extrair dígitos (`\D`) e trabalhar em centavos `int` é mais robusto
  que `double.parse` no texto com separadores** (valor já formatado/separadores puros/duplicados
  → FormatException). Divide por 100 uma única vez; `NumberFormat.currency(customPattern: ...)`
  descarta o `symbol` se o pattern não contém `¤` — sobrescrever pattern = perder a moeda.
- **RegEx com grupo CAPTURANTE para "joia" (separador) DESALINHA `match.group(i)`**: ao derivar
  um regex de um formato (`dd/MM/yyyy` → `(\d{2})(\.|/|-)(\d{2})(\.|/|-)(\d{4})`), os grupos de
  separador intercalados fazem a indexação por partes do formato (`dd`,`MM`,`yyyy`) ler
  `int.parse` do `'/'` → `FormatException: Invalid radix-10 number` em TODA data válida. Fix:
  juntar as joias como não-capturantes `(?:\.|/|-)` → nº de grupos == nº de tokens do formato.
  Sempre que o regex tiver grupo que não quer você quer acessar por índice, usar `(?:...)`.
- **Classificar tipo de char com `char.toUpperCase() == char` casa dígitos E símbolos**:
  `'1'.toUpperCase()=='1'` e `'!'.toUpperCase()=='!'` são `true` — um teste "é maiúscula"
  feito assim marca dígito/símbolo como maiúscula e deixa o branch de número/símbolo (e o
  `int.tryParse` abaixo dele) inalcançável → força de senha/contagem de clases erra. Fix:
  classificar por code unit ASCII (48-57 dígito, 65-90 maiúscula, 97-122 minúscula, resto
  símbolo) antes de qualquer comparação case. (PasswordValidator, 2026-09)
- **`Map.fromIterables` exige comprimentos iguais e top-level map em Dart é LAZY**: listas de
  tamanhos diferentes (`MESES_ANO` 12 vs `MESES_ANO_EXT` 13) → `ArgumentError: Iterables do
  not have same length` NO PRIMEIRO ACESSO ao map (`mesesAno[1]`), não no import nem no
  load da library. Padrão 1-based em listas de nomes: manter entrada dummy no índice 0 nas
  DUAS listas (`[00, 01, ...12]`), igual ao `[00..07]` de semana. Fase RED explodiu só ao ler
  o map em teste — var global lazy esconde o bug até o uso. (consts/maps, 2026-09)
- **Inicializador de campo em Dart é MORTO quando o campo é um formal `this.x` sem default**:
  `List? docs = [];` + `Response({this.docs})` → `Response()` dá `docs == null`, não `[]`
  (o parâmetro opcional default `null` sobrescreve o inicializador do campo). Para o default
  valer, escrever direto no parâmetro: `Response({this.docs = const []})`. Se o lint
  `prefer_initializing_formals`-like sumiu o default, re-adicionar no parâmetro. (Response,
  2026-09)
- **Criptografia simétrica: o IV pertence ao ciphertext, não à sessão**: toda API que cifra
  ("encrypt") e decifra ("decrypt") gerando IV interno SÓ no encrypt é intrinsecamente
  não-round-tripável (AES-CFB decifra lixo com IV diferente). Para funcionar sem troca de
  estado: transportar o IV no token (`'${iv.base64}:${cipher.base64}'`) ou derivar IV
determinístico do secret (mais fraco, sem aleatoriedade). Ao auditar helper de crypto
   existente: cifrar→decifrar round-trip com acentuação UTF-8 é o teste mínimo que expõe o
   bug. (crypto helper, 2026-09)
- **DI sem container: injetar o seam do próprio pacote no construtor** (`http.Client`,
  `DatabaseFactory`, `Connection`), default real + override no teste, é o padrão mínimo para
  contract test SEM `get_it`/`provider`/`riverpod`. Teste de REST: fala `MockClient` de
  `package:http/testing.dart` (mesmo dep `http`, sem pacote novo). Teste de SQLite: injeta
  `databaseFactoryFfi` (`sqflite_common_ffi` como dev_dependency) e usa
  `factory.openDatabase(path, options: OpenDatabaseOptions(...))` — evita mutação de global
  (`databaseFactory = ffi`), que contamina testes paralelos. (rest/sqlite DI, 2026-09)
- **sqflite 2.3.x: `databaseFactorySqflite` FOI REMOVIDA e `openDatabase` mudou de assinatura**:
  o getter agora é `databaseFactory` (global, plugin-aware) ou `databaseFactorySqflitePlugin`
  (exportado via sqflite.dart); e `DatabaseFactory.openDatabase(String, {OpenDatabaseOptions? options})`
  NÃO aceita mais `version:`/`onCreate:`/`onUpgrade:` direto — passá-los dentro de
  `OpenDatabaseOptions`. Sintoma ao injetar factory: `undefined_identifier` +
  `undefined_named_parameter` (LSP e `flutter analyze` concordam — não é worker stale).
  Ground truth: `rg` no pacote resolvido do pub_cache (`sqflite-2.3.3`/`sqflite_common-2.5.4`).
  (provider sqlite DI, 2026-09)
- **`MockClient` NÃO preenche `Reason-Phrase` da resposta** (`Response.body` com status 200 vem
  com `reasonPhrase == ''`): assertar `statusText`/`reasonPhrase` em contract test exige passar
  `reasonPhrase:` explícito no `http.Response(...)` da fixture. (rest contract test, 2026-09)
- **flutter_test: `expect(() => future, throwsA(...))` NÃO bloqueia o erro async**: o matcher
  agenda o erro sem aguardar, então side-effects do path de erro (log, contadores) assertados
  logo EM SEGUIDA vêm vazios (`Bad state: No element`/`chamadas == 0`) MESMO com o throwsA
  verde. Fix de ordem no teste: `await expectLater(future, throwsA(...))` e só depois assertar
  os efeitos. Um scratch `try/await/catch` provou o path real. (rest decorators test, 2026-09)
- **`http.Request.finalize()` é de USO ÚNICO**: `BaseClient.get`/`send` finaliza o request
  (MockClient de `package:http/testing` e IOClient finalizam). Qualquer `http.Client`
  decorator/wrapper que reprova o MESMO request no `send` quebra com
  `Bad state: Can't finalize a finalized Request.`. Fix: reconstruir `http.Request` novo por
  tentativa (copiando method/url/headers/bodyBytes) OU responder sem reprovar; `StreamedRequest`
  é inviável para retry. (RetryClient, 2026-09)
- **Dart: `catch (e)` genérico não promove `e` a type parameter** — `if (e is TFailure)` seguido
  de `Failure(e)` falha no analyzer/em runtime porque `e` é `Object`; é obrigatório
  `Failure(e as TFailure)` dentro do guard. Padrão de Command/Result: falha tipada → `Failure`,
  demais erros → `rethrow`. (Command.run, 2026-09)
- **`show IMapper` (ou `show` de qualquer símbolo do package) esconde as EXTENSIONS do mesmo
  arquivo** no teste (`toMapped` indefinido): import do barrel completo sem `show`. (mapper,
  2026-09)
- **`flutter_dotenv` v6: `DotEnv.load()` já chama `dotenv.clean()` internamente** — reload de
  arquivo diferente é suave (sem StateError de "já carregado", presente em versões antigas).
  `dotenv.get(name, {fallback})`: o fallback vale SÓ para chave ausente; o getter interno
  `env` LANÇA `NotInitializedError` se `!isInitialized`, então fallback NÃO protege acesso
  antes do `load()` — guardar com `dotenv.isInitialized` antes de ler. `load(isOptional:
  true)` com arquivo ausente não lança e deixa inicializado com `env == {}`. (ENV facade, 2026-09)
- **Monorepo Flutter com path-deps: adicionar dep nova no FONTE de um sub-package quebra os
  TESTES dos consumidores** se o `package_config.json` deles estiver stale - o erro parece
  "getter/símbolo indefinido" dentro do fonte da LIB (`The getter 'dotenv' isn't defined`),
  NÃO lint do consumidor (ele não importa a dep). A resolução de pub inclui o transitivo do
  path-dep; basta `flutter pub get` em CADA consumidor, sem editar o pubspec deles. Rodar os
  testes do monorepo todo após mudar deps de uma lib. (path-dep em monorepo multi-package,
  2026-09)
- **Dart: `implements` de function-type typedef NÃO é permitido** - `typedef` de função é
  `callable class`, não um tipo implementável. Null Object de callback vira classe com método
  `call`; o default no construtor é o tear-off `const X().call` (que casa o tipo do typedef).
  (decorator http com logger, 2026-09)
- **Dart: promoção de sealed class é local e NÃO sobrevive a uma cadeia de guards negativos
  consecutivos** - após `if (estado is! A) return;` + novos `if (estado is! B)`, o analyzer
  não promove `estado` ao subtipo restante da união selada; acesso a campo do subtipo exige
  cast explícito (`(estado as CircuitClosed).campo`). E a toolchain de LSP/analyzer desta
  versão tropeça em patterns Dart 3 com guard `when` e logical-or `||` em `if` encadeado -
  preferir combinar com `is` + early returns em vez de guard patterns. (circuit breaker, 2026-09)
- **`flutter_test` NÃO re-exporta `fakeAsync`**: para testes de timer (debounce, lazy TTL)
  incluir `fake_async: ^1.3.0` como dev dep DIRECTA do pacote (não virou transitiva do
  flutter_test). (debouncer/async-cache, 2026-09)
- **`sqflite` sem plataforma: o default `factory ?? databaseFactory` LANÇA na CONSTRUÇÃO do
  provider** com "Bad state: databaseFactory not initialized" em teste puro (sem sqflite
  plugin). Provider lazy + client HTTP: injetar `DatabaseFactory` via construtor desde a
  Facade; no teste usar `databaseFactoryFfi` + `sqfliteFfiInit()` (dev dep
  `sqflite_common_ffi`). Provider abandonado (nunca aberto) não lança com `close()` guardado.
  (sqlite provider lazy + facade, 2026-09)
- **Renomear um pacote Dart/Flutter no Windows: WinError32 "em uso" = analysis servers
  segurando o diretório** — `Rename-Item` da pasta do pacote falha enquanto `dart.exe`/
  `dartvm.exe` (LSP/analyzer) mantêm handles em `.dart_tool`/cache. Fix: `Stop-Process -Name
  dart,dartvm -Force` (não-destrutivo, reiniciam sob demanda), depois renomear. Checklist do
  rename completo: (a) pasta + barrel `lib/<novo>.dart` (`library <novo>;`) + `name:` do
  pubspec; (b) path-deps dos dependentes (key + `path: ../<novo>`); (c) imports
  `package:antigo/antigo.dart` → `package:novo/novo.dart` (varrer o repo TODO, não só o
  pacote); (d) `flutter pub get` em TODOS os pacotes (regenera package_config, locks,
  extension_discovery); (e) `.dart_tool` pode guardar rootUri STALE de um workspace antigo
  (caminhos de outra raiz/letra de drive) — apagar `.dart_tool` e regenerar elimina o
  resíduo invisível; (f) conferir `.idea/*.iml`, `.vscode/launch.json`, AGENTS/docs. Uma
  subpasta interna `src/<nome antigo>` pode permanecer se for seção semântica (ex.: utilitários
  comuns) — o nome do diretório interno não precisa seguir o nome do pacote. (rename de
  pacote em monorepo multi-package, 2026-09)

## `flutter test` no Windows: crash de native-assets sqlite3.dll (self-copy, errno 183)

- **Sintoma**: qualquer `flutter test` (até teste trivial sem ffi) explodia com
  `FileSystemException: Cannot copy file to 'build\native_assets\windows\sqlite3.dll', errno = 183`
  e convite de issue upstream. Vale para qualquer package com hook nativo (ex.: `sqlite3`).
- **Causa raiz (stack + leitura do SDK)**: o hook grava o `.dll` em `build/native_assets/<os>/`
  que é exatamente o diretório destino; o flutter_tools
  (`src/isolated/native_assets/native_assets.dart`, `_copyNativeCodeAssetsToBundleOnWindowsLinux`)
  então copia o arquivo sobre ele MESMO. `File.copy` com src==dst no Windows usa `CopyFileW`
  → `ERROR_ALREADY_EXISTS`. Processos `dart`/`flutter_tester` órfãos (de runs crashados) também
  seguram o `.dll` (errno 5 ACCESS_DENIED).
- **Fix verificado (2 camadas)**: (1) patch local do flutter_tools — antes do `copy`, pular
  quando `source.absolute.path == target.absolute.path` e `deleteSync()` se destino existir;
  (2) matar processos `dart*`/`flutter_tester*` órfãos
  (`Get-CimInstance Win32_Process -Filter "Name='dart.exe' OR Name='flutter_tester.exe'"` +
  `Stop-Process -Force`). `flutter clean` NÃO resolve (o hook recria o destino durante o próprio run).
- **IMPORTANTE (gerenciador de SDK puro)**: `flutter.bat` usa snapshot PRÉ-COMPILADO
  (`<puro>/shared/flutter_tools/<revisão>/flutter_tools.snapshot`) — editar o fonte do SDK NÃO
  basta; apagar o snapshot da revisão atual força rebuild (~3-4min). Reaplicar o patch ao
  reinstalar/atualizar o SDK; upstream fix aguardando (2026-09).
- **`flutter doctor -v` sob puro avisa que `flutter`/`dart` do PATH resolvem para
  `envs\stable\...` (fora do checkout ativo) — é esperado, não é defeito**: o env `stable` é o
  rolling apontado no PATH, e cada projeto fixa a sua versão via `.puro.json`
  (`{"env": "<pin>"}`); o `puro flutter` resolve o pin por projeto. Nunca "corrigir" colocando o
  env fixado no PATH (quebra o rolling do `stable` e diverge os demais projetos) — a regra é
  invocar sempre `puro flutter ...`. Enquanto o `stable` não anda, os dois checkouts mostram a
  mesma versão; a divergência só aparece quando o `stable` atualizar (verificado 2026-10-02).
- **`puro upgrade <env> --force` NÃO sobe se o puro já instalou shims naquele env**: o puro
  substitui `bin/dart`, `bin/dart.bat`, `bin/flutter`, `bin/flutter.bat` por wrappers
  (`PURO_FLUTTER_BIN`/`puro dart "$@"`) e os marca **assume-unchanged** (`h` no
  `git ls-files -v`) — o `git status` esconde, mas o `read-tree` do reset aborta com
  `Entry 'bin/dart' not uptodate. Cannot merge.` (o `--force` não contorna, pois a detecção é do
  merge, não da flag de dirty). **Fix**: `git update-index --no-assume-unchanged <4 shims>` +
  `git checkout -- <4 shims>` e rodar o upgrade de novo — o puro **recria os shims** sozinho no
  env recém-instalado (verificado 2026-10-02, stable → 3.47.6). Patch local em arquivo do
  flutter_tools morre no upgrade: salvar `git diff` antes, reaplicar depois (`git apply -3`
  resolve sozinho em código refatorado mas deixa conflito `UU` — resolver e `git reset -- <file>`
  para sair do estado unmerged) e apagar `shared/flutter_tools/<revisão nova>/` para rebuild do
  snapshot.

## `testWidgets` + banco ffi: I/O real NÃO progride em FakeAsync — exigir `tester.runAsync`

- **Sintoma**: widget test que abre SQLite via `sqflite_common_ffi` (montar container, semear,
  submit que dispara I/O) fica eternamente em "loading" sem erro nem assert.
- **Causa raiz**: `testWidgets` roda em **FakeAsync zone**; futures reais (file/DB/isolado) não
  avançam fora de `tester.runAsync(...)` — o DB abre e o future fica pendente = deadlock silencioso.
- **Fix**: envolver toda operação async de I/O em `tester.runAsync(...)` (retorno é `T?` →
  desanilhar com `!`); após taps que disparam futures reais, `await tester.runAsync(() =>
  Future.delayed(...ms))` e então `pump`/`pumpAndSettle`. Testes unit/sem ffi rodam normal.
- **Bancos ffi são `singleInstance` por nome e persistem entre runs**: usar nome de DB único por
  teste (sufixo timestamp/sequência) para evitar conflito (ex.: UNIQUE constraint).

## I/O real em `testWidgets`: o `pump` intercalado é o travamento, não o `runAsync`

- **Sintoma**: a escrita real **acontece** (confirmada por sonda direta no banco) mas a tela trava
  para sempre em `isExecuting = true` / spinner eterno, sem assert e sem erro. O mesmo `tap` numa
  versão que só executa o I/O, sem passar pela view, passa.
- **Causa raiz**: `pump()` e `pump(duração)` avançam **só o relógio fake**. Intercalar
  `await tester.pump(Duration)` entre as janelas de `runAsync` é o que trava: o future de I/O é
  requerido no event loop real e devolvido, mas o `await` que dependia da janela real nunca é
  retomado. Um `pump` no meio não é neutro — é um ponto de travamento.
- **Fix (esqueleto validado)**: *ação → **uma** janela real longa que cobre a escrita
  (`runAsync(() => Future.delayed(300ms))`) → `pump()` → laço de janelas reais curtas
  (`runAsync(100ms)` + `pump()`) até a condição aparecer → assert.* Nenhum `pump` de duração entre
  as janelas.
- **Armadilha irmã 1 — `pumpAndSettle` não assenta depois de digitar**: `TextField` em foco tem
  cursor piscando que agenda frames indefinidamente; `pumpAndSettle` estoura o timeout com a tela
  parada. Use o laço de janelas. Vale para spinner: `pumpAndSettle` também nunca assenta com
  `CircularProgressIndicator` girando.
- **Armadilha irmã 2 — `find.text` casa 2 widgets durante transição**: com rota saindo, o mesmo
  texto aparece como `Text` **e** `EditableText` (o `TextField` do formulário que está saindo).
  Espere o widget da rota antiga sumir e só então afirme `findsOneWidget`; usar `findsWidgets` ou
  esperar pela ausência evita a falsa falha "expected 1, actual 2".
- **Lifecycle do handle**: fechar o banco no meio do setup derruba o I/O da view ainda montada;
  nunca fechar vaza handle ffi + arquivo por execução. Fechar em `addTearDown(() =>
  tester.runAsync(db.close))` — e, se a lib logar, use essa linha como prova do fechamento.
- **Prevenção**: helper local `_esperar(tester, condicao)` encapsulando o laço, reutilizado em
  todos os pontos do teste que esperam o mundo real. Regra de bolso: *toda* espera após I/O real é
  laço de janelas; `pumpAndSettle` só para navegação estática sem campo digitado e sem spinner.

## `Image.network` em `testWidgets` sem pacote de mock: 3 gotchas encadeados

- **Setup**: `debugNetworkImageHttpClientProvider = () => <fake HttpClient>` (lido **por load**,
  em `_network_image_io.dart`) devolve `HttpClientRequest` cujo `close()` entrega
  `HttpClientResponse` = `StreamView<List<int>>` (**não** `<Uint8List>` — `Stream` é
  covariante e o Dart rejeita implementar as duas: `can't implement both Stream<Uint8List> and
  Stream<List<int>>`). `HttpClientResponse` precisa de `contentLength`, `compressionState`,
  `statusCode` e `listen`; `consolidate_response.dart` lê só isso. Payload: GIF 1x1 base64
  (`R0lGODlhAQABAIAAAAAAAP///yH5BAEAAAAALAAAAAABAAEAAAIBRAA7`) — sem dependência nova.
- **Gotcha 1 — decode é async real**: bytes chegam em FakeAsync (spinner renderiza no `pump()`),
  mas o codec da engine não avança; `pumpAndSettle` retorna com o spinner **travado em 100%**.
  Fix: janela `runAsync(100ms)` + `pumpAndSettle` para concluir.
- **Gotcha 2 — `ImageCache` é compartilhado entre testes do arquivo**: URL repetida herda o
  load **pendente** do teste anterior (os chunks já foram, nenhum evento novo → `loadingBuilder`
  nunca invocado). URL única por teste.
- **Gotcha 3 — `_verifyInvariants` roda ANTES do `addTearDown`**: deixar
  `debugNetworkImageHttpClientProvider` setado até o teardown derruba o teste com "The value of
  a painting debug variable was changed by the test". Reset **dentro do corpo** do teste (e
  `addTearDown` só como cinto de segurança quando o assert falha no meio).

## Testes de dialog, troca de future e coverage de `const` (3 gotchas, 2026-10-02)

- **Helper `async` que retorna `Future<T?>` achata o future — deadlock no teste**:
  `Future<T?> show(...) async { ...; return pending; }` → o Dart achata `return` de future em
  função async, então `await show(...)` = esperar o **valor** (o dialog fechar) — e o dialog só
  fecha depois do código que segue o await. Sintoma: teste trava silenciosamente no
  `await show(...)` (a janela de teste nunca completa). Chamada SEM await piora: as test APIs do
  corpo intercalam com as do helper → `Guarded function conflict. You must use "await"`.
  **Fix**: helper retorna um **holder** (`class DialogHandle<T> { Future<T?>? result; }`) —
  objeto comum não achaça; teste abre → interage → `await handle.result`.
- **Erro de `FutureBuilder`/`StreamBuilder` após trocar o future/stream no meio do teste pede
  pump extra**: no caminho `initState` 1 `pump()` basta; no caminho `didUpdateWidget`
  (re-subscription — comum quando o teste pumpa uma árvore nova com future/stream diferente),
  o erro só aparece no **2º** pump (reproduzido: `pump()` 1× mostra ainda o loading, 2× mostra
  o erro). **Fix**: pós-evento usar `pumpAndSettle()` em vez de `pump()` único (cuidado: só
  seguro se a árvore não tem spinner infinito — loadingBuilder de texto vale; `CircularProgressIndicator` não).
- **Linha de construtor `const` não registra no coverage quando instanciado `const`** — e
  **registra** quando instanciado non-const (comprovado: mesma linha `DA:99,0` → `DA:99,1` só
  removendo o `const` da chamada). Custo de estilo: se o lint `prefer_const_constructors`
  estiver ativo, contornar com **argumentos variáveis** (`final x = '...'; Widget(text: x)`),
  que é o uso legítimo de valor em runtime — nunca "const-quebrado" arbitrário. Linhas zero
  por construtor `const` explicam widgets "quase 100%" que não chegam a 100 por 1-3 linhas.

## `NavigatorObserver` mutando a pilha → `!_debugLocked`; adiar com microtask

- **Sintoma**: guard de rota (`NavigatorObserver.didPush`) chamando `navigator.pushReplacementNamed(...)`
  **sincronamente** explodiu com `Failed assertion: '!_debugLocked'` em `navigator.dart`.
- **Causa raiz**: `didPush` é notificado **durante** a operação de push do Navigator (lock ativo);
  alterar a pilha dentro do callback do observer é reentrância proibida.
- **Fix**: envolver o redirect em `scheduleMicrotask(() => navigator?.pushReplacementNamed(...))`
  (ou `Future.microtask`) — o novo push roda após a navegação corrente assentar.
- **Prevenção**: QUALQUER mutação de navegação a partir de observer (`didPush|didReplace|didPop`)
  deve ser adiada; leitura síncrona de estado (ex.: sessão) pode ficar no callback antes do adiamento.


## `avoid_renaming_method_parameters`: lint exige o nome da SDK em `operator ==`

- **Sintoma**: em codebase com nomenclatura pt-BR, `bool operator ==(Object outro)` falha o
  `flutter analyze` com `info - The parameter name 'outro' doesn't match the name 'other' in the
  overridden method` (regra `avoid_renaming_method_parameters`, vem no `flutter_lints`).
- **Causa raiz**: a regra é do conjunto `lints` e compara o nome do parâmetro com o do método
  sobrescrito **da SDK** (`Object operator ==(Object other)`). Nomenclatura localizada **não**
  isenta o operador de igualdade.
- **Fix**: nomear o parâmetro `other` (inglês) só na assinatura de `==`; o corpo pode seguir em
  pt-BR normalmente.
- **Prevenção**: em igualdade/hash de VO, escrever `other` de primeira e rodar `flutter analyze`
  **antes** da suíte — o lint é `info`, mas quebra o gate (`analyze` exit != 0) e mascara a
  regressão real dos testes num pipeline `analyze && test`.


## Regra de lint só entra com violação MEDIDA antes (a régua é o custo, não a plausibilidade)

- **Sintoma**: pedido de "habilitem mais regras no `analysis_options.yaml`" chega como lista de
  10–20 lints plausíveis, sem saber se cada uma quebra 1 arquivo ou 40. Habilitar às cegas joga
  centenas de issues na fila e a equipe passa a ignorar o `analyze` inteiro — que era o ponto.
- **Causa raiz**: "a regra parece boa" é um argumento estático; o custo é empírico. E o inverso
  também falha: **0 violações não prova que a regra funciona** — prova que o código está conforme
  *hoje*. Regra nunca exercitada é soft-compliance que ninguém testou.
- **Fix (o método)**: copiar as candidatas para o `analysis_options.yaml` em bloco, rodar
  `flutter analyze`, e contar violações **por regra** antes de decidir. O formato da linha é
  `info - mensagem - path:line:col - rule_name`, então o último campo é a regra:
  ```powershell
  flutter analyze --no-pub 2>&1 | Where-Object { $_ -match '^\s+(info|warning|error)\s+-' } |
    ForEach-Object { ($_ -split ' - ')[-1].Trim() } | Group-Object | Sort-Object Count -Descending |
    ForEach-Object { "{0,5}  {1}" -f $_.Count, $_.Name }
  ```
  O total do analyze **tem** de bater com a soma das contagens: se divergir, ou o nome da regra
  está inválido (o analyzer avisa regra desconhecida) ou o parse da linha está errado.
  Restaurar o arquivo ao final e nunca commitar a sonda — em árvore com outro agente, um
  `analysis_options.yaml` sujo no `git status` é dele, não seu.
- **Prevenção (as três classes de resultado)**:
  - **Estruturalmente de graça** (nenhuma violação em codebase maduro, e ainda assim valem como
    barreira de regressão): `require_trailing_commas`, `always_declare_return_types`,
    `avoid_dynamic_calls`, `avoid_annotating_with_dynamic`, `prefer_final_locals`,
    `specify_nonobvious_property_types`, `avoid_positional_boolean_parameters`,
    `avoid_void_async`, `no_self_assignments`, `unnecessary_await_in_return`.
  - **Brigam com a arquitetura** — ative o código, não o lint: `one_member_abstracts` manda
    trocar interface por `typedef`, mas numa VSA/DDD a **Port/interface nomeada de 1 método é o
    intent** e é o que materializa o ISP. Habilitar a regra aqui obriga a rever a arquitetura.
    `cascade_invocations` força `..` em widget tree e prejudica a legibilidade;
    `avoid_redundant_argument_values` marca quase todo default de widget.
  - **No-op na stack**: `avoid_slow_async_io` é para CLI/`dart:io` server — em app mobile não
    ocorre nunca. E `avoid_shadowing_type_parameters` / `prefer_typing_uninitialized_variables`
    já vêm no `lints/core.yaml`: religar é redundante.
  - Se alguma virar gate do runner, ganha harness que prove que **falha** (mutar o artefato real,
    exigir exit != 0, restaurar em `finally`).
- **Sinergia do `formatter`**: `trailing_commas: preserve` sozinho **não exige nada** — só
  respeita o que já está no arquivo. Quem exige a vírgula final é `require_trailing_commas`;
  juntos dão o diff canônico de 1 argumento por linha.

## Side-effect async dentro de callback não-assíncrono é Future descartado (race silenciosa)

- **Sintoma**: sessão/estado não persistido antes da navegação — o app navega e o dado some em
  parte dos casos; sem exceção, sem log, teste verde. O orquestrador chama um método `Future` e
  segue em frente.
- **Causa raiz**: o callback de `fold`/`map`/`forEach`/setter **não é `async`** (e não pode ser,
  sem mudar a assinatura genérica). Um side-effect `Future` chamado ali é fire-and-forget: o
  `analyze` acusa em `discarded_futures` (`'Future'-returning calls in a non-'async' function`).
  O caso clássico é gravar sessão/"lembrar-me" no `fold` de um `Result` de login e só depois
  navegar — a navegação **não** aguarda a gravação.
- **Fix**: tornar o método chamador `async` e fazer `await` do side-effect antes de disparar a
  navegação; quando o descarte for intencional (ex.: `pushNamed` fire-and-forget), marcá-lo
  explicitamente com `unawaited(...)` para distinguir de esquecimento.
- **Prevenção**: rodar `flutter analyze` com `discarded_futures` ligado **antes** de confiar em
  qualquer tela com login/sessão. Regra com 11 violações que revelou 1 race real de sessão.



## LSP Dart reporta simbolo indefinido/URI inexistente que o compilador resolve

- **Sintoma**: apos criar arquivos de producao + o teste que os importa, o LSP acusa em cascata
  `Target of URI doesn't exist: 'package:<app>/...'`, `Undefined class 'X'`, `Undefined name 'Y'`
  (dezenas de erro derivados). O `flutter test` no mesmo instante **compila e roda a suite inteira
  sem erro**.
- **Causa raiz**: cache de resolucao do_analysis_server por `package_config.json`/indice de arquivos
  - ele nao reindexa arquivos recem-criados nem o simbolo novo exportado por um pacote `path`
  local (ex.: VO novo em `kernel/lib/src/models/api/` reachado via facade reexport). Nao e erro de
  codigo: a analise do compilador le os arquivos de verdade.
- **Fix**: usar o **compilador como ground truth** (`flutter test <arquivo>` / `dart analyze <dir>`)
  antes de acreditar no diagnostico do LSP. Se o compilador passa, o LSP esta stale.
- **Prevencao**: em TDD Red->Green, o Red valido e `flutter test` com exit != 0 por **ausencia da
  implementacao**; na fase Green, o diagnostico do LSP nao entra no gate - o gate e
  `scripts/build.tests.ps1` (analyze + test + exit 0). Reiniciar o processo LSP so se o compilador
  tambem falhar.

## Falha Green pos-implementacao: desconfiar do fixture antes do codigo

- **Sintoma**: 2 de 14 testes falham logo apos implementar - `Expected: '52998224725' Actual: <null>`
  e `Null check operator used on a null value`.
- **Causa raiz**: ambas as falhas eram **defeito do proprio teste**, nao da producao: (a) o helper de
  fixture tinha `cpf: null` como default e a assercao esperava o campo preenchido; (b) o fake
  in-memory nunca atribuia `id` no `create`, entao `findById(1)` nao encontrava e o `!` explodia.
- **Fix**: corrigir a fixture/fake preservando a intencao original da assercao - nunca afrouxar o
  assert para fazer o teste passar (a Prova Negativa exige o assert intacto entre Red e Green).
- **Prevencao**: ao ler falha de teste, classificar antes de editar: `Expected != Actual` com valor
  nulo costuma ser fixture nao-populada; `Null check operator` num `!` sobre `getOrNull()` indica
  fake que nao devolve o registro. Ler a linha do expect e o stack frame antes de tocar producao.

## Arquitetura em camadas (DataSource -> Repository -> Controller -> View)

- **DataSource** é a ÚNICA camada que conhece a origem dos dados (API, SQLite). DataSources com `Map<String, dynamic>` puro; o mapeamento para Entity fica centralizado no Repository.
- **Repository** envolve acesso a dados em try/catch e devolve `Result<T>`; nunca expõe exceções ao Controller.
- **Controller** depende apenas de interfaces (`I<Repo>UseCases`); commands retornam `void` (o controller usa try/catch), queries retornam `IResult`.
- **View** usa `LayoutBuilder` para responsividade: phone/tablet via `maxWidth > 600`; portrait via `maxHeight > maxWidth`. Cada camada é testada isoladamente.
- **Interface agregada de UseCases no PLURAL** (`IExpenseUseCases`) em vez de um arquivo por use case.
- **Mixins atômicos** para interfaces CRUD: compor apenas o que o módulo usa (evita `UnsupportedError`).

## Result pattern (Dart 3 sealed)

- `sealed class Result<T>` + `switch` pattern matching = **exaustividade garantida pelo compilador**.
- **`Result.when()` com callback `failure` contendo `return` não escapa do método pai** — usar flag booleana + early return após o `when()`.
- Callbacks `async` dentro de `Result.when`: forçar `await result.when<Future<void>>(...)` para as atualizações de estado terminarem antes do teste/próxima ação.
- **`StateError` NÃO herda de `Exception`** (`.first`/`firstWhere` em lista vazia) — catch genérico com type-check: `e is Exception ? e : Exception(e.toString())`.
- Variante `IResult<T>` com `fold()`, getters `data`/`failure`/`isNull`: **`isNull` = sem data E sem failure** — sentinela para "modal dispensado pelo usuário" (diferencia sucesso vazio de cancelamento). Objeto `Flop` serializável (message/exc/stack truncado ~5 linhas) como erro tipado.

## Migrations SQLCipher em classes Dart

- Preferir migrations em **classes Dart** (em vez de INI/SQL): versões sequenciais; `down()` reverte exatamente `up()` em ordem reversa.
- **Cada `execute()` roda fora de transação (auto-commit)** — usar `batch` para atomicidade multi-statement.
- Versão gerenciada pelo `onUpgrade` nativo do sqflite (sem tabela `migrations` extra) **OU** engine próprio com tabela de bookkeeping `_migrations(version, applied_at)`:
  - `up()` aplica só versões ausentes da tabela → **idempotente/re-rodável**.
  - **Backfill de legado**: em `_onUpgrade`, se `_migrations` vazia mas `oVer > 0`, marcar todas as versões `<= oVer` como aplicadas antes de aplicar o delta — adota o bookkeeping num app que já existia sem ele.
  - Versão do schema configurável via build (`DB_VERSION` de `--dart-define-from-file`) alimentando `openDatabase(version: ...)`.
- `PRAGMA foreign_keys = ON` no `_onOpen` e em cada upgrade batch; `= OFF` no downgrade.

## SQLite no Windows via sqflite FFI

- **FFI devolve `int` para agregados integrais**: `SUM(...)` de inteiros retorna Dart `int`, e `as double` lança `int is not a subtype of type double` (persistindo `0.0` silenciosamente). Fix universal: `(row[col] as num?)?.toDouble() ?? 0.0`.
- **Colunas voltam exatamente como declaradas no `CREATE TABLE`** — se o schema é `UPPER_SNAKE_CASE`, o mapa vem `UPPER_SNAKE_CASE`; nunca assumir normalização lowercase. (Lint: `constant_identifier_names: ignore` para permitir constantes `SCREAMING_SNAKE`.)
- **Datas como TEXT `DD/MM/YYYY`** e agrupamento manual (`LIKE '%/MM/YYYY'`, `substring`) evitam dependência das funções de data do SQLite (`strftime`/`date`) — trade-off: perde queries de data nativas.
- **Sem `FOREIGN KEY` no schema + integridade na app**: cascatas em `db.transaction` (deletar filhas antes do pai) + varredura de órfãos com `NOT IN (SELECT ...)` — alternativa válida a FK real quando o schema é legado/manual.
- **Datasource atômico (um query por método) + `Future.wait` no repository**: latência do dashboard ≈ query mais lenta, não a soma — e o repository faz cleanup (ex.: órfãos) antes de disparar o lote.

## Testes Flutter/Dart

- **Viewport padrão do `flutter_test` é 800×600 = desktop** para layouts com `maxWidth >= 800` — fixar `tester.view.physicalSize = Size(400, 800)` + `devicePixelRatio = 1.0` no `setUpAll` e resetar no `tearDownAll`.
- Overflow de Row com texto longo → `Wrap`; label em `Expanded` + `TextOverflow.ellipsis`; `dragUntilVisible` para scrollar abaixo da dobra.
- `SharedPreferences.setMockInitialValues({})` no `setUpAll` resolve testes dependentes de SharedPreferences sem platform channels.
- `sqflite_sqlcipher` usa MethodChannel → **SQL real não é testável em `flutter test`**; usar `sqflite_common_ffi` como dev dependency para testes em memória (evita MethodChannel do sqlcipher).
- **Alternativa mais leve que FFI: mock por injeção de callbacks** — implementar a interface do datasource com campos `onCreate/onReadAll/...` opcionais + defaults `Future.value(...)`; um provider dummy (`dbName: ':memory:', migrations: []`) nunca é aberto. Zero banco real no teste.
- **`Future.delayed` dentro de `testWidgets` pendura para sempre** (FakeAsync) — usar `tester.pump(Duration(...))`.
- `flutter analyze` demora no primeiro run/pós `pub get`; runs subsequentes < 2s.
- Rodar `flutter analyze --fatal-infos` como quality gate (zero-warnings).

## Supabase + Flutter/Dart

- **Armadilha de tipo `.order()`:** `select()` → `PostgrestFilterBuilder` (tem filtros); `.order()` retorna `PostgrestTransformBuilder`, que **não** tem métodos de filtro — encadear TODOS os filtros (`.eq()`, `.ilike()`, `.gte()`) **antes** de `.order()` e `.range()`; `.order()` sempre por último.
- **Defesa em profundidade:** mesmo com RLS, sempre filtrar por `user_id` (`WHERE user_id = auth.uid()` no cliente).
- RLS bloqueia chamadas sem sessão com `JWSError (CompactDecodeError)` e `PGRST301 Unauthorized` — testes de integração precisam criar usuário via `supabase.auth.signUp()` e manter sessão ativa.
- GoTrue `signUp`: sessão pode não existir imediatamente (email confirmation/latência) — checar `supabase.auth.currentSession` antes de redirecionar.
- Falha silenciosa pós-signUp: um `<AuthGuard>` que verifica `currentSession != null` faz bounce sem mensagem — validar sessão localmente antes do redirect.
- Mock `MockDbQuery` embutido do Supabase **NÃO implementa `Future`** — `await client.from().select()` não executa; mockar o `SupabaseClient` inteiro com `postgrest()` retornando `Future<PostgrestResponse>` realista.
- **Flutter Web + SQLite:** sqflite usa `dart:ffi` nativo inexistente em JS → red screen em runtime; `sqflite_common_ffi_web` exige worker WASM (setup quebrou no Windows); solução: implementação própria `InMemoryDatabase implements Database` (interface de `sqflite_common`, ~250 linhas) + `kIsWeb` para bifurcar; web sem persistência entre reloads.
- Supabase self-hosted: `docker compose -f docker/supabase/compose.yml --env-file docker/supabase/.env up -d`; Kong em `http://localhost:8000`; erro 502 na tela de login = containers parados.

## Backend Dart (`package:postgres` v3, Dart Frog)

- **`package:postgres` 3.5.x:** classe `PostgreSQLConnection` **REMOVIDA** → usar `Connection.open(Endpoint(...))`; `ConnectionSettings(sslMode: SslMode.disable)` para dev sem SSL (default é `require` → erro "Server does not support SSL, but it was required").
- `execute()` substitui `query()` e **NÃO aceita múltiplos statements separados por `;`** (erro "cannot insert multiple commands into a prepared statement") — usar `conn.runTx()` ou psql para scripts.
- **Por que: o default e' `QueryMode.extended`.** `resolved_settings.dart` resolve `queryMode = settings?.queryMode ?? fallback?.queryMode ?? QueryMode.extended`, e `connection.dart` só usa o protocolo simples quando `queryMode == simple` ou (`ignoreRows && variables.isEmpty`). Ou seja: `Session.execute(String)` **sem bind nenhum** ainda vai de `Parse`, que aceita **um** statement — não existe "sem parâmetros, logo é simples". Três saídas, em ordem de preferência: (a) `queryMode: QueryMode.simple` na sessão/pool para DDL multi-statement, (b) dividir o script em statements respeitando `'...'`, `$$...$$`, `--` e `/* */`, (c) `runTx()` com um statement por chamada. (Dart/shelf + migrations, 2026-10-24)
- **O modo enganoso é o "verde sem banco"**: o teste de migration com `ISqlExecutor` fake executa as linhas do adaptador e nunca manda o SQL ao servidor — cobertura de linha 100% com SQL 100% não verificado. Script de migration só está provado quando um Postgres real aplicou e a segunda execução foi idempotente.
- **`dart test` roda ARQUIVOS em paralelo** (concorrência ≈ núcleos/2): suíte de integração cujos arquivos recriam o mesmo schema (`DROP SCHEMA public CASCADE` + migrations no `setUpAll`) corre entre si e falha de forma intermitente. Rode com `-j 1`. Sintoma clássico: passa isolado (`dart test test/integration/db/um.dart`) e falha na suíte completa.
- **Trabalho CPU-bound dentro de `async` bloqueia o isolate inteiro**: `await` não cede durante computação síncrona, então Argon2 (19 MiB × t=2) dentro de `Future<String> hash(...)` congela o servidor — inclusive `/health` — a cada login. Offload com `Isolate.run(...)` no adaptador de infraestrutura; mede-se com N requisições concorrentes durante as quais um `GET /health` precisa responder. (2026-10-24)
- Params nomeados via `Sql.named('... @id')` + `parameters: {'id': v}`; `substitutionValues` (v2) não existe.
- `Result` estende `UnmodifiableListView<ResultRow>` com `toColumnMap()` e `row[0]`.
- Classe `Type` colide com `dart:core.Type` → `hide Type` no import.
- **Dart Frog: `_app.dart` exporta `onRequest()` da rota `/_app` (liveness) e NÃO aplica middleware; `_middleware.dart` é o arquivo correto para middleware global** (build gera `pipeline.addMiddleware` automaticamente); providers DEVEM ser registrados em `_middleware.dart`.
- **Dart Frog import paths (CRÍTICO):** `dart_frog build` copia `routes/`→`build/routes/` e `lib/`→`build/lib/`; MISTURAR imports relativos e `package:` gera type conflicts — TODO import de `lib/` DEVE ser `package:backend/...`, NUNCA `../../../lib/...`; sintoma: `type '() => Database' is not a subtype of type '() => Database' in type cast` com duas URIs.
- Monorepo workspace: `pubspec.yaml` raiz com `workspace: [packages/core, apps/frontend, apps/backend]`; `dart pub get` na raiz. (Detalhamento completo: skill `flutter-pub-workspace`.)

## Build e configuração (env)

- **`--dart-define-from-file=<arquivo.json>`: valores do JSON são strings literais** — `"ENV": "[DEV]"` (colchetes incluídos) quebra silenciosamente `== 'DEV'`. Nunca decorar valores que serão comparados com `==`; acessar via singleton `const String.fromEnvironment(...)`. Conferir também inversões tipo `debugShowCheckedModeBanner: env.isProd`.
- **Asset do pubspec que é gitignored quebra clone limpo (CI/test/build)**: se `pubspec.yaml`
  declara `.env`/config local em `assets:` e o arquivo está no `.gitignore`, `flutter test` e
  `flutter build` abortam em qualquer checkout novo com `No file or variants found for asset: <arquivo>`
  — o bundle de assets é montado ANTES do teste, então o erro parece do teste e não do ambiente.
  Fix: versionar `<arquivo>.example` com placeholders e copiar para o nome real no CI **se ausente**
  (`[ -f .env ] || cp .env.example .env`); nunca sobrescrever um arquivo real local. (2026-10-07)

## Windows / Docker / CI

- **Docker Compose no Windows: rede `internal: true` BLOQUEIA publicação de portas** no Docker Desktop — containers inacessíveis via `localhost:PORTA`; remover `internal: true`.
- `docker compose down -v` remove volumes; **sem `-v` os volumes persistem e scripts `initdb.d` NÃO re-executam**; scripts em `/docker-entrypoint-initdb.d/` rodam em ordem alfabética na PRIMEIRA init do volume.
- Imagem Flutter para CI: pinar `ghcr.io/cirruslabs/flutter:3.38.10` — evitar `cirrusci/flutter:latest` (pode ter Dart 2.x).
- GitHub Actions e demais CI: valem os mesmos cuidados de imagem pinada e de `PUB_CACHE` explícito; as notas de workspace abaixo são específicas do Drone.
- **Drone CI: workspace `/drone/src` NÃO persiste entre steps** (volumes temporários) — unificar clone+install+build num único step com `cd /drone/src &&`; definir `PUB_CACHE=/drone/.pub-cache`; usar rede interna `http://gitea:3000` em vez de localhost; docker deploy via `/var/run/docker.sock` montado + repo `trusted`.
- PowerShell: `[id]` é character class em `-Filter`/`-Path` — usar `-LiteralPath` para pastas de rotas com parâmetro.
- `flutter build web --no-tree-shake-icons` evita travamento silencioso; warning `ua_client_hints` sobre WASM é informativo (não bloqueia).

## Dinheiro e decimais em Dart (IEEE754 e arredondamento)

- **`.round()` em `double` NÃO é arredondamento contábil, mesmo documentado como "half away from zero"**: o erro nasce ANTES do `.round()`, na multiplicação por `double`. **Medido** (100000 valores de 3 casas, Dart x64): **572 (0,57%)** arredondam diferente — `1.005 * 100` vale `100.49999999999999` → `100`, quando o exato é `101`; `0.145` → `14` quando o exato é `15`. `toStringAsFixed(2)` não salva: usa o mesmo `double`. **Em dinheiro, `double` é a causa raiz, não o método de arredondamento.**
- **Não generalizar de um literal: medir.** `15.505 * 100` vale `1550.5` **exato** e arredonda `1551` corretamente — é o exemplo "óbvio" que todo mundo cita, e está **errado** como prova. Citar um caso que não reproduz gera aprendizado que ninguém consegue replicar e vira ruído. O que vale é a taxa medida (0,57%) e os casos que de fato divergem.
- **Fix que funciona: base `int` de centavos + arredondamento sobre a STRING**. Parseie o texto, pegue os 2 primeiros dígitos da fração e incremente se o **terceiro dígito** for `>= 5` (`"1,005"` -> `"00"` + terceiro `'5'` -> 1 centavo). O terceiro dígito textual é a única leitura correta: ele não passou por `double`.
- **Heurística de separador em texto monetário** (pt-BR vs en-US): com `.` e `,` juntos, o **último** é o decimal e o outro é milhar (`"1.234,56"` -> 123456); com um só separador, **uma vez = decimal** e **repetido = milhar**. Consequência que precisa estar documentada: `"1.234"` é lido como 1.234 (en-US), não como 1 milhar — a ambiguidade é real e silenciosa.
- **O VO deve recusar negativo por tipo, não por guarda**: `subtract` que devolve `Result` de falha impede o total negativo; se um dia precisar de valor assinado (saldo/crédito), criar um tipo NOVO em vez de afrouxar o existente — afrouxar quebra o invariante que o VO existe para garantir.
- **Marca no código a direção permitida do dado**: nomear o método de conversão para `double` como interop (`toDouble()`) e documentar "não usar em aritmética". Sem isso, o próximo devolve `preco * quantidade` em `double` e o VO vira decoração.
- **Coluna monetária `REAL` no SQLite perde centavos na fronteira**: a invariante de "centavos inteiros" só vale no domínio; a conversão `REAL -> centavos` no adapter erra 1 centavo em ~0,57% das entradas de 3 casas. Se a exigência for "centavo exato garantido", o schema precisa ser `INTEGER` de centavos — decisão de migração, não conserto de VO.
- **Teste que amarra a regra**: `Money.tryParse('0,125').cents == 13` (`0.125` é exatamente representável, metade exata) prova AwayFromZero *e* prova que não é banker's/par. E um teste de listagem (`10 x 1 centavo`) impede alguém de "simplificar" o `int` de volta para `double`.
- **Teste que fixa a dívida conhecida**: assertar o valor **errado** de propósito (`fromReal(1.005).cents == 100`) com comentário dizendo que o expect **deve** mudar quando a coluna migrar para `INTEGER` centavos. Sem esse teste, a limitação fica só em comentário — e alguém "conserta" o VO sem tocar no schema, ou migra o schema sem ninguém perceber que o teste cobria o defeito.

## Navegacao, Viewports e Automacao de UI (Mobile/Tablet)

- **Navigator.defaultGenerateInitialRoutes e rotas com barra**: Ao usar rotas nomeadas com / (ex.: /home), a implementacao default do Flutter decompoe o path como URL web e empilha ['/', '/home']. Se / nao estiver mapeada ou for a tela de login/404, Navigator.canPop(context) retorna true e desenha botao de voltar fantasma na AppBar. **Fix**: definir onGenerateInitialRoutes: (initialRoute) => [router.onGenerateRoute(RouteSettings(name: initialRoute))!] e usar automaticallyImplyLeading: false no AppBar da tela inicial.
- **Scaffold bottomNavigationBar e Center**: Colocar Center solto dentro do slot bottomNavigationBar de um Scaffold tenta ocupar toda a altura restante do viewport (constraints.maxHeight), expandindo a barra e expulsando SnackBars (Floating SnackBar presented off screen). Use ConstrainedBox(maxWidth: 600) apenas no conteudo do corpo (body).
- **Automacao exploratoria via ADB (input tap / input text) no Flutter e antipattern**: O motor Flutter (Impeller/Skia) desvincula o layout do sistema de widgets nativos do Android. Enviar input tap seguido de input text via ADB perde caracteres e foco porque a conexao com o IME do Android e assincrona. Em tablets/landscape, o teclado virtual ativa scroll dinamico alterando coordenadas Y de cliques cegos. **Regra**: Nunca queimar tokens tentando adivinhar delays e coordenadas no ADB. Semear o banco SQLite e SharedPreferences diretamente via script ou usar a suite oficial integration_test/patrol.

## LSP persistente / cache obsoleto (2026-09-27)

- **[FATO, 3 observações independentes]** O analysis server do agente (Dart LSP) manteve 12 diagnósticos citando métodos inexistentes (`inserirPedido`, `lerPedidoDoDono`, `listarPedidosDoDono`, `.transaction(`) por >1h após o arquivo fonte (`pedido_repository_sqlite.dart`) ter sido **substituído por versão sem essas chamadas**. `flutter analyze` reporta "No issues found!" — o LSP serve cache obsoleto. Gate de evidência: `flutter analyze`, não LSP. O arquivo substituído não contém mais os métodos citados (verificado por grep).

## Verificação funcional em device (integration_test) (2026-09-27)

- **`WidgetTester.pageBack()` quebra em app localizado**: ele procura hardcoded `find.byTooltip('Back')`; com locale pt-BR o tooltip e "Voltar" -> falha com "One back button expected on screen". **Fix**: voltar pelo TIPO (`find.byType(BackButton)`), independente de idioma.
- **O teclado virtual desloca o alvo do toque**: com `resizeToAvoidBottomInset` (default), logo apos um `enterText` o `tap` deriva um Offset que "would not hit test on the specified widget" (o botao foi empurrado/coberto). **Fix**: fechar o foco antes de tocar (`FocusManager.instance.primaryFocus?.unfocus(); await pumpAndSettle();`) e/ou `ensureVisible` + `tap(warnIfMissed:false)`.
- **Onde vive o E2E, para coexistir com o gate**: um arquivo em `test/**/*_test.dart` e varrido pelo `flutter test` **sem device** e falha (sem plugin nativo). Colocar o E2E em `test/integration/` **sem** o sufixo `_test` (ex.: `app_flow.dart`): fica fora do glob do gate e roda sob demanda por `flutter test test/integration/app_flow.dart -d <device>`.
- **O E2E acha bugs que o widget test nao acha**: a suite de widget mocka callbacks e nao enxerga a navegacao real (ex.: double-pop `onSaved` + `maybePop`) nem o SQLite real; o E2E no device exercita a pilha de rotas e a persistencia de verdade.
## sqflite ffi dentro de testWidgets: Isolate.spawn vs zona FakeAsync (2026-10-02)

- **[FATO] `databaseFactoryFfi` (sqflite_common_ffi) roda o SQLite num isolado de
  fundo (`Isolate.spawn`, `src/isolate.dart`). Dentro de `testWidgets` o corpo roda
  em FakeAsync: a mensagem do isolado chega como evento real, mas a continuação
  `.then` foi registrada na zona FAKA e cai na microtask queue fake - que só
  escorre via `tester.pump()`. Quem `await` a future nesse meio (teardown com
  `provider.close()`, ou `tester.runAsync(() => provider.db)`) fica esperando
  para sempre: o teste "trava" sem erro, sem stack, so imprimindo a linha do
  teste.** Sintoma: `T1` (antes do await) imprime, `T2` (depois) nunca.
- **Diagnóstico barato**: prints de fase no corpo (`P1..PN`) + um print antes/depois
  de cada await no teardown; rodar com `--reporter expanded` e ler o log apos
  timeout do shell (o log para exatamente no await que morre).
- **Candidatos a fix (em ordem)**: (1) `databaseFactoryFfiNoIsolate` - FFI no
  mesmo isolado, cadeia so de microtasks, drena no `pump()`; (2) pré-abrir o banco
  ANTES do `pumpWidget` e fechar no fim do corpo via `tester.runAsync`; (3)
  separar ports/adapters: widget testeado com fake em memoria puro-Dart (DIP) e
  sqlite coberto so em `test()` comum (zona real) - a rota sempre-verde.
- **Cuidado**: `pumpAndSettle` tem timeout padrao de 10 minutos - um loop de frames
  sempre agendado parece "travado" mas na real esta contando 10min; um timeout de
  shell de 120s mata antes e mascara a diferenca. Localizar a fase com prints.

## GetStorage + GetX Controller Lifecycle em testWidgets (2026-10)

- **Sintoma**: Um teste de widget injeta um controlador GetX (via Get.put), configura variáveis reativas (controller.flag.value = true), mas a UI avalia as flags como o valor default (false).
- **Causa raiz**: O ciclo de vida do GetX chama onReady() assim que a widget tree é montada (no pumpWidget). Se o onReady contém leitura de persistência local (ex.: GetStorage().read('flag') ?? false), essa leitura **sobrescreve** os mocks manuais feitos na variável observável do controlador antes do pump.
- **Fix**: Em vez de mockar as variáveis da instância do controlador, mockar a **fonte de dados** do controlador. Escreva o valor direto no banco local mockado (GetStorage().write('flag', true)) **antes** de chamar o pumpWidget. O controlador vai ler o banco, inicializar com a flag correta e a UI vai corresponder.

## Overflow de Row so no teste: fonte do flutter_test mede 1em por glifo (2026-10-06)

- **Sintoma**: widget test falha com `A RenderFlex overflowed by 6.6 pixels on the right` numa Row
  de botoes que em dispositivo real nunca estoura (larguras medidas: label de 18 chars a 14px =
  253.8px no teste, ~130px em fonte proporcional).
- **Causa**: o fonte de teste (Ahem/FlutterTest) desenha cada glifo como um quadrado de 1em —
  texto fica ~2x mais largo que na producao e layout intrinseco "quebra" so no teste.
- **Diagnostico**: `tester.takeException()` devolve so a MENSAGEM, sem o dump. Para obter o
  caminho (`creator: Row <- ... <- arquivo.dart:linha`), remover a assercao temporariamente e
  deixar a suite reportar a excecao pendente — o relatorio completo traz
  `The specific RenderFlex in question` com arquivo/linha e os constraints.
- **Fix**: `Flexible` (fit loose) + `Text(maxLines: 1, overflow: ellipsis)` nos filhos da Row.
  Fit loose so limita o MAXIMO, entao em producao os botoes mantem o tamanho intrinseco (zero
  mudanca visual); no teste o label espremido vira reticencias em vez de estourar a Row.

## Consumo de biblioteca interna entre repos: git+tag + lock (modelo por regime, 2026-10)

Modelo canonico verificado para 1-2 bibliotecas internas e 2-3 apps consumidores na mesma rede,
sem CI: o consumidor declara `git: {url: <servidor>, tag_pattern: v{{version}}}` + `version: ^0.x.y`
e **commita o `pubspec.lock`** (o lock e a trava do build; a constraint e a faixa de aceitacao).

- **`resolved-ref` grava o SHA do OBJETO-TAG anotado, nao o commit.** Gate de identidade compara com
  a linha NAO-peelada de `git ls-remote --tags <url> refs/tags/vX`; usar `^{}` (que devolve o
  commit) compara o valor errado.
- **Nunca `path:` cross-repo persistente, nem a lib como membro de `workspace:`/melos do app**: o
  resolvedor interliga membros ao diretorio local e o `source:` declarado perde para o diretorio ->
  propagacao live-tree silenciosa (mudanca na lib quebra apps alheios ao trabalho; `path:` nao e
  ancorado pelo lock). Subtree/vendor de lib co-desenvolvida recria fork; submodule + `path:` recria
  live-tree com passos extras.
- **SemVer pre-1.0 com caret**: `^0.x.y` prende o minor efetivo (`>=0.x.y <0.(x+1).0`); breaking
  bumpa o minor e NAO flui (exige editar a constraint no consumidor); patch flui por
  `pub upgrade <lib>` (decisao explicita por app). Mudanca de API rotulada como `fix:` vira patch e
  flui -> defeito de rotulagem que chega na frota no proximo upgrade.
- **Tag = ancora imutavel**: nunca mover/force-tag; tag ruim se conserta fix-forward (nova patch +
  nota no CHANGELOG) — git nao tem yank.
- **Override offline (gitignored)**: `pubspec_overrides.yaml` apontando a lib para o clone local
  **via git+tag** (`tag_pattern` igual, URL de path local) troca o transporte, nao a semantica —
  resolve a tag do banco git local, nao o working tree (nao recria live-tree). Enquanto ativo,
  `pub get` regrava o lock com a URL local: **nunca commitar o lock nesse estado** (clone/CI sem o
  caminho quebra longe da causa; na mesma rede pode seguir verde e mascarar). Ciclo de
  upgrade/release: remover override -> `pub get` (lock volta a URL canonica) -> gates -> commit ->
  recriar. Clone novo nao traz o arquivo (gitignored).
- **Gerente de SDK (Puro) nao e o `flutter` do PATH**: o shim do PATH fixa `PURO_FLUTTER_BIN` e
  ignora o `.puro.json` do projeto — `flutter` nu resolve para o env do PATH, nao para o pin. Usar
  sempre `puro flutter`; gate: comparar `puro flutter --version` x `flutter --version` x o version
  derivado do pin (`vX-Y-Z` -> `X.Y.Z`).
- **O lock e trava do SDK tambem**: `pub get --enforce-lockfile` como gate; se ele altera o lock
  sob o env pinado, e defeito — nunca "restaurar em silencio".
- **melos single-package para versionar a lib**: `useRootAsPackage: true`,
  `command.version.branch: main`, `command.version.versionPrivatePackages: true`. A chave
  `versionPrivatePackages` vai SOB `command.version` — no topo de `melos:` ela e silenciosamente
  ignorada e o `melos version` PULA o package `publish_to: none` ("No packages were found that
  required versioning"), sintoma que se confunde com "nada a versionar". `--yes` em headless (`-y`
  nao existe); `melos version --all` inclui o package privado sem depender da config. A 1a tag
  anotada e manual (o comando exige tag anterior); `fetchTags: true` (default) exige origin
  alcancavel (branch sem upstream quebra com `git pull`). Sonda de versionamento exige commit que
  TOQUE arquivo do package — commit vazio (`--allow-empty`) nao e atribuido a package nenhum.
- **CI sem Puro**: o runner nao tem o gerente de SDK — instalar o SDK por tarball na versao do pin e
  usar o pin do `.puro.json` como gate. Dep git privado: `url."http://<token>@<host>/".insteadOf`
  (o pub clona por fora do checkout da pipeline).
- **Enforcement minimo (sem CI)**: gates de higiene do lock (sem URL local/`file:`, por campo
  `source:` — o descritor git contem `path: "."` e um grep por substring `path:` acusa falso
  positivo), de identidade de tag, de env e de override, cada um com **prova negativa versionada**
  (fixture corrompida que faz o gate falhar).
- **Release com consumidor-verificador**: criar a tag localmente -> o app consumidor valida contra a
  tag local via override -> so entao push. A tag nasce compilada por um consumidor real, a custo
  zero de infra.
- **Regra do segundo consumidor**: peca pedida por um 2o app sai do 1o app para a lib (promocao),
  nunca copiada app->app — copia recria fork.

- **Getters Derivados na UI (`Listenable.merge`)**: Quando um getter síncrono no Presenter/Controller computa valor a partir de múltiplos observáveis (ex.: `total` depende de `items` e `discount`), a árvore de widgets NUNCA deve escutar apenas um deles. Se não houver classe dedicada de observável derivado, una todos com `Listenable.merge([ObservableListenable(a), ObservableListenable(b)])`. Omitir fontes secundárias cria acoplamento latente onde mutações de estado deixam a tela desatualizada.
- **Mapeamento de Exceção em Actions/Commands**: É proibido mascarar exceções inesperadas com lambdas que descartam `StackTrace` ou que convertem erros de runtime em falhas genéricas sem rastreabilidade. Funções de captura como `unexpectedFailure` devem obrigatoriamente persistir `error` e `stackTrace` dentro do payload de detalhes (ex.: `IFailure.details`) para diagnóstico e telemetria.

## Puro: realocar a raiz quebra git alternates; 3 fingerprints de falha (medido 2026-10-17, Puro 1.5.0)

Sintoma generico: **todo** `puro flutter <cmd>` morre com `Puro crashed!` +
`Bad state: git subprocess failed with exit code 128`, e `puro ls` mostra `(unknown)` em
**todos** os envs. Como o danado e git (nao o Puro), a triagem e por fingerprint, e as tres
classestem assinatura propria:

| assinatura | causa | correcao |
|---|---|---|
| `fatal: detected dubious ownership in repository` | checkout pertence a **outro SID** de Windows (raiz populada por outra conta/maquina, ou copiada); Git >= 2.35.2 recusa por padrao | `git config --global --add safe.directory <repo>` por env (ou tomar posse de vez) |
| `unable to normalize alternate object path` + `fatal: bad object HEAD:<file>` | **alternates obsoleto** apos realocar a raiz | reescrever o arquivo `alternates` (abaixo) |
| todo env `(unknown)` mas `git` direto funciona | **resolucao de raiz**: o Puro esta lendo outro `root` | `PURO_ROOT` (ver abaixo) |

- **Fingerprint que separa alternates de clone corrompido**: `git rev-parse HEAD` **continua
  passando** (ele so resolve a ref) enquanto `git show HEAD:<arquivo>` **falha**. Essa assimetria
  e a assinatura de alternates quebrado — num clone realmente corrompido os dois caem. Testar
  pelos dois e o que separa o diagnostico.
- **[FATO] Por que realocar quebra**: cada env guarda um `objects/info/alternates` com caminho
  **absoluto** para o mirror compartilhado `<root>/shared/flutter/.git/objects`. Mover/renomear a
  raiz deixa o ponteiro na rota antiga -> objetos inalcaneis -> `bad object`. Vale para QUALQUER
  layout que compartilhe mirror de objetos via alternates, nao so Puro.
- **Fix dos alternates**: reescrever o arquivo para o caminho do mirror na raiz nova, em UTF-8
  **sem BOM, terminada em LF** (formato que o proprio Puro escreve). Backup dos valores
  anteriores antes (reversibilidade).
- **Validacao red-before-green**: `git -C <env>/flutter show HEAD:bin/flutter` em todos os envs
  ANTES (contagem dos que falham) e DEPOIS do fix. Git **nao** valida o alvo do alternates ao
  escrever — um path errado fica silenciosamente quebrado ate o primeiro comando que precise do
  objeto.
- **[FATO] `PURO_ROOT` e a unica lever de raiz; `--root` e IGNORADO** no 1.5.0 (medido: com
  `--root=<dir>` o `ls --json` ainda resolve `~/.puro/envs`; com `PURO_ROOT` setado resolve a raiz
  nova). Sintoma: definir a raiz "nao funciona" e nada muda - o Puro segue no `~/.puro` e pode criar ali um env
  pela metade, gastando centenas de MB. Verificar sempre com `puro ls --json` e olhar o campo
  `path` de cada env. Medido em 1.5.0 — revalidar apos upgrade.
- **Instalacao fragmentada agrava**: com o `root` nao-default, o shim que executa pode morar numa
  arvore enquanto `.verify`/`installs` moram em outra; reancorar a arvore errada nao resolve.
  Conferir onde `root`, os envs e o mirror realmente estao antes de corrigir qualquer coisa.
- **Aviso cosmetico conhecido**: com o `bin` do Puro no PATH, `puro version` acusa "Other Flutter
  or Dart installations detected" apontando o **proprio** `puro.exe` dele. Escanear o PATH por
  `flutter`/`dart` confirma falso positivo; nao bloqueia `flutter`/`dart`.

## Puro: refs penduradas nos envs (mirror podado) — conserto cirurgico (medido 2026-10-17)

- **Sintoma**: `fatal: missing object <sha> for refs/remotes/origin/<branch>` em qualquer comando que
  enumere refs dentro de um env (`git for-each-ref`, `git log --all`). **Nao** e o caso do alternates
  obsoleto (secao acima): ali o ponteiro do mirror esta errado; aqui esta certo e o objeto foi
  **podado do mirror** — as refs vivem no env, os objetos no `shared/flutter/.git/objects`, e um `gc`
  no mirror removeu o que so as refs extras do env alcancavam.
- **[FATO] A enumeracao trunca**: no env medido, `git for-each-ref refs/remotes/origin` imprimia 50
  refs + `fatal` (parecia um repo de 50 refs) e, depois do conserto, 956. O `fatal` aborta a listagem
  na primeira ref quebrada — logo "contei e deu 50" mede a corrupcao, nao o repo.
- **Diagnostico** (20 envs em ~1 min, sem `fsck`):
  `git -C <env>/flutter for-each-ref --format='%(refname) %(objectname)'` -> SHAs unicos ->
  `git cat-file --batch-check` -> toda linha `<sha> missing` e uma ref pendurada.
- **Fix cirurgico**: `git update-ref -d <ref>` por ref quebrada (zero rede, zero disco). Medido:
  15 de 20 envs quebrados, 44 refs removidas, 0 restantes.
- **Por que NAO `git fetch --prune`**: as branches dessas refs **sumiram do upstream**
  (`git ls-remote --heads origin` nao as lista) — nao ha objeto a baixar, o fetch nao restaura nada e
  o `--prune` apagaria a mesma ref pagando rede (em 20 envs de um repo grande, centenas de MB).
  Fetch so conserta ref cujo objeto ainda existe upstream.
- **Prova de que o env continua bom** (nao basta "git parou de reclamar"): `puro flutter --version`
  no projeto pinado -> exit 0 e a versao do pin.
- Evidencia das refs removidas (nome+sha) gravada **antes** de apagar: o unico conteudo de uma ref
  pendurada e o sha.

## Puro: `use -g` crasha com errno 1314 quando o usuario nao pode criar symlink

Sintoma: `puro use -g <env>` aborta com
`FileSystemException: Cannot create link ... (O cliente nao tem o privilegio necessario, errno = 1314)`
e stack `updateDefaultEnvSymlink -> _Link.createSync`. O Puro trata falta de privilegio como
crash duro, nao como erro de ambiente.

- **Causa**: o env global e gravado como **symlink** em `<root>/envs/default` -> `envs/<env>`. No
  Windows criar symlink exige `SeCreateSymbolicLinkPrivilege`, que usuario nao-admin so recebe com
  **Developer Mode** ligado (`HKLM\SOFTWARE\Microsoft\Windows\CurrentVersion\AppModelUnlock\
  AllowDevelopmentWithoutDevLicense=1`).
- **Sonda que isola a causa**: criar um symlink qualquer na sessao do usuario. Se lanca, e
  privilegio — nao caminho ocupado nem ACL. Um diretorio vazio em `envs/default` e **isca**: o
  caminho pode estar livre e o erro persiste.
- **Junction NAO e contorno**: `mklink /J` cria junction sem privilegio, mas `Link.updateSync`
  faz delete+create incondicional, entao consome a junction e volta a falhar no `create` com o
  mesmo errno. Medido: erro identico com a junction pre-existente.
- **Impacto funcional costuma ser zero**: `defaultEnvironment` em `<root>/prefs.json` ja carrega o
  default global; o symlink e redundante para resolver o env. O crash **nao corrompe** o
  `prefs.json`. Checar o prefs antes de concluir que o symlink e necessario.
- **Nao inferir "nao preciso de privilegio" do uso diario**: `puro flutter/dart/eval` funcionam
  sem privilegio de symlink, entao um smoke test verde NAO prova que symlink funciona. O primeiro
  sintoma e `use -g`. So a sonda direta prova.
- **Fix (confirmado por medicao)**: ativar Developer Mode (`AllowDevelopmentWithoutDevLicense=1`)
  como Administrador resolve **permanentemente**; rodar `use -g` uma vez em terminal Administrador
  resolve so ate a proxima troca de default. Com o registro ligado, `use -g` passa a `exit=0` e
  `envs/default` nasce como `SymbolicLink` apontando para o env alvo.
- **`whoami /priv` e a sonda ERRADA**: com Developer Mode ligado e o symlink funcionando, o token do
  processo continua **sem** `SeCreateSymbolicLinkPrivilege` na listagem — o Developer Mode libera a
  criacao por outro caminho, nao injetando o privilegio no token. Quem usa `whoami /priv` como gate
  conclui o **oposto** da verdade ("sem privilegio") e vai procurar ACL/path sem necessidade. A unica
  sonda valida e tentar criar o symlink.
- **Nao precisa restart nem logoff (medido)**: o privilegio valeu no **primeiro processo novo** apos
  ligar o registro — sem fechar terminal e sem relogar. Se no seu caso nao valer, feche o terminal;
  se persistir, logoff/logon (o registro pode ser aplicado por logon em algumas builds).
- **Provar permanencia, nao uma criacao sortuda**: como o modo de falha e `delete`+`create`
  incondicional, criar o symlink **uma unica vez** nao prova o fix. O teste real e trocar o default
  para outro env e voltar (`use -g <outro>` -> `use -g <alvo>`), que exercita o `delete`+`create`.
  Medido: ambos `exit=0` e o symlink repontando certo nas duas direcoes.

## `flutter doctor`: check de PATH do SDK em ambiente multi-versao (medido 2026-10-17)

- O check "Flutter" do doctor exige que `flutter`/`dart` estejam **no PATH apontando para dentro do
  SDK atualmente ativo**. Gerenciador de versoes cujo `bin` contem apenas o proprio executavel
  (ex.: `puro.exe`) **nao** satisfaz: o doctor responde `! The flutter binary is not on your path`.
- Matriz medida (mesma SDK nas duas colunas do PATH):

  | PATH | diretorio sem pin | projeto pinado a outro env |
  |---|---|---|
  | env ativo prependado | `[✓] Flutter` | `[!]` + `resolves to ... not inside your current Flutter SDK checkout` |
  | sem prepend (so o shim do gerenciador) | `[!]` `not on your path` | `[!]` `not on your path` |

- Logo: **prependar o env ativo e a unica fonte de `[✓]`**. Remover o prepend **nao** corrige o aviso
  dentro de projeto pinado — apenas troca o texto do aviso e derruba o `[✓]` em todos os diretorios.
- O aviso `resolves to X ... not inside Y` e **informacao correta** num setup multi-versao: o doctor
  enxerga um SDK por vez (o do PATH). Nao e defeito a "consertar" re-pinando projeto; a unica forma de
  `[✓]` ali e o env do projeto estar no PATH.
- **Nao usar `flutter doctor` como gate de CI**: o exit code e `0` mesmo com `[✗]` (medido: 6 verdes
  + 1 `[✗]` -> exit 0).
- **Entrada de PATH recomendada: a dinamica `<raiz>\envs\default\flutter\bin`** — `envs\default` e o
  symlink que o `use -g` mantem apontado para o env default global. Medido: o doctor segue `[✓]` e a
  entrada passa a **seguir a troca do default** (`use -g <outro>`), em vez de congelar um env. Custo:
  se `envs\default` deixar de existir a entrada fica pendurada e o bare `flutter` some; a entrada
  estatica (`envs\<env>\flutter\bin`) nao tem esse risco, mas engessa o bare `flutter` naquela versao.
- **A gestao de versao por projeto independe do PATH**: medido `puro flutter --version` dentro de
  projeto pinado a `v3-38-10` devolveu `Flutter 3.38.10 - channel stable`, exit 0. O `.puro.json` e
  lido em tempo de comando; o PATH decide **apenas** o que o bare `flutter`/`dart` resolve (o env
  default) — footgun dentro de projeto pinado a outro env, que e exatamente o que o `[!]` do doctor
  denuncia. Nada de re-pinar projeto por causa do PATH.
- **O alerta "Other Flutter or Dart installations detected" do Puro nao vem da entrada de PATH do
  env**: medido com e sem a entrada, o alerta aponta sempre `* <raiz>\bin\puro.exe` (o proprio
  binario do gerenciador). Remover a entrada do env nao silencia o alerta; so tirar o `puro.exe` do
  PATH o faria — e ai o comando `puro` deixa de existir. Tratar como falso positivo e ignorar.

## `flutter analyze` e cego a `export` de arquivo inexistente; o `flutter test` e que pega (2026-10-27)

- **[FATO — reproduzido por probe]** Em barrel (`.dart` com `export`), o `flutter analyze` **nao
  acusa** `export 'arquivo_inexistente.dart'` — devolve `No issues found`, exit 0. O mesmo arquivo
  com `import 'package:pacote/nao/existe.dart'` **e acusado** (`Target of URI doesn't exist`,
  exit 1). A lacuna e especifica de `export`, nao geral da ferramenta.
- **Consequencia pratica**: ao **mover/renomear** um arquivo que e exportado por barrel, o analyze
  passa limpo e o dano so aparece na **compilacao dos testes** — medido: um `git mv` de 2 arquivos
  deixou `39 testes` falhando de uma vez com `Failed to load ... Error when reading '<barrel>'`,
  enquanto o analyze dizia 0 issues no mesmo instante.
- **Prevencao (regra dura)**: depois de `git mv`/renomear/`git rm` de arquivo que aparece em
  qualquer `export`, rodar **tambem** `flutter test` (ou `dart compile`/`build`), nunca so o
  `analyze`. O `analyze` cobre o `import`; a compilacao cobre o `export`.
- **Correlato**: o barrel antigo (de onde o arquivo saiu) **tambem** precisa da remocao do export —
  e esse erro cai na mesma classe cega. Conferir `git status` + barrels de origem e destino e parte
  obrigatoria do checklist de movimentacao de arquivo.

## Gate de toolchain NAO pode exigir `flutter do PATH == pin` em workspace multi-projeto (2026-10-27)

- **[FATO — medido]** Gate no padrao `toolchain-gate.ps1` comparando
  `$vPath (flutter --version) -ne $vPuro (puro flutter --version)` como `Write-Fail` **nao e
  satisfatavel** num workspace com varios projetos: medido em `A:\Projetos`, os `.puro.json` vao de
  `v2-10-0` a `v3-47-6` (**12 projetos, pins divergentes**) e o PATH global aponta para
  `envs\default -> envs\stable` (3.47.6). **Nenhum valor de PATH iguala todos os pins** — so os
  projetos que pinam exatamente a versao do PATH passariam.
- **Fundamento conceitual** (do dono): *"o Puro existe para que cada projeto use a versao apropriada
  do flutter"* — exigir igualdade entre o PATH global e o pin local **contradiz a propria razao de
  existir do Puro**. Quem decide a versao e o `.puro.json`, nao o PATH.
- **O que realmente valida o SDK** e `puro flutter --version == pin` — mantenha **esse** como
  `Write-Fail`. A divergencia do PATH vira **`Write-Warn`** (nao derruba exit code): o risco residual
  so existe se alguem rodar `flutter` **solto** sem `puro` — por isso o AGENTS.md manda sempre via
  `puro flutter`.
- **Nao "consertar" trocando o default/PATH do Puro**: alinhar o PATH ao pin de UM projeto
  **quebra os demais** (aqui trocar para `v3-35-1` faria reprovarem os4 projetos que pinam
  `v3-47-6` = stable, que hoje passam). Efeito colateral facil de nao perceber ao seguir um
  relatorio de auditoria que so olha um repo.
- **Sintoma de que o gate e o arquivo de contrato divergem**: `AGENTS.md` afirmando
  `toolchain-gate ...: exit 0` enquanto o gate retorna 1 = **contradicao doc×ferramenta**; corrigir o
  gate (ou o doc), nunca deixar os dois discordando — `docs de estado que o disco refuta` e defeito.

## Trava de orientacao por form-factor: metrica de JANELA rotaciona com o device (2026-10-28)

- **[FATO — provado em device, 3 leituras de `dumpsys window displays`]** decidir retrato-only vs
  rotacao-livre a partir de metrica de janela (`MediaQuery.sizeOf`, `View.physicalSize`) cria
  **loop de retroalimentacao** em tablet: em paisagem a janela mede 561dp (< 600 → ramo phone →
  pede retrato → o sistema gira → em retrato mede 610dp → ramo livre → sensor volta). O
  `physicalSize` NAO resolve: e a janela do app, e as barras do sistema cortam o lado menor
  (`mAppBounds=Rect(0,0-1280,737)` = 737px em paisagem). Memoizar a emissao so espaca o ping-pong
  (os conjuntos alternam); emissao single-shot em frame pode ser engolida pelo attach do view.
- **Fix canonico**: decisao no lado NATIVO, uma unica vez — `MainActivity.onCreate` le
  `resources.configuration.smallestScreenWidthDp` (menor largura do display em QUALQUER rotacao,
  invariante por definicao) e fixa retrato so se `< 600dp`; acima disso nenhuma requisicao =
  rotacao livre (sensor + trava do usuario decidem). Zero chamadas `SystemChrome` no Flutter.
- Detalhe do diagnostico e das versoes refutadas: LEARNINGS.md do repo.

## E2E (build+install+streaming) por ADB-over-WiFi morre em link instavel; usar USB (2026-10-28)

- **[FATO — 6 tentativas, 4 modos de falha]** `flutter test integration_test/<fluxo>.dart -d <ip>`
  morreu em estagios aleatorios: `device offline` no install (degradando 23s→160s), sessao
  `did not complete` apos ~3-5min, `Connection closed before full header` no port-forward do VM
  service, offline em query shell curta. Power-save do radio derruba TCP long-lived (WS do VM
  service); ping sob carga oscilava 3ms→1569ms com 16% de perda.
- **Knobs que NAO resolveram** (testados um a um): `wifi_sleep_policy 2`, `screen_off_timeout ∞`,
  `svc power stayon`, reconnect ADB, `cmd wifi force-low-latency-mode` (SecurityException em shell
  do Android 14). `user_rotation` pinado no SO e DERROTADO pela orientacao que a Activity pede.
- **Processo**: E2E/sessao longa via USB; WiFi so para operacoes curtas (connect, shell,
  hot-reload). Antes de culpar codigo/teste por falha intermitente: ping sob carga + logcat por
  FATAL — queda aleatoria em estagios diferentes = rede, nao codigo.

## Marcador de tela em teste de widget: Key no elemento raiz, nunca texto compartilhado (2026-11-16)

- **Sintoma**: teste de fluxo falhava na assercao pos-redirect (`find.text('Minhas Vendas')`
  com `findsNothing`) porque o titulo existe no dashboard E nas telas de auth
  (login/registro/redefinicao) — o rotulo e o mesmo, a tela e outra.
- **Causa**: texto de UI e rotulo para humanos, nao identificador de tela; telas irmas
  repetem o mesmo nome de app.
- **Fix**: `Key` estavel no elemento raiz da tela (`Key('dashboard_scaffold')`) e em controles
  de navegacao (`Key('dashboard_menu')`, tiles `Key('modulo_<rota>')`); asserts de rota/nav usam
  `find.byKey`, assert de conteudo continua com `find.text`.
- **Prevencao**: ao escrever o teste, grep o texto-alvo no fluxo e confirme exclusividade;
  se nao for exclusivo, crie a Key na tela produtora no MESMO slice do teste.

## Windows Desktop: `sqflite_common_ffi` e lock de `build\unit_test_assets` (2026-11-18)

- **`sqflite` em Desktop vs Testes**: manter `sqflite_common_ffi` apenas em `dev_dependencies`
  faz os testes passarem, mas falha em runtime ao executar o app no Windows/Linux/macOS. Para
  rodar o app ao vivo no desktop, declarar `sqflite_common_ffi` em `dependencies` e inicializar
  `sqfliteFfiInit()` + `databaseFactoryFfi` quando
  `!kIsWeb && (Platform.isWindows || Platform.isLinux || Platform.isMacOS)`.
- **Gates paralelos no Windows**: não executar `flutter analyze` e `flutter test` em paralelo
  no mesmo pacote/subprojeto no Windows — a concorrência gera erro de acesso em
  `build\unit_test_assets`. Executar em sequência.
## trailing_commas: preserve contra IDE no SDK errado (2026-11-19)

- **Sintoma**: ao digitar vírgula final para forçar quebra de linha, o
  format-on-save da IDE apagava a vírgula; o lint `require_trailing_commas`
  cobrava o que o formatador desfazia.
- **Causa raiz**: duas gerações de formatador no mesmo fluxo — a antiga (SDK
  do PATH/IDE) junta a chamada e apaga a vírgula; a nova tall-style (SDK
  pinado, Dart >= 3.7) a preserva. Sem `.vscode/settings.json` apontando o SDK,
  a IDE formata com o SDK errado.
- **Fix**: `formatter: trailing_commas: preserve` no `analysis_options.yaml`
  (requer language >= 3.8) + `dart.flutterSdkPath` da IDE para o env pinado.
  Custo único de normalização; depois, zero drift.
- **Prevenção**: `dart format` em modo escrita antes do commit (não só o
  check); divergência IDE x CLI recorrente = checar qual SDK a IDE usa antes
  de culpar o lint.
## Teto de 250 linhas em UI: extrair em classes, nunca em funcoes (2026-11-19)

- **Sintoma**: telas de 200-376 linhas com arvore de widgets monolítica e
  helpers `Widget _buildX()` espalhados no arquivo.
- **Porque funcao e pior**: helper que retorna widget perde `const`, perde
  rebuild granular (o pai reconstrói e a função roda de novo — com classe
  `const` a subárvore é pulada) e não é endereçável em teste (`find.byType`
  não acha função).
- **Norma**: arquivo de UI encostando em ~250 linhas quebra a árvore em
  classes de widgets internas focadas (uma responsabilidade visual cada). Se o
  arquivo continuar acima do teto, a UI ganha pasta `widgets/` com todos os
  blocos. Função retornando widget é proibida em UI.
- **Enforcement**: sem lint de tamanho de arquivo no `flutter_lints`, a
  barreira é um gate de contagem (`lib/**/ui/**/*.dart` com mais de 250
  linhas reprova) com prova negativa versionada; revisão cobra o que o gate
  não alcança (função-helper, que só olho treinado pega).
- **Medido**: 8 telas acima de ~190 linhas num app real (pior: 376); base de
  referência mantida abaixo de 120 pela mesma regra.

## Publicação na `pub.dev`: `.pubignore` substitui `.gitignore` e aba *Example* usa só `main.dart` (2026-11-22)

- **`.pubignore` sobrescreve integralmente o `.gitignore` (não soma)**:
  - *Sintoma medido*: ao criar `.pubignore` listando apenas `docs/` e arquivos de governança, o tarball de `flutter pub publish --dry-run` saltou de `59 KB` para **`29 MB`** (empacotando `build/` e `example/build/` com `.cache.dill.track.dill`).
  - *Prevenção*: sempre replicar as exclusões de build/cache/IDE (`.dart_tool/`, `build/`, `.idea/`, `*.iml`, `*.log`) dentro do `.pubignore` e validar o tamanho do tarball no `--dry-run`.
- **Aba *Example* da `pub.dev` renderiza apenas `example/lib/main.dart`**:
  - *Sintoma*: quando `example/lib/main.dart` apenas importa outros arquivos auxiliares, quem avalia o pacote na `pub.dev` vê só o `runApp(...)` sem o código didático do pacote.
  - *Prevenção*: manter o exemplo mínimo de `pub.dev` autocontido em `example/lib/main.dart`, isolando eventuais PoCs robustas em pasta própria excluída pelo `.pubignore`.
- **`environment.sdk` do `flutter create`**: o template trava na versão exata da máquina local; revisar o piso mínimo compatível antes de publicar.

## Inversão de Controle em Apps Kortex: `KortexMaterialApp` e `KortexCupertinoApp` (2026-11-24)

- **Decisão e Motivação**:
  - Evitar o antipadrão de tentar "embutir" o `MaterialApp` ou `CupertinoApp` dentro de um componente customizado replicando manualmente dezenas de parâmetros de rota, tema, localização e navigator. Replicar parâmetros engessa a API e cria atrito de manutenção a cada release do Flutter.
  - A abordagem arquitetural canônica é a **Inversão de Controle com Tipagem Estrita**:
    - O componente raiz (`KortexMaterialApp` ou `KortexCupertinoApp`) recebe a instância completa e configurada do app (`final MaterialApp app;` ou `final CupertinoApp app;`) e a lista de provedores de raiz (`final List<KortexProvider<Object>> providers;`).
    - Envelopa a árvore nativamente com `KortexScope(providers: providers, child: app)`.
- **Vantagens Técnicas Comprovadas**:
  - **Zero engessamento**: 100% dos parâmetros e comportamentos do `MaterialApp`/`CupertinoApp` permanecem nativos e intocados.
  - **Tipagem estrita contra erros**: impede o uso de widgets genéricos ou inválidos na raiz que violariam o contrato da plataforma.
  - **Higiene de dependências**: elimina Service Locators ou injeções redundantes no `main.dart`, permitindo que dependências de aplicação sejam resolvidas via `context.readKortex<T>()` em qualquer descendente.

## Split de pacote utilitário por eixo de dependência (Dart/pub) (2026-11-26)

- **Dependência no pub é por pacote, não por arquivo**: barrel seletivo (`lib/core/core.dart`) não reduz peso — quem depende do pacote resolve o grafo inteiro. *Sintoma medido*: pacote utilitário declarando `http` + `sqflite` + `crypto` onde cada dep servia a um único eixo (`rest/`, `sqlite/`, `core/security`); consumidor só do kernel pagava plugin de plataforma sem usar.
- **Fix**: extrair por eixo (`<pkg>_core`, `<pkg>_rest`, `<pkg>_sqlite`), cada um com suas deps; barrel guarda-chuva só como opt-in com custo declarado no README, nunca como porta default (exemplos/docs usam import seletivo, com gate ou checklist).
- **Corolário — "duas camadas, um pacote" é inexequível**: dependência opcional não existe no pubspec. Núcleo puro-Dart + widgets Flutter exigem dois pacotes (núcleo `sdk: dart` zero-dep + pacote Flutter), ou o pacote único declara Flutter e abandona-se explicitamente o uso em backend Dart. Não há meio-termo; proposta que prometa os dois num pubspec só está errada no desenho.



## Publicação no `pub.dev` e `example/`

- Todo pacote publicável deve ter `LICENSE`, `repository:`, `topics:` (até 5) e **zero dependências não utilizadas** em `pubspec.yaml` (a aba *Dependencies* do `pub.dev` reflete direto o `pubspec.yaml`).
- O `pub.dev` aplica rate limit em `package-created` (máx. ~4 pacotes novos em poucos minutos); em publicações em lote, aguardar ~5 min entre levas.
- `example/lib/main.dart` e `README.md` nunca devem ser stubs mínimos: devem demonstrar na prática os diferenciais e fluxos reais do pacote.

## `go_router`: `go`/`pushReplacement` chegam ao observer como remoção declarativa (2026-12-09)

- **Sintoma**: teste de telemetria esperando `didReplace` após `pushReplacement` recebeu outro tipo: o `go_router` implementa `go` e `pushReplacement` como substituição declarativa da pilha, que o `Navigator` notifica como remoção (`didRemove`) — com `didPush` da entrante no mesmo update — e nunca como `didReplace` imperativo.
- **Causa raiz**: `go_router` é declarativo (páginas); só navegação imperativa direta no `Navigator` gera `didReplace`. Assumir 1:1 entre API (`go`/`push`/`pop`/`pushReplacement`) e callback (`didPush`/`didPop`/`didReplace`) está errado no par declarativo.
- **Fix**: coalescer o batch por microtask — batch contendo remoção vira 1 evento de substituição (template da entrante quando houver); sem remoção, mapear 1:1 (`didPush`→push, `didPop`→pop, `didReplace`→replace). Documentar que, sob `go_router`, `pushReplacement` aparece como substituição, não como `replace`.
- **Corolário**: troca de branch (`StatefulShellRoute`) não gera evento de navigator (navegadores preservados, só alternados) — instrumentar à parte (ex.: reporter no builder do shell comparando `currentIndex`).

## `go_router`: ordem e escopo dos redirects (`GoRouter.redirect` × `GoRoute.redirect`) (2026-12-09)

- **Sintoma**: guard local avaliado no `builder` da rota (com `addPostFrameCallback` + `go()`) renderizava um frame vazio, fugia do `redirectLimit` e estourava exceção fora do `errorBuilder`.
- **Causa raiz**: redirects de rota (`GoRoute.redirect`) participam do mesmo pipeline com limite compartilhado, detecção de loop e conversão de exceção em erro — o top-level (`GoRouter.redirect`) roda primeiro (com auto-recursão), depois os de rota do mais externo ao mais interno (pai tem prioridade). Avaliar guard no builder duplica o mecanismo fora do pipeline.
- **Fix**: guards (globais e por rota) como funções puras e síncronas retornando destino ou `null`; globais no `GoRouter.redirect`, locais no `GoRoute.redirect` correspondente; mesma localização retorna `null` (o próprio `go_router` também ignora destino igual ao atual); falhas caem no `errorBuilder` sem `try/catch` manual.
- **Prevenção**: nunca navegar dentro de `builder` para "guardar" rota — redirect pertence ao pipeline, builder só constrói UI.

## `example/` fora do workspace: `path:` + hospedado no mesmo pacote quebra o solve (2026-12-09)

- **Sintoma**: `flutter pub get` no `example/` falhava com `version solving failed` (`<pkg> from path is forbidden`) — o pacote dependia do núcleo via hospedado (`^x.y.z`) enquanto o `example/` declarava o mesmo núcleo via `path:`.
- **Causa raiz**: o solver vê duas origens para o mesmo nome; exemplo fora do `workspace:` raiz não herda a resolução do monorepo.
- **Fix**: no `example/pubspec.yaml`, declarar o núcleo como hospedado (mesma constraint do pacote), nunca `path:` misturado; `path:` só para o próprio pacote (`../`). (Segunda ocorrência: mesmo sintoma já registrado em outro monorepo — padrão recorrente, não incidente isolado.)
