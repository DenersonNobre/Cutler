# Tópico: Lazarus / Free Pascal (FPC)

Conhecimento transversal para **qualquer projeto Lazarus / Free Pascal**.

---

## 1. Unit `Interfaces` é Mandatória no Topo do `.lpr`

Em aplicações LCL (visuais), a unit `Interfaces` inicializa o backend do widgetset gráfico (Win32, Win64, GTK2, Qt5, Cocoa).
- **Regra inquebrável**: No arquivo `.lpr`, `Interfaces` **deve ser a primeira unit** na cláusula `uses` (ou imediatamente após `cthreads` no Linux).
- **Sintoma de erro**: Se omitida ou posicionada após units que tocam componentes visuais, o programa compila normalmente, mas aborta na inicialização com `TGApplication: No widgetset found`.

---

## 2. Automação com `lazbuild` Exige FPC no `PATH`

O utilitário `lazbuild` não compila código diretamente; ele delega a compilação invocando `fpc.exe`.
- **Regra**: Antes de chamar `lazbuild`, garanta que o diretório binário do compilador (ex: `<LazarusDir>\fpc\<versao>\bin\<target>`) esteja exportado na variável de ambiente `PATH`.
- **Isolamento em CI/CD**: Utilize `--primary-config-path=<dir>` (ou `--pcp`) para evitar concorrência com o `%APPDATA%\lazarus` do usuário e use `--no-write-project` para impedir que o `.lpi` sofra alterações indesejadas no Git.

---

## 3. Padrão de Encoding: UTF-8 Nativo (Nunca ANSI-1252)

Diferente do Delphi legado (que padroniza código e formulários em ANSI Windows-1252), o ecossistema Lazarus / LCL opera estritamente em **UTF-8**.
- **Regra**: `.pas`, `.pp`, `.lpr`, `.lfm`, `.lpk`, `.lpi`, `.inc` devem ser salvos em UTF-8 (com ou sem BOM).
- **Prevenção**: Ferramentas que assumem ANSI-1252 corrompem acentuação (gerando `U+FFFD` ou mojibake). A LCL espera strings UTF-8 em todos os controles visuais (`Caption`, `Text`).

---

## 4. Modos de Linguagem: `{$mode objfpc}` vs `{$mode delphi}`

O Free Pascal adota dialetos distintos controlados por `{$mode}`:
- **`{$mode objfpc}` (Padrão Lazarus)**:
  - Atribuição de métodos/eventos **exige o operador `@`**: `Btn.OnClick := @BtnClick;`.
  - Generics exigem palavras-chave explícitas: `generic class` na definição e `specialize TBox<T>` na instanciação.
- **`{$mode delphi}`**:
  - Compatibilidade com Delphi: omissão do `@` em eventos e suporte direto à sintaxe de generics estilo Delphi XE (`TList<T>`).
- **Diretiva `{$H+}`**: Obrigatória no cabeçalho das units para habilitar `AnsiString` (strings longas dinâmicas) em vez de `ShortString` (limitado a 255 caracteres).

---

## 5. Heaptrc (`-gh`): Diagnóstico Nativo de Memory Leaks

O compilador Free Pascal inclui o módulo **Heaptrc** para detecção de vazamentos de memória sem dependência de bibliotecas externas.
- Habilitar nos modos Debug com `-gh` acompanhado de `-gl` (para exibir arquivo e linha no backtrace).
- Em esteiras automatizadas, utilize `SetHeapTraceOutput('heaptrace.log')` para capturar os diagnósticos em arquivo e validar se houve zero vazamentos.

---

## 6. Arquitetura Modular de Pacotes (`.lpk`) e DAG

- O pacote **Core** fica no topo da árvore de dependências (sem acoplamento com pacotes de apresentação, ORM ou banco de dados).
- A ordem de compilação em esteiras de build deve seguir a ordem topológica da DAG.
- **RTL e FCL** são unidades embutidas no compilador Free Pascal; **nunca** as liste como dependências no XML de um `.lpk`.
- Unidades de registro em DesignTime necessitam do caminho `$(LazarusDir)\packager\units\$(TargetCPU)-$(TargetOS)` para resolver `LazarusPackageIntf`.

---

## 7. Referências Oficiais da Comunidade

- [Documentação Oficial do Lazarus (pt)](https://wiki.freepascal.org/Lazarus_Documentation/pt)
- [Documentação Oficial do Free Pascal](https://www.freepascal.org/docs.html)
- [Lazarus para Usuários do Delphi](https://wiki.freepascal.org/Lazarus_For_Delphi_Users/pt)
- [lazbuild Wiki](https://wiki.freepascal.org/lazbuild)

---

## 8. LSP (Language Server Protocol) para Lazarus com `pasls`

> Os caminhos abaixo usam placeholders: `<LAZARUS_ROOT>` = raiz de instalação do Lazarus, `<VERSAO_FPC>` = versão do FPC embarcada (ex.: `3.2.2`). Substitua pelos valores reais da sua máquina.

- **Binário Canônico**: `<LAZARUS_ROOT>\Tools\bin\pasls.exe` (compilado com Free Pascal / lazbuild a partir de `genericptr/pascal-language-server`).
- **Engine Subjacente**: Baseado diretamente na biblioteca **CodeTools** do próprio Lazarus (`components/codetools`).
- **Variáveis de Ambiente Suportadas**:
  - `PP`: Caminho completo para o compilador `fpc.exe`.
  - `FPCDIR`: Diretório das fontes da RTL/FCL (`fpc\<ver>\source`).
  - `LAZARUSDIR`: Diretório base do Lazarus (`Lazarus-4.6`).
  - `FPCTARGET`: Target OS (`win64`, `linux`, `darwin`).
  - `FPCTARGETCPU`: Target CPU (`x86_64`, `i386`).
- **Configuração no `opencode.json`**:
  ```json
  "lazarus": {
    "command": ["<LAZARUS_ROOT>\\Tools\\bin\\pasls.exe"],
    "extensions": [".pas", ".pp", ".lpr", ".lpk", ".inc"],
    "env": {
      "PP": "<LAZARUS_ROOT>\\fpc\\<VERSAO_FPC>\\bin\\x86_64-win64\\fpc.exe",
      "FPCDIR": "<LAZARUS_ROOT>\\fpc\\<VERSAO_FPC>\\source",
      "LAZARUSDIR": "<LAZARUS_ROOT>",
      "FPCTARGET": "win64",
      "FPCTARGETCPU": "x86_64"
    }
  }
  ```
- **Conflito com DelphiLSP**: Em projetos Lazarus, `DelphiLSP.exe` não deve analisar arquivos `.pas` pois rejeita diretivas FPC (`{$mode objfpc}`, `specialize`, `@` em method pointers) e units da LCL. O `pasls` deve ter precedência nesses projetos.
- **Spawn no opencode só via abertura no editor do TUI** (2026-09-15): `Read` do agente e `FilePart` via API do `opencode serve` NÃO abrem documento no worker LSP — zero spawn. Para o pasls subir, abrir o arquivo (`.pas`/`.lpr`/`.lpk`/`.lpi`) no editor do TUI. Detalhe transversal (órfãos de LSP wedgam o worker) em `global_learnings.md`.
- **Latência de init do pasls**: o `initialize` só responde após ~12s (escaneia 142 packages globais + todos `.lpk`/`.lpi` sob o rootUri antes de emitir bytes em stdout — verificado por handshake manual). Se o cliente LSP abandonar o handshake, otimizar: responder capabilities de pronto e fazer o scan lazy no 1º `didOpen`. O server isopod expõe `--save-log <file>`, `--save-replay <file>`, `--replay` para capturar a transcrição de frames.
- **Sem `env` configurado, o pasls deriva caminhos com macro não expandida**: sem `PP`/`FPCDIR`/`LAZARUSDIR`/`FPCTARGET`/`FPCTARGETCPU` no `env` do LSP config, o fallback quebra (`...\$(Lazarusdir)\fpc\3.2.2\...` + prefixo do CWD). Defina as 5 variáveis no `env` (vê config acima).

## 9. "Variant Stack Overflow" no FPC 3.2.2 — causa raiz real: shadowing de built-in

- **Sintoma original**: `TBreezeFilters.Length/Capitalize/Reverse/Truncate` lançavam `EStackOverflow` ao serem chamados (filters removidos da suíte).
- **Causa raiz REAL (verificada por assembly `-al`)**: o método de classe `Length` **oculta o built-in `Length`** dentro do escopo da própria classe. `Length(S)` dentro de `TBreezeFilters` resolve para `TBreezeFilters.Length(S)` (aceita `Variant`) → **auto-recursão infinita** (`BREEZE.FILTERS$_$..._LENGTH` chamado por `CAPITALIZE`).
- **Fix**: qualificar o built-in: `System.Length(S)` em qualquer método de classe que tenha um método homônimo.
- **O que NÃO era a causa (corrigido)**: sondas isoladas mostraram que `String(Variant)`, `Variant + Variant`, `Variant > Variant`, `Variant = String` **não estouram** no FPC 3.2.2 objfpc. A teoria de "operator overloads recursivos de Variant" estava incorreta.
- **Ainda assim, boa prática**: usar `VarToStr`/`VarType`/conversões tipadas em vez de casts `String(Variant)` — evita conversões implícitas e é mais claro.
- **Padrão geral de shadowing**: qualquer método de classe com nome de função built-in (`Length`, `Copy`, `Str`, `Value`, etc.) sombreia o built-in **dentro da classe** — sempre qualificar com `System.` quando a intenção for o built-in.
- **Como diagnosticar auto-recursão/stack overflow em FPC (procedimento)**:
  1. Compilar a unit isolada com `-al` (`fpc -al unit.pas`) → gera `unit.s` (listing AT&T/Intel do FPC).
  2. No `.s`, listar os procs (`.globl`/`.seh_proc`) e **procurar `call <label_da_própria_função>`** — a função que se chama a si mesma é a auto-recursão (ex.: `CAPITALIZE` → `call BREEZE.FILTERS$_$..._LENGTH`).
  3. **Differential probe é armadilha**: o MESMO código compilado inline num `program` pode NÃO reproduzir (a classe/unit não é compilada). Concluir "só estoura como unit separada" é falso — a causa é o que a unit compilada contém (ex.: shadowing). Não parar no diferencial; ir ao assembly.
  4. Não fixar teoria de causa raiz antes de isolar a chamada recursiva exata no assembly (a teoria "operator overloads de Variant" custou sessões de debug errado).

---

## 10. Portabilidade Delphi → FPC 3.2.2 (`{$mode objfpc}`)

Ao portar código Delphi/VCL, itens que **não existem** no FPC 3.2.2 objfpc e quebram o build:

| Delphi | FPC 3.2.2 | Fix |
| ------ | --------- | --- |
| `TCustomAttribute` | não existe | classe base própria (`TMyAttribute = class`) |
| `class procedure Map<T>` / métodos genéricos | não suportado | remover generics; parametrizar por `TClass`/`ClassName` |
| `TArray<T>` / `TList<T>`/`TObjectList<T>` direto | exige `specialize` | usar `TList` + casts `TObject(...)`/`Pointer(...)` |
| `TIntArray` | não existe | `TIntegerDynArray` (unit `Types`) |
| `Default(T)` em métodos genéricos | não aplicável | remover método genérico |
| campo record `Operator` | palavra reservada | renomear (ex: `Op`) |
| `TJSONParser` | unit `jsonparser` | adicionar `jsonparser` ao uses (não é em `fpjson`) |
| `TFPHashList` | unit `contnrs` | adicionar `contnrs` ao uses |
| `TJSONObject.Get(Name, Unassigned)` | overload ambíguo | `Find(Name)` + `Item.Value` (Variant) |
| ponteiro de record | não declarado | declarar `PMyRec = ^TMyRec` explicitamente |
| `override` em provider | precisa de `virtual` no pai | marcar métodos base como `virtual` |
| `FormatSettings.Invariant` (Delphi) | membro não existe | `Fmt := DefaultFormatSettings; Fmt.DecimalSeparator := '.';` + passar a `FloatToStr`/`TryStrToFloat` |
| atribuir à variável do `for` | proibido (`Illegal assignment to for-loop variable`) | usar `while` + `Inc(I)` com ajuste manual do índice |
| `TJSONObject.Add` com chave duplicada | lança `SErrDuplicateValue` (e libera o valor) | `if Obj.IndexOfName(f) <> -1 then Obj.Delete(Obj.IndexOfName(f)); Obj.Add(f, v);` |
| record com seção `private`/`public` | sintaxe inválida (`expected ":" but found ...`) | FPC 3.2 não aceita visibilidade em records (objfpc) — deixar campos públicos e encapsular via funções livres |
| `class function` em record | sintaxe inválida (`END expected but CLASS found`) | FPC 3.2 não aceita métodos `class`/estáticos em records (objfpc) — usar funções livres `RecordConv(ARec)` no lugar |

**Regra geral**: em `{$mode objfpc}`, nenhum padrão Delphi "mágico" (generics em classe/método, attributes, type helpers) é garantido — validar cada símbolo antes de usar.

---

## 11. LCL ≠ VCL/Delphi — API de Grids e Controls

Componentes visuais LCL têm API própria que **diverge do VCL/Delphi**:

- **`TDBGrid` usa `TDBGridOption` (`dg*`)**, não `TGridOption` (`go*`): `goRowSelect`→`dgRowSelect`, `goColMoving`/`goSorting` **não existem** para `TDBGrid`.
- **`TStringGrid` do LCL não tem**: `SortGrid`, `MoveRow`, `ClearRow`, `RowIsSelected`, opção `goSorting`. Sort manual via `Cells` + `CompareStr`; `RowCount`/`ColCount` existem.
- **`TDBGrid` não tem `RowCount`/`RowIsSelected`/`SelectRows`**; acesso aos dados via `DataSource.DataSet`; multi-seleção via `SelectedRows: TBookmarkList` (`Count`, `Items[]`, `CurrentRowSelected`, `Clear`).
- **`TDataSet.Bookmark: TBookmark`** (Pointer), não `TBookmarkStr`; `Bookmark := SelectedRows[I]` funciona.
- **`TSpeedButton`** fica na unit **`Buttons`** (não `StdCtrls`); `TEdit`/`TComboBox`/`TMemo`/`TLabel` ficam em `StdCtrls`.
- **Accessor de property não aceita expressão qualificada**: `property Msg: String read FLabel.Caption` → erro de compilação. Usar getter `function GetMsg: String;`.
- **Shadowing de property herdada**: declarar `property Options: TMyOptions` dentro de `TDBGrid` descendente oculta o `Options` herdado (`TDBGridOptions`) e quebra `Options + [dg...]`. Renomear a property própria (ex: `GridOptions`).

---

## 12. RTTI de Propriedades e Serialização JSON (FPC 3.2.2)

Para serializar entidades (ou qualquer objeto) via reflexão clássica em FPC 3.2.2 `{$mode objfpc}`:

- **Campos `published` são PROIBIDOS**: `Symbol cannot be published, can be only a class`. Só **properties** `published` (com `{$M+}` na classe) geram RTTI. Padrão: `property Name: String read FName write FName`.
- **`GetPropValue`/`SetPropValue`** (unit `typinfo`) leem/gravam properties `published` de forma confiável; o identificador é o nome da **property** (não do campo).
- **`GetPropList(Instance, out PropList)`** aloca a lista internamente (`GetMem`); o caller libera com `FreeMem(PropList)` (e fica `nil` se count=0).
- **Discriminar tipo por `PTypeInfo^.Name`** (`'AnsiString'`, `'LongInt'`, `'Double'`, `'Boolean'`, `'TDateTime'`) — `GetPropValue` retorna `Variant` e perde Float×DateTime (ambos `varDouble`).
- **Variável local `ClassName` colide com `System`** (objpash.inc) — usar outro nome (ex: `AEntityClassName`).
- **Datas**: `DateToISO8601(ADate)` (default UTC) emite `1990-05-17T00:00:00.000Z`, estável no round-trip com `ISO8601ToDate`. `DateToISO8601(ADate, False)` emite offset local (`-03:00`) e **NÃO** faz round-trip estável — nunca usar para serialização.
- **`fpjson`** emite `Double` em notação científica (`9.5000000000000000E+000`) — JSON válido e round-trip estável, mas não é saída "bonita".

## 13. Servidor HTTP com FPC (fcl-web): `fphttpapp` + `httproute`

- **Sem `RegisterRoute` global**: registrar rotas via `HTTPRouter.RegisterRoute('/path', @Handler)` — `HTTPRouter` é **função** que devolve o singleton `THTTPRouter` (unit `httproute`).
- **`TRouteEvent = procedure(ARequest: TRequest; AResponse: TResponse) of object;`** — método com **2 parâmetros e sem `Sender`**. Não confundir com `TRouteCallBack` (procedimento simples `procedure(TRequest; TResponse)`).
- O handler é **método de objeto** (`of object`); a instância precisa estar viva durante `Application.Run` (criar no `.lpr`, liberar no `finally` após `Run`).
- `TFPHTTPApplication` (unit `fphttpapp`): `Application.Title`, `Application.Port`, `Application.Initialize`, `Application.Run`. Requer `fcl-web` + `fcl-base` (`custapp`) em `-Fu`.
- Erro de assinatura comum: passar método com `(Sender; ARequest; AResponse)` → `Incompatible type for arg no. 2: Got ... expected procedure(TRequest;TResponse)`. O `TRouteEvent` não tem `Sender`.
- `TResponse`: `Content`, `ContentType` (ex.: `text/html; charset=utf-8`), `Code` (200). (app web fcl-web, 2026-09-10)

## 14. Unit names com ponto — arquivo com NOME COMPLETO

- `unit Shared.PageLayout;` exige arquivo **`Shared.PageLayout.pas`** (não `PageLayout.pas`) nos `-Fu`. Se o arquivo for só o último componente, o FPC falha com `Can't find unit Shared.PageLayout` mesmo com o `-Fu` apontando para o diretório.
- A mesma regra vale na resolução de `uses` com nome pontuado — sempre nomear o arquivo com o nome completo da unit.
- Para compilar units em subpastas (ex.: árvore VSA `modules/<m>/features/<f>/`), adicionar `-Fu` de **cada** diretório (FPC não recursa) — e se o `.cmd` usar continuação `^`, garantir **CRLF** (LF puro quebra o batch). (app VSA fcl-web, 2026-09-10)

## 15. Interface refcount vs Free explícito — misturar gera Access Violation

- **Sintoma**: AV no bloco `finally` (frame `fin$...`) ao fazer `ObjFree := TJsonXxxRepository.Create(...); IFace := ObjFree;` e depois `IFace := nil; ObjFree.Free;` na mesma rotina. Toda a rotina pode rodar limpa e só explodir na liberação.
- **Causa**: classes que implementam `IInterface` (`TInterfacedObject` e derivados) mantêm refcount gerenciado; misturar a referência de interface com `Free` explícito dá dupla gestão de ciclo de vida no mesmo objeto.
- **Fix (2 padrões seguros — escolha UM)**:
  1. **Gerir 100% via interface**: `Repo := TJsonXxxRepository.Create(...)` … `finally Repo := nil; end;` (padrão da suíte de testes da lib); nunca `Free` manual.
  2. **Gerir 100% via objeto concreto**: segurar a variável tipada do objeto e chamar os métodos direto, `finally ObjFree.Free; end;` — mesmo padrão do entrypoint real (`.lpr` segura os repos concretos).
- **Regra**: não atribuir a interface E depois `Free` o objeto — escolha um dono. (app FPC com repos, 2026-09-11)

## 16. fpjson: `TJSONObject.Get(name, '')` devolve vazio para nós NUMÉRICOS

- **Sintoma**: `Obj.Get('Valor', '')` (overload String) retorna `''` (o default) quando o nó é numérico (`15075`), mesmo o valor existindo; já `Obj.Find('Valor').AsString` retorna `'15075'`.
- **Causa**: o overload String de `TJSONObject.Get` só honra nós de tipo `jtString`; para números/booleanos devolve o default silenciosamente — sem erro, sem exceção.
- **Fix**: para ler número, usar os overloads tipados (`Get(name, 0)`, `Get(name, 0.0)`, `Get(name, Int64(0))`) ou `Find(name).AsFloat/AsInteger/AsInt64`. `AsString` no nó direto também funciona, mas o helper `Get` com default String não.
- **Prevenção**: ao mapear linha JSON para entidade, nunca ler campo numérico via "getter string com default" — o valor vira `0`/`''` silencioso e agregações somam zero (sintoma clássico de "dados legados lidos como 0"). Verificado por probe FPC dedicado (app ORM fcl-web, 2026-09-12).

## 17. `Math.IfThen<T>` genérico não compila em FPC 3.2.2 ("Generics without specialization")

- **Sintoma**: `IfThen(cond, b1, b2)` com `Boolean`/`String` na `Math` lança `Error: Generics without specialization cannot be used as a type` (e/ou "Incompatible type").
- **Causa**: em FPC 3.2.2 as rotinas genéricas da `Math` (IfThen/StringList params) exigem especialização explícita (`specialize Math.IfThen<Boolean>`), que nem sempre resolve bem com inferência de tipo em expressões aninhadas.
- **Fix idiomático**: criar um helper tipado próprio no lugar — ex.: `function Iff(const ACond: Boolean; const ATrue, AFalse: Boolean): Boolean;` numa unit de utils e usar `Iff(...)` no código. Evita `specialize` inline e mantém legibilidade.
- **Prevenção**: ao usar ternário com `IfThen` no FPC 3.2.2, preferir helper tipado local; se usar `specialize`, testar a expressão completa em probe isolado antes de integrar (ORM FPC, 2026-09-13).

## 18. SQLdb (FCL): 1º statement auto-inicia transação; DDL dentro de transação some com rollback

- **Sintoma**: `StartTransaction` explícito após qualquer statement lança `EDatabaseError: Transaction already active`; e uma `CREATE TABLE` executada com `BeginTransaction` ativo some após `Rollback`.
- **Causa**: `TSQLConnection.ExecuteDirect` chama `TSQLTransaction.MaybeStartTransaction` no 1º statement (sqldb.pp L1491/2385) — a transação liga automaticamente. Opção `stoExplicitStart` faz raise em vez de auto-start. Consequência: se DDL rodou dentro de uma transação que depois sofre rollback, a tabela é desfeita.
- **Fix no provider**: `BeginTransaction` deve ser idempotente (`if not FTransaction.Active then FTransaction.StartTransaction;`); `Commit`/`Rollback` só atuam `if FTransaction.Active`. Para criar schema estável, executar DDL e commitar a transação auto-iniciada ANTES de abrir transação explícita de DML.
- **Types no mapeamento**: SQLite via SQLdb reporta `INTEGER PRIMARY KEY` como `TAutoIncField` (`ftAutoInc`), `TEXT` como `TMemoField` (`ftMemo`), `COUNT(*)` como `TLargeintField` (`ftLargeint`) — o converter `TDataSet→JSON` precisa cobrir `ftAutoInc` além de `ftInteger`/`ftSmallint`/`ftWord` (probe5: col[0] TAutoIncField type=14).
- **Boolean SQLite**: coluna `INTEGER` 0/1 vira `TJSONIntegerNumber`; `TJSONObject.Get(name, False)` NÃO converte número→bool (retorna False mesmo para 1) — getter de bool deve checar `JSONType=jtBoolean`/`jtNumber` (probe5: `Get(active_int, False)=FALSE` com valor 1).
- **`sqlite3.dll` em runtime**: sem a DLL no dir do exe/PATH, `Conn.Open` lança `EInOutError: Can not load SQLite client library` (silencioso na compilação — só explode em runtime). (ORM SQLdb FPC, 2026-09-13)
## 19. Zeos 7.0.3 (FPC): transacao SQLite e armadilha do cache OPM da IDE

- **Transacao SQLite exige setup especifico**: com defaults (`AutoCommit=True`, `TransactIsolationLevel=tiNone`) o `Rollback` NAO descarta INSERT (o driver SQLite tem guard `if TransactIsolationLevel <> tiNone` nos `Commit`/`Rollback`/`StartTransactionSupport` — ZDbcSqLite.pas), e `StartTransaction` explicito falha com `Invalid operation in AutoCommit/non AutoCommit mode`.
- **Fix (transacao)**: `AutoCommit := False` + `TransactIsolationLevel := tiReadCommitted` ANTES de `Connect`; nao chamar `StartTransaction` (auto-inicia no 1o statement); `Commit`/`Rollback` guardados por `InTransaction`. Apos connect com `AutoCommit=False`, `InTransaction` e SEMPRE `True` (= `not AutoCommit`) — divergente do SQLdb.
- **Cache `.ppu` OPM da IDE quebra runner/fpc**: ao compilar com `-Fu` apontando para os `.ppu` do cache OPM (`<home>`) o executavel fica ~4.5MB, `DriverManager.GetDrivers.Count=14` e `Connect` lanca `EZSQLException: Requested database driver was not found`. Compilando do `src\` do Zeos (`zeosdbo703\src\{component,core,dbc,parsesql,plain}`) o exe fica ~2.4MB, 8 drivers e o SQLite registra. Os `.ppu` OPM sao compilados pela IDE com opcoes/`-dZEOSDEBUG` divergentes do fpc direto.
- **Registro do driver**: o driver SQLite so registra se a unit `ZDbcSqLite` entrar no link (seu `initialization` chama `DriverManager.RegisterDriver`); se nao, `Connect` falha com `driver not found`. Units nao-visuais do Zeos compilam com fpc direto sem LCL.
- **Tipos Zeos/SQLite**: `INTEGER PK` → `ftInteger` (nao `ftAutoInc` como SQLdb), `VARCHAR/TEXT` → `ftString`, `REAL` → `ftFloat`, `BOOLEAN` → `ftBoolean`, `COUNT(*)` → `ftLargeint`. Zeos trunca `INTEGER` > 32-bit (`1234567890123` → `1912276171`) — use REAL/TEXT para valores grandes. (ORM Zeos FPC, 2026-09-13)

## 20. Record com métodos exige `{$modeswitch advancedrecords}`; `GuidToString` embrasa o UUID

- **Sintoma**: `TDomainEvent = record ... function ToJSON: String; ... end;` compila com `Fatal: Syntax error, "END" expected but "FUNCTION" found` em `{$mode objfpc}` (mesmo em FPC 3.2.2).
- **Causa**: em modo `objfpc`, métodos/class methods/properties dentro de `record` so sao aceitos com o mode switch de advanced records ativo.
- **Fix**: declarar `{$mode objfpc}{$H+}` seguido de `{$modeswitch advancedrecords}` na unit que define records com métodos. Validado: instance methods, `class function ... static` e `function`/`procedure` em records passam a compilar.
- **`GuidToString` infla o UUID**: em FPC 3.2.2 Windows, `GuidToString(CreateGUID)` devolve `{XXXXXXXX-XXXX-...}` com chaves (38 chars), nao 36. Para um `uniqueId` canonico sem delimitadores, normalizar: `if (Length(S)=38) and (S[1]='{') then S := Copy(S, 2, 36);`.
- **Prevencao**: ao criar IDs de dominio (envelope, dedupe key), normalizar UUID para 36 chars na factory e afirmar `Length=36` no teste — nunca depender do formato bruto do runtime. (app de mensageria FPC, 2026-09-14)

## 21. FPC 3.2.x NAO tem `reference to`/funcoes anonimas — metodo retorna method pointer

- **Sintoma**: `procedure RunInTransaction(const ACallback: reference to procedure);` falha com `Error: Identifier not found "reference"` + `Syntax error, ")" expected but "TO" found` — tambem em `{$mode delphi}` e tambem com `{$modeswitch anonymousfunctions}` (`Warning: Illegal compiler switch "ANONYMOUSFUNCTIONS+"`).
- **Causa**: funcoes anonimas e o tipo `reference to ...` (closures) so existem no trunk 3.3.1+; o release 3.2.2 NAO contem a feature. Em 3.3.1+, os dois modeswitches necessarios em objfpc sao `{$modeswitch anonymousfunctions}` E `{$modeswitch functionreferences}` (mesmo em delphi mode estao off por default). Verificado empiricamente com probe compilado no FPC 3.2.2 [2026/02/20].
- **Fix para FPC estavel (3.2.x)**: declarar um tipo de callback classico `type TRunInTransactionCallback = procedure of object;` e aceitar esse method pointer no parametro. Ao passar, o method reference exige `@` em objfpc (`Ctx.RunInTransaction(@Probe.Action);` — o form `Probe.Action` sem `@` gera `Incompatible type ... Got "untyped"`). Closures/lambdas capturadoras ficam para quando a lib migrar para FPC 3.4.
- **Gotcha adicional**: parametros open-array obrigatorios (`procedure ExecuteSQL(const ASQL: String; const AParams: array of Variant);`) exigem `[]` explicito na chamada em objfpc (`Ctx.ExecuteSQL('...', [])`); sem o 2o arg: `Wrong number of parameters specified`. (app de mensageria FPC, 2026-09-14)

## 22. SQLdb: proximo statement apos Commit/Rollback RE-ABRE transacao automaticamente

- **Sintoma**: apos `RunInTransaction` (BeginTransaction/ExecSQL/Commit) com sucesso, `P.InTransaction` retorna `True` quando verificado logo apos uma `SELECT COUNT(*)` — teste de "transacao fechada" falha sem razao aparente.
- **Causa**: `MaybeStartTransaction` do SQLdb liga a transacao automaticamente no 1o statement apos qualquer fim de transacao; a checagem `InTransaction` feita DEPOIS de uma nova query le a transacao RECEM-aberta, nao a do bloco.
- **Fix em testes**: afirmar `not P.InTransaction` IMEDIATAMENTE apos commit/rollback e ANTES de emitir qualquer query nova; queries de verificacao posteriores podem reabrir transacao (normal e inofensivo). Protegendo com probe isolado (`StartTransaction`→DDL→INSERT→Commit ⇒ `Active=False`, count=1 confirmado).
- **Prevencao**: em assercao de estado transacional, separar sempre "verificar estado" de "consultar dados" — nunca intercalar o select antes do assert. (app de mensageria FPC, 2026-09-14)

## 23. Frames LCL derivados exigem `.lfm` MESMO em construcao programatica (`RequireDerivedFormResource` nao protege)

- **Sintoma**: `TFrame` derivado criado programaticamente (sem `.lfm`) estoura em runtime com dialogo `Resource <Classe> not found. Press OK to ignore and risk data corruption. Press Abort to kill the program.` — o form pai abre, o frame embutido crasha no `Create`.
- **Causa** (`lcl/include/customframe.inc:219-222`): `TCustomFrame.CreateNew` faz `if not InitInheritedComponent(Self, TFrame) then raise EResNotFound` — **frames derivados SEM recurso `.lfm` lancam `EResNotFound` INCONDICIONALMENTE**, ignorando `RequireDerivedFormResource`. So forms (`TCustomForm.ProcessResource`) respeitam a flag global (`False` => apenas loga, nao lanca).
- **Fix**: criar `.lfm` minimo por frame/form (`object TMinhaClasse: TMinhaClasse ... end`); adicionar `{$R *.lfm}` na unit; registrar no `.lpi` com `HasResources=True` + `ComponentName` + `ResourceBaseClass` (Frame/Form). O layout construido no constructor e aplicado depois (o `.lfm` vazio carrega primeiro e e sobrescrito).
- **Prevencao**: qualquer `TFrame`/`TForm` derivado em app desktop precisa do `.lfm` companion registrado — nunca assumir que construcao 100% programatica dispensa resource. (app desktop LCL, 2026-09-16)
- **Gotcha adicional (Caption)**: `TFrame` (LCL) NAO publica `Caption` (diferente de `TForm`) — o streamer LCL rejeita `Caption` no `.lfm` de frames (`Error reading ... Caption: Unknown property`). `.lfm` minimo de frame deve conter apenas props publicadas (`Left`/`Top`/`Width`/`Height`/`Align`/`AutoSize`); o layout real vai no constructor. (app desktop LCL, 2026-09-16)

## 24. FPC: `TStringList`.`DelimitedText`/`.`Text` corrompem SQL de aliases e de clausulas multi-palavra

- **Sintoma**: builder de query SQL que renderiza colunas/clausulas via `FColumns.DelimitedText` ou `FConditions.Text` produz SQL invalido quando um item contem espaco: `TStringList.DelimitedText` referencia o item com aspas duplas (`u.id,"p.title AS role_name"`) e `.Text` emite um CRLF separador (`WHERE a = ?<CRLF>ORDER BY...`). Resultado no SQLdb: `ESQLDatabaseError: near "u": syntax error` (token seguinte vira operando invalido); no motor de memoria funciona porque o parser ignora layout.
- **Causa**: em FPC, `DelimitedText` usa semantica de CommaText (adiciona `"` em itens com espaco/delimitador), e `TStringList.Text` junta itens com quebras de linha (`sLineBreak`) e NAO com espacos. Ambos sao uteis para dados, nao para montar SQL.
- **Fix**: renderizar clausulas com loop explicito + separador manual (`for I := 0 to Count-1 do` com `', '`/`' '`), incluindo prefixos de clausula (`ORDER BY `/`GROUP BY `/`HAVING `) escritos literalmente antes do loop. Condicoes de WHERE devem juntar com espaco (o prefixo `AND `/`OR ` ja vai no item, como em AndWhere.
- **Prevencao**: nunca usar `DelimitedText`/`Text`/`CommaText` para serializar SQL a partir de listas cujos itens podem conter espacos (aliases `AS x`, `col DESC`, `col = expr`) - sempre join manual. (query builder SQL, 2026-09-17)

## 25. FPC: `TDateTime` em `array of Variant` cai em `VarToStr` (locale) se nao tratado como `varDate`

- **Sintoma**: ORM em memoria com `ExecuteSQL(SQL, AParams: array of Variant)` grava coluna de data passada como `TDateTime` no formato locale (`15/09/2026` no pt-BR); a leitura por `ISO8601ToDate`/`GetDateTime` lanca `EConvertError: Invalid date/timestamp`.
- **Causa**: ao atribuir `TDateTime` a um open array `array of Variant`, o valor vira Variant do tipo `varDate`. `VarIsNumeric` NAO inclui `varDate` no FPC, entao `FormatVariantLiteral`/`VarToStr` formata a data com `ShortDateFormat` do locale. Qualquer conversao de Variant->String de data e locale-dependent no FPC/Delphi.
- **Fix**: antes do fallback `VarToStr`, adicionar ramo explicito: `if VarIsType(AVar, varDate) then Exit('''' + DateToISO8601(VarToDateTime(AVar)) + '''');` (unit `dateutils`). No FPC NAO existe `VarIsDate` (funcao da VCL/Delphi) - usar `VarIsType(X, varDate)`.
- **Prevencao**: literal de data em SQL/interpolacao sempre ISO8601 (`DateToISO8601`), nunca `VarToStr` de variante; ao comparar/armazenar datas, round-trip simetrico (mesma funcao de formato na escrita e leitura). (lib ORM com motor JSON em memoria, 2026-09-19)

## 26. Topologia Padrão de Solução Lazarus/Delphi (`solution/`)

Em projetos Delphi e Lazarus, o código e os artefatos de compilação são estritamente organizados sob o diretório `solution/`:

```text
Projeto/
├── docs/                                 # DOCUMENTAÇÃO E GOVERNANÇA
│   ├── PRD.md, SPEC.md, DESIGN.md
│   └── plan/                             # DINÂMICO (README.md e epics/epic-*.md)
├── docker/                               # Containerização e compose
└── solution/                             # CONTÊINER TÉCNICO PASCAL
    ├── source/                           # Código-fonte da aplicação
    │   ├── shared/                       # Candidatos à biblioteca corporativa compartilhada (helpers, componentes neutros)
    │   ├── core/                         # Núcleo estrutural da aplicação
    │   │   ├── layout/                   # Shell visual da aplicação (PageLayout.pas)
    │   │   ├── persistence/              # Contexto de banco e ORM
    │   │   │   └── migrations/           # Scripts SQL DDL versionados (Schema e dados iniciais)
    │   │   ├── views/                    # Templates globais Breeze (*.brz)
    │   │   └── widgets/                  # Componentes de tela compartilhados
    │   └── modules/                      # Bounded Contexts em Vertical Slices
    ├── tests/                            # Test Runner e suíte automatizada (.lpi, .lpr, Units)
    ├── builds/                           # Artefatos intermediários (.ppu, .o, .dcu, .dcp) -> .gitignore
    └── deploy/                           # Binário final (.exe), DLLs runtime e assets de execução
```

- **Isolamento de Builds e Deploy**:
  - No `.lpi`: `<Target><Filename Value="..\Deploy\$(TargetCPU)-$(TargetOS)\$(Config)\app.exe"/></Target>`
  - `<UnitOutputDirectory Value="..\Builds\$(TargetCPU)-$(TargetOS)\$(Config)"/>`
- **Higiene do Repositório**: As pastas `solution/builds/` e `solution/deploy/` (exceto assets obrigatórios) são ignoradas pelo `.gitignore`, mantendo o repositório limpo.

## 27. Framework Web Horse em FPC: Handlers, Middlewares e Dialeto Delphi

- **Assinaturas Estritas de Rota**:
  - Handlers Finais de Rota: devem utilizar estritamente 2 parâmetros: `procedure(Req: THorseRequest; Res: THorseResponse)`.
  - Middlewares: utilizam 3 parâmetros: `procedure(Req: THorseRequest; Res: THorseResponse; Next: TNextProc)`. Devem chamar `Next()` para permitir que o pipeline continue ou abortar o fluxo com `Res.Status(...).Send(...)`.
- **Modo `{$MODE DELPHI}{$H+}` Mandatório**: Units que interagem com Horse, manipulam sessões genéricas (`Req.Session<T>`) ou registram arrays de callbacks de rota devem declarar `{$MODE DELPHI}{$H+}` no topo. No modo padrão `{$mode objfpc}`, generics requerem `specialize` e passagens de função exigem `@`, causando falha de compilação.

## 28. FPC 3.2.2: Bug de Otimização `-O3` com `rtl-generics` (`Fatal: Internal error 200510011`)

- **Sintoma**: Crash do compilador `Fatal: Internal error 200510011` ao compilar no modo Release.
- **Causa**: Bug no otimizador de nível 3 (`-O3`) do compilador FPC 3.2.2 em x86_64 ao tentar inlining em nós de coleções genéricas de `generics.collections.pas` / `rtl-generics` (como o `TRadixTree` do Horse).
- **Regra**: No arquivo `.lpi`, configure `<OptimizationLevel Value="1"/>` no modo Release, mantendo SmartLink e strip de símbolos ativos sem acionar a falha interna do compilador.

## 29. Criptografia e Aritmética Bitwise de 32 bits em Pascal

- **Range & Overflow Checks (`-Cirot`)**: Algoritmos criptográficos (SHA-256, HMAC, CRC, MD5) realizam rotações e somas bitwise que naturalmente sofrem overflow módulo 2^32. Em suítes de teste com `-Cirot` (`{$Q+}{$R+}`), isso gera `ERangeError`.
  - **Regra**: Declarar `{$Q-}{$R-}` localmente no cabeçalho das units criptográficas para permitir operações bitwise naturais de 32 bits.
- **Entropia de Salt**: Invocar `Randomize` a cada geração de salt reinicia a semente (`RandSeed`) com o relógio do sistema, produzindo salts idênticos em chamadas consecutivas no mesmo timestamp.
  - **Regra**: Chamar `Randomize` exclusivamente na seção `initialization` da unit e combinar a indexação com acumuladores de entropia.
## 30. Compilação de Pacotes Headless no Linux: Colisão de Nomenclatura no FPC / Lazbuild

- **Sintoma**: Ao compilar aplicação headless via lazbuild no Linux, units clientes que consomem um pacote de terceiros (ex: horse) falham com Identifier not found para todos os tipos principais exportados pelo pacote.
- **Causa Raiz**: No Linux, os identificadores de unidades no disco são normalizados em lowercase para .ppu (horse.ppu). Quando o Lazarus compila um pacote chamado horse com lazbuild -B <pkg>.lpk, ele gera compulsoriamente um arquivo bridge <packagename>.pas (horse.pas) na raiz contendo apenas RegisterPackage(...). Esse arquivo gera um horse.ppu de 20 linhas que sombreia e sobrescreve a unit real do framework de mesmo nome.
- **Padrão de Resolução no Dockerfile / CI**:
  1. No .lpk, liste apenas as sub-units do pacote (ex: src/Horse.Commons.pas, src/Horse.Core.pas), omitindo a unit raiz com mesmo nome do pacote.
  2. Execute lazbuild --add-package-link <pkg>.lpk e lazbuild -B <pkg>.lpk para gerar o registro formal do pacote (.compiled).
  3. Copie a unit bridge completa (horse.pas) contendo todas as re-exportações e o provider nativo.
  4. Recompile essa unit diretamente via compilador fpc (fpc -MDelphi -Scghi -O1 -Fu<src> -FU<output_ppu> <unit>.pas), sobrepondo o .ppu final com o artefato completo.

## 31. Mojibake em HTML SSR: FPC Linux lê fontes UTF-8 sem BOM como CP1252 (`-FcUTF8`)

- **Sintoma**: No navegador testando app em container Linux, strings literais dos `.pas` viram mojibake ("DisponÃvel", "ManutenÃ§Ã£o") enquanto templates lidos de arquivo (`.brz`, assets) renderizam corretos. No Windows local o mesmo código produz UTF-8 correto — testes UT locais passam e **mascaram** o bug de produção.
- **Causa Raiz**: No builder Linux (FPC 3.2.2, locale POSIX/C), o compilador assume que arquivos-fonte `.pas` **sem BOM** estão na codepage do sistema (CP1252). Literais UTF-8 (`'Disponível'` → bytes `c3 ad`) são lidos como 2 chars CP1252 e re-codificados para UTF-8 (ex: pelo `fpjson` via `SysToUTF8`), gerando dupla codificação (`c3 83 c2 ad` = `Ã\xad`). No Windows o FPC interpreta os mesmos fontes como UTF-8, por isso a divergência cross-plataforma.
- **Fix canônico**: Adicionar `-FcUTF8` ao `<CustomOptions>` de todos os `.lpi` (projeto, Release e base; testes UT/IT). Instrui o FPC a interpretar os fontes como UTF-8 independentemente do locale da plataforma de build.
- **Verificação**: Rebuild do container → strings corretas no navegador; suíte UT/IT segue verde.
- **Prevenção**: Qualquer `.lpi` novo (projetos, testes, ferramentas) deve incluir `-FcUTF8` nos `CustomOptions`. Alternativa canônica: salvar fontes `.pas` com BOM UTF-8 (padrão do editor Lazarus), que dispensa a flag. (2026-09-20)
