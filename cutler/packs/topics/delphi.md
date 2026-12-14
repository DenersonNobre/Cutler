# Tópico: Delphi / Object Pascal

Conhecimento transversal de **qualquer projeto Delphi/VCL**. Origem: análise profunda de app Delphi/VCL com grid e campos de quantidade (2026-08-21).

## GUID duplicado em DI Container é silencioso

Quando duas interfaces distintas compartilham o mesmo GUID e são registradas no container via `AddOrSetValue`, o segundo registro sobrescreve o primeiro **sem erro de compilação nem warning**. `Get<InterfaceA>` retorna instância de `InterfaceB` — tipos incompatíveis no parâmetro causam Access Violation em runtime.

**Causa raiz:** `TDictionary<TGUID, TFunc<IInterface>>.AddOrSetValue` é upsert silencioso. O compilador Delphi não valida unicidade de GUIDs entre units.

**Prevenção:** ao criar interface com `['{GUID}']`, verificar duplicidade com busca global no projeto (grep no GUID). IDEs Delphi não alertam sobre isso.

## DFM hardcoded paths quebram em deploy

Propriedades de DFM como `SkinDirectory` com path absoluto são compiladas no binário e só funcionam na máquina do desenvolvedor. Em qualquer outro PC, o componente carrega default ou falha silenciosamente.

**Prevenção:** usar path vazio (componente usa diretório do EXE), path relativo, ou ler de INI. Nunca usar path absoluto em DFM.

## TStringList full load/save como logger é O(n)

`TStringList.Create` + `LoadFromFile` + `Add` + `SaveToFile` a cada chamada de `Log()` lê e reescreve o arquivo inteiro. Com 1000 linhas (~30KB), cada chamada faz 60KB de I/O. `TStreamWriter.Create(path, True)` com append faz write sequencial O(1).

**Trade-off:** `TStreamWriter` mantém handle aberto (recurso); `TStringList` fecha após cada escrita. Para logs com writes frequentes, o custo do handle aberto é menor que o custo de reescrever o arquivo inteiro.

## TAsyncCommand — FResult em TTask.Run sem sincronização

Em Delphi, `TTask.Run` executa em thread pool. Atribuir `FResult` (record) dentro de `TTask.Run` e ler de `GetResult` na main thread é data race — leitura pode ver estado parcial. Mover a atribuição para `TThread.Queue(nil, procedure ... end)` garante que `FResult` só é escrito na main thread.

**Nota:** `Notify()` chamado de background thread também é perigoso se observers atualizam UI. Usar `TThread.Synchronize` ou `TThread.Queue` para qualquer efeito colateral que toque VCL.

## Nil dereference em ramificação else

```pascal
if Assigned(AEdit) then
  TEdit(AEdit).Something
else
  TsEdit(AEdit).Something;  // AEdit é nil aqui!
```

O bloco `else` executa quando `AEdit` é nil → Access Violation. Corrigir com `Exit` antecipado ou `if Assigned` em cada branch.

**Padrão seguro:**
```pascal
if not Assigned(AEdit) then Exit;
if AEdit.InheritsFrom(TsEdit) then ...
else if AEdit.InheritsFrom(TEdit) then ...
```

## Dead code em projetos Delphi — onde procurar

Units mortas podem existir em:
1. Arquivos no diretório mas **não listados no `.dpr`** (nem compilaria se referenciados).
2. Units no `.dpr` mas **não referenciadas** por nenhuma outra unit (compila mas não faz nada).
3. `class var` setados mas nunca lidos (cache morto).
4. Funções locais declaradas mas nunca chamadas.
5. Variáveis declaradas mas nunca usadas (compilador com Hint ligado detecta).

**Verificação:** `grep -r "UnitName" source/` contando ocorrências; se só aparece no próprio arquivo e no `.dpr`, é dead code.

## Cache invalidation com variáveis de módulo

Usar `var` de módulo como cache para detectar "mesmo request" cria estado global mutável que:
- Persiste entre chamadas sem invalidação confiável.
- Não é thread-safe.
- O caller frequentemente ignora o resultado do cache (lógica morta).

**Alternativa:** cache no repository com invalidação explícita, ou simplesmente sempre consultar.

## RowsAffected — consistência em todos os Updates

Quando um UPDATE pode afetar 0 linhas (registro não existe, já atualizado), verificar `Qry.RowsAffected = 0` e levantar exceção. Sem essa verificação, o usuário recebe "Sucesso" sem efeito real — particularmente perigoso em operações de confirmação.

**Padrão:** todos os métodos de update devem ter o mesmo guard:
```pascal
if Qry.RowsAffected = 0 then raise Exception.Create('...');
```

## DelphiLSP.exe roda standalone como LSP stdio — integração com opencode

O language server oficial da Embarcadero (`<RootDir>\bin\DelphiLSP.exe`, RAD Studio 10.4+) **não exige argumentos** para rodar fora do IDE: é um servidor LSP stdio puro (JSON-RPC com framing `Content-Length`). Verificado por probe (spawn + `initialize` → capabilities incluem `publishDiagnostics`, `hoverProvider`, `definitionProvider`, `completionProvider`) e confirmado pelo código de bridge MCP de terceiros que o lança com `CmdLine := '"' + path + '"'`.

- Localizar via registro: `HKCU\Software\Embarcadero\BDS\<ver>\RootDir` + `\bin`. Mapa de versões: 20.0=10.3 (NÃO tem LSP), 21.0=10.4, 22.0=11 Alexandria, 23.0=12, 37.0=13.
- Entrada no `opencode.json` (validada contra `$defs.Config.properties.lsp`: só aceita `command`/`extensions`/`env`/`initialization`/`disabled`):
  ```json
  "lsp": { "delphi": { "command": ["A:\\...\\bin\\DelphiLSP.exe"], "extensions": [".pas", ".dpr", ".dpk", ".inc"] } }
  ```
- **Objeto `lsp` habilita também os built-ins** (descrição do schema: "an object to enable built-ins with overrides") — não existe modo "só custom"; desabilitar built-ins individualmente com `{"disabled": true}`.
- O shutdown do processo termina com Access Violation (`0xC0000005`) — benigno para clientes que matam o child.
- Atrelado ao licensing Embarcadero: funciona em máquina com instalação licenciada; sem projeto carregado, resolução de units além da RTL/VCL pode falhar (o IDE injeta search paths via `didChangeConfiguration`).
- Probe de validação rápida: script Python com `subprocess` + framing `Content-Length` (reutilizável para testar qualquer LSP stdio antes de plugar num cliente).

## KeyPreview herdado: no OnKeyPress de form, Sender é o Form — nunca faça cast de Sender para o controle

Quando um form **base** define `KeyPreview=True` e `OnKeyPress=FormKeyPress` no próprio DFM, os forms filhos herdam o binding (o DFM descendente não precisa repetir). Toda tecla dispara o handler do descendente **antes** do controle focado, com `Sender = Form`. Procs de validação aninhadas que fazem hard-cast (`TsEdit(Sender)`) operam sobre o objeto errado, sem erro em runtime:

- `Edit.SelStart` envia `EM_GETSEL` à janela do form → `DefWindowProc` retorna 0 → `SelStart` é sempre 0;
- `Edit.Text` via `WM_GETTEXT` devolve a Caption do form.

**Sintoma real (app Delphi/VCL, 2026-08-22):** regra `(Key=',') and (SelStart=0)` sempre verdadeira engolia toda `,`/`.` digitada no campo de quantidade — `"2,5"` virava `"25"`, confirmava valor errado ou rejeitava ("supera quantidade"); nas falhas sem refocus o foco derivava pelo ciclo de tabulação até um campo cujo `OnEnter` resetava a tela ("o grid está limpando"). Digits passavam porque nenhuma regra tocava dígitos — bug invisível exceto no separador decimal.

**Fix:** dentro do handler de form usar `ActiveControl` (com guard `ActiveControl = X`) em vez de `Sender`; alternativamente, filtragem por tecla deve ser ligada no `OnKeyPress` do próprio controle. Lembrar que hard-cast `TClasse(Obj)` em Delphi não valida tipo — só `as`/`is` validam.

**Diagnóstico rápido:** se a validação de teclas "funciona para uns caracteres e não para outros", suspeitar de leitura de estado do objeto errado (Sender vs ActiveControl) antes de culpar a regra em si.

## Dois class helpers para a mesma base: o último esconde o primeiro

Declarar um segundo `class helper for TCustomEdit` (mesma unit ou units ambas usadas pelo caller) faz apenas o **último declarado na ordem de uses/declaração valer** — os métodos do primeiro somem dos call sites com `E2003: Undeclared identifier`, sem warning sobre a sobreposição. Sintoma clássico: projeto que compilava quebra ao ADICIONAR um helper novo.

**Fix:** encadear por herança de helper — o pai vai DEPOIS da keyword `helper`:
```pascal
TCustomEditDecimalHelper = class helper(TCustomEditDateHelper) for TCustomEdit
```
`class(TPai) helper for TTipo` (pai antes) é inválido: `E2021 Class type required`.

**Prevenção:** antes de criar um helper para uma base, grep `class helper for <TBase>` no projeto; se já existir, herdar dele em vez de declarar paralelo. (app Delphi/VCL 2026-08-22: extração de um helper de filtro decimal quebrou uma view de consulta que usava os métodos do helper de data.)

## TEdit órfão em testes console: ler SelStart exige parent window

Num runner console (DUnitX), `TEdit.Create(nil)` sem parent não suporta ler/escrever `SelStart`: a propriedade força criação de handle (`EM_GETSEL`) e estoura `EInvalidOperation: Control 'TEdit(...)' has no parent window`. Ler `Text` funciona (cache interno), o que mascara o problema até o primeiro teste tocar caret.

**Fix (fixture DUnitX):** host oculto como parent + handle alocado antes de manipular seleção:
```pascal
FHost := TForm.CreateNew(nil);   // forms top-level dispensam parent
FHost.SetBounds(0, 0, 300, 100);
FHost.HandleNeeded;
LEdit := TEdit.Create(FHost);
LEdit.Parent := FHost;
LEdit.HandleNeeded;              // agora EM_GETSEL/EM_SETSEL funcionam
LEdit.SelStart := N;
```
`TForm.CreateNew(nil)` (não `Create`) evita carregar DFM; mensagens `EM_*` via `SendMessage` são síncronas — não precisa de message loop rodando.

## String helpers (.IsEmpty/.Contains/.StartsWith) exigem System.SysUtils em escopo

`IsEmpty`, `Contains`, `StartsWith`, `Trim`, `Replace` etc. em `string` vêm do class helper `TStringHelper` declarado em `System.SysUtils`. Sem essa unit no `uses` (da unit que usa o helper, não apenas de uma unit transitiva), o compilador não resolve o método e emite **`E2018: Record, object or class type required`** na linha — erro enganoso que parece ser sobre o tipo da variável, mas é sobre o helper invisível.

**Sintoma real (app Delphi/VCL 2026-08-25):** novo arquivo de teste `.pas` com `uses DUnitX.TestFramework, <UnitsDaFeature>.Filter;` usando `Filtro.<Entidade>.IsEmpty` e `SQL.Contains('FROM')` → chuva de `E2018`/`E2029 'END' expected but ',' found`. Adicionar `System.SysUtils` ao `uses` resolveu sem tocar em nada mais.

**Diagnóstico rápido:** se `E2018` aponta para expressões com métodos de string (`X.IsEmpty`, `X.Contains(...)`, `X.StartsWith(...)`) e o tipo está correto, checar `System.SysUtils` no `uses` antes de culpar o tipo da variável.

## Bounded Contexts (Delphi VCL Backend)

- **Desmembramento de Módulos Gigantes**: Em módulos muito extensos como o Financeiro, em vez de criar dezenas de pastas na raiz Modules\ ou violar o SRP inflando o Application Service com 20 métodos, adote a estratégia de **Submódulos Aninhados** (Modules\Financeiro\ContasPagar, Modules\Financeiro\ContasReceber, etc). Isso mantém a raiz limpa e permite que cada submódulo tenha sua própria Tríade de Ouro (Domain, Application, Infra, Presentation).

## TDBGrid: Sobrescrita de RowHeight e leitura de Bookmarks no Indicator

Ao criar componentes herdados de `TDBGrid` e tentar customizar o desenho do Indicador (coluna 0) ou a altura da linha de dados, deve-se considerar o comportamento interno do VCL:
1. **Altura da Linha (`DefaultRowHeight`)**: O `TDBGrid` redefine violentamente a altura das linhas sempre que o dataset abre ou o layout muda (baseando-se no `Font.Height`). Para forçar uma altura customizada (`FRowHeight`), o componente deve sobrescrever o método protegido `LayoutChanged` (herdado de `TCustomGrid`) e reatribuir `DefaultRowHeight := FRowHeight` após o `inherited`.
2. **Desenho Customizado e Bookmarks no Indicator**: Se interceptarmos `DrawCell` para pintar algo na coluna de indicador (`ACol = 0`), o `DataLink.ActiveRecord` NÃO é posicionado automaticamente pelo grid (o grid só posiciona o dataset para pintar as colunas de dados `ACol >= IndicatorOffset`). Se a pintura envolver verificar `SelectedRows.CurrentRowSelected` (bookmarks da linha que está sendo pintada), é **obrigatório** posicionar o ponteiro temporariamente:
   ```pascal
   OldActive := DataLink.ActiveRecord;
   try
     DataLink.ActiveRecord := ARow - TitleOffset;
     // Agora SelectedRows reflete a linha sendo pintada e não a linha ativa global
   finally
     DataLink.ActiveRecord := OldActive;
   end;
   ```
## deprecated em classes Delphi: `end deprecated;` (NÃO inline na declaração)

Ao marcar um tipo classe como legado, a diretiva `deprecated` deve ir no **fim da declaração completa** (após `end`), e NÃO inline após `class`.

- Errado `TCryptoUtils = class deprecated` → compilador espera `;` e quebra.
- Errado `TCryptoUtils = class deprecated 'msg'` → `E2029 ',' or ':' expected but string constant found` quando a mensagem contém espaço/vírgula. Mensagem com aspas (`deprecated 'msg'`) só é válida para **rotinas/métodos**, não para a linha da classe.
- Correto (comprovado em Delphi 11, dcc32 35.0):
  ```pascal
  type
    TCryptoUtils = class
    public
      class function SHA256(const AData: string): string; static;
    end
    deprecated; // motivo (comentário, sem aspas na diretiva)
  ```
- Auto-ruído: a **implementação** dos métodos da classe deprecated, dentro da própria unit, emite `W1000 Symbol 'X' is deprecated` no ponto de compilação da própria unit. Silenciar no topo da unit legada com `{$WARN SYMBOL_DEPRECATED OFF}` antes do `unit`. Como o pragma é **por-unidade-de-compilação**, os consumidores externos (callers/testes) continuam recebendo o aviso normalmente — só o código interno da própria unit para de emitir.
- `deprecated` é hint/warning (não erro): marcar não quebra callers existentes nem altera comportamento — serve apenas para sinalizar "legacy harvest; não usar em código novo" em nível de compilador.
## Auditar boundary de drivers (ORM/DAL com camada de adapters)

Em ORM/DAL com camada de drivers (FireDAC, Zeos, DataSet) e abstração `IDbConnectionAdapter`, o engine relacional deve entrar **somente** via adapter — nenhuma unit de domain/service/query/schema deve importar o driver.

- **Verificação rápida e decisiva** (grep por imports de driver): `rg -l "FireDAC\.|ZConnection|Data\.DB" <pasta-src>` e conferir se os únicos matches estão em `Adapters/` e nos providers-conveniência. Se uma unit de core/query/schema importa o driver → violação de boundary (engine vazando para a camada de negócio).
- **Contracto saudável**: provider genérico delega 100% ao adapter (`Create(adapter)`); providers específicos de driver (`TOrmXProvider`) são classes finas que apenas compõem o adapter e chamam `inherited Create(...)` — não chamam o engine diretamente.
- **Drivers opcionais**: proteger com `{$IFDEF USE_X}` para não forçar o pacote de terceiros no .dpk default (adapte compilação condicional nos adapters/providers do driver).
- Auditoria de boundary custa ~1 grep e evita "consolidar abstração" por suposição — audite antes de mexer (o contrato já pode estar estável).

## GBSwagger annotations (Horse) — registro de rotas via RTTI

O GBSwagger 2.x oferece dois estilos: o clássico (`HorseSwagger()` + `TSwagger.Register.*` procedural)
e o **annotations**, que usa atributos RTTI (requer `System.Rtti`; propriedades `published`).

**Padrão annotations (validado em PoC, 2026-09-06):**
- Registrar o controller inteiro com uma chamada: `THorseGBSwaggerRegister.RegisterPath(TUserController)`
  (varre os métodos com atributos `Swag*` e registra as rotas no Horse). Não precisa registrar rota
  por rota manualmente.
- Controller: `constructor Create(AReq: THorseRequest; ARes: THorseResponse)`; cada método público
  anotado vira uma rota.
- Atributos: `[SwagPath('users','Users')]` na classe; `[SwagGET/SwagPOST/SwagPUT/SwagDELETE]` +
  `[SwagParamPath('id','Id do user')]`, `[SwagParamBody('User', TUser)]`, `[SwagResponse(200, TUser, 'ok', True)]`
  nos métodos; `[SwagProp('descricao', True)]`/`[SwagString]`/`[SwagIgnore]` nas propriedades do schema.
- Config: `Swagger.Config...Info...BasePath('v1')` (prefixa as rotas `/v1/...`); middleware
  `THorse.Use(HorseSwagger())`. UI em `/swagger/doc/html`, spec em `/swagger/doc/json`.

**Compilação CLI (dcc32) — flags obrigatórias:**
- `-NS"System;Winapi;Data;Datasnap;Web;Soap;Xml"` — sem isso, aliases RTL não-scoped (ex.: `SyncObjs`)
  não resolvem e o dcc32 emite `F2613 Unit 'SyncObjs' not found` (GBSwagger/`System.Rtti` disparam).
- `-L<BDS>\lib\win32\release` + `-LU"rtl"` — `-L` do runtime release; o `-U` da linha de comando
  sobrescreve o cfg, então incluir explicitamente o path do lib release junto.
- `.res` do `.dpr` (`{$R *.res}`) gerado via `brcc32` no script de build — nunca assumir que existe
  (fresh clone / CI não o tem).
- GBSwagger resolve DTOs por RTTI: se um `[SwagParamBody]` referencia um tipo, as propriedades do tipo
  precisam estar `published` e visíveis (não `private`).

**Referência de samples:** `HorseSwagger\Samples\Horse\annotations\` (console + controller de exemplo).

## dcc32 CLI: compilar libs de terceiros do source (Horse/Indy) fora da IDE

- **Alias legado do RTL (`SyncObjs`) nao resolve em build CLI** com search path comum: o nome puro `SyncObjs` (sem prefixo `System.`) so resolve via `lib\win32\release` (o default da IDE), NAO via `lib\win32\debug`; e exige `-NS"System;Winapi;Data;Datasnap;Web;Soap;Xml"` para o dcc32 aplicar unit-scope. Sem `-NS` -> `F2613 Unit 'SyncObjs' not found`. Sintoma classico: lib de terceiros (ex.: Horse) compila na IDE mas falha no command-line.
- **Clausula `in '...'` do .dpr e IGNORADA quando a unit esta num package `-LU`**: mesmo apontando para arquivo inexistente (`Breeze in '..\missing\Breeze.pas'`) o compilador resolve a unit do `.dcp` do package sem erro. Para exercitar o codigo do SOURCE de verdade (e nao a .bpl), compilar SEM `-LU` -> units do source viram link estatico.
- **Horse do source via dcc32**: adicionar `<dir>\Horses\Horse\src` ao `-U` (compila estatico no exe) + Indy via `lib\win32\release` + `-NS` + `rsvars.bat`. O provider console usa Indy (`IdHTTPWebBrokerBridge`); nao precisa de `-LU` do Indy.
- **Indy dcu**: ficam em `lib\win32\{debug|release}` (sem .dcp separado); linkar estatico referenciando os .dcu no `-U` e suficiente.

## Variant type conversion em JSON round-trip (ORM/serialização)

- **`VarIsNumeric` não detecta TDateTime**: um Variant do tipo `varDate` (TDateTime) retorna `False` em `VarIsNumeric`. Ao serializar para JSON, `TJSONString.Create(VarToStr(LVal))` produz `"01/09/2026"` em vez de `TJSONNumber.Create(Double(LVal))` que produziria o número serial. Na leitura, o valor volta como string e `Currency(LVal)` ou `TDateTime(LVal)` lança `EInvalidCast` ("Could not convert variant of type (UnicodeString) into type (Double)").
- **Boolean serializa como `-1` em vez de `true`**: `Boolean(True)` armazenado em Variant tem tipo `varSmallint` com valor `-1`. `VarIsNumeric` retorna `True` e `TJSONNumber.Create(Double(...))` grava `-1`. Na leitura, `Boolean(-1)` funciona (qualquer ≠ 0 é True em Delphi), mas o JSON mostra `-1` em vez de `true`.
- **Fix**: em `RowToRecord`, usar conversão explícita com `VarAsType(LVal, varDouble)` para tipos numéricos e `StrToDateDef(VarToStr(LVal), 0)` para datas em formato string. Nunca atribuir Variant diretamente a campos fortemente tipados sem validar o tipo Variant primeiro.
- **Prevenção**: ao serializar Variant para JSON, verificar `VarType(LVal) in [varSingle, varDouble, varCurrency, varDate]` antes de `VarIsNumeric` (que ignora `varDate`). Para booleans, usar `VarType(LVal) = varBoolean` ou comparar com `True`/`False` explicitamente.
- **FireDAC grava TDateTime em coluna TEXT como ISO+ms (`'2026-09-07 13:40:58.707'`)**: `StrToDateTime` (locale pt-BR, espera `dd/mm/yyyy hh:nn:ss`) lança `EConvertError` ao ler de volta. Fix no ORM: tentar `TryStrToDateTime` primeiro (formato local) e, se falhar, substituir o 1º espaço por `T` e usar `ISO8601ToDate` (System.DateUtils, aceita ms). Assimetria escrita/leitura é a causa raiz — o adapter escreve num formato que o parser não lê. (app FireDAC+SQLite com ORM, 2026-09-07)

## Horse: `*` NÃO é wildcard de rota (é segmento literal)

Registrar `THorse.Get('/assets/*', handler)` **nunca casa** (`GET /assets/js/app.js` → 404 "Not Found"). Internamente (`THorse.Core.RouterTree`), um caminho só é dinâmico se um segmento começa com `:` (`:param`, regex `[^/]*`) ou é `(regex)`. `*` entra como chave **literal** do mapa de rotas, então só casaria um path com o caractere `*`.

**Fix:** catch-all real é `THorse.Get('/*', ...)` — o `Execute` do Horse usa `*` como rota de fallback. O handler valida o prefixo:
```pascal
THorse.Get('/*', procedure(AReq: THorseRequest; ARes: THorseResponse; ANext: TNextProc)
begin
  if AReq.RawWebRequest.PathInfo.StartsWith('/assets/') then begin
    ARes.Status(THTTPStatus.OK).ContentType(LMime).Send(TFile.ReadAllText(arquivo, TEncoding.UTF8));
    Exit;
  end;
  ANext();
end);
```

**Gotcha 2 (status órfão):** o fallback `/*` roda DEPOIS da tentativa exata, que já setou o status 404 no response. Se o handler do catch-all apenas faz `Send(...)` sem setar status, a resposta sai com body correto mas status 404. Sempre `Res.Status(THTTPStatus.OK)` explícito no sucesso.

**Gotcha 3 (`SendFile` no provider Indy):** `THorseResponse.SendFile` chama `SendResponse` do provider (Indy) de dentro do próprio request e pode falhar/entregar 404 mesmo com arquivo existente. Para assets de texto, `Send(TFile.ReadAllText(caminho, TEncoding.UTF8))` + `ContentType` é mais robusto. `TPath.Combine` com 3 args causa `E2010 Incompatible types: 'Boolean' and 'string'` no Delphi 11 — montar path por concatenação manual (`dir + 'Assets\' + rel`).

**Prevenção:** nunca assumir que `*` funciona como glob em rotas Horse; usar `/*` catch-all + checagem de prefixo no handler; testar o status HTTP (não só o body) ao servir estáticos. (app Horse servindo assets, 2026-09-05.)

## Wine não carrega packages Delphi (BPLs) — apps com runtime packages são incompatíveis com container Linux

**Sintoma:** container Docker com Wine (headless) roda um `.exe` Delphi compilado com "Link with runtime packages" e crasha em loop (exit 53). Logs só mostram o banner do entrypoint; `WINEDEBUG=+err` revela `err:module:import_dll Library <nome vazio> (which is needed by L"...IndyProtocols280.bpl") not found` e `LdrInitializeThunk ... status c0000135`.

**Causa raiz:** o Wine **não resolve exports mangled de BPLs** (`@Idwinsock2@initialization$qqrv`, `@System@Sysutils@IntToStr$qqrj`). Trace `WINEDEBUG=+module` mostra 7.512 warnings `No implementation for <BPL>.<symbol> imported from <BPL>, setting to <stub>` — afeta TODOS os BPLs (rtl280, dbrtl, IndySystem/Core/Protocols, FireDAC, xmlrtl, BPLs próprios). O primeiro BPL a atingir o caminho fatal gera `c0000135`.

**Contraprova:** NÃO é falta de arquivo. Copiando as 331 BPLs do `bin` do Delphi (hashes idênticos; `pefile` confirma imports todos por nome) o erro persiste **idêntico no Wine 8.0 (Debian bookworm) e Wine 10.0 (trixie)**. Windows nativo carrega os mesmos BPLs sem problema.

**Fix/Prevenção:** app Delphi com runtime packages (`DCC_UsePackage`/`-LU"..."`) NÃO roda em Wine. Única saída para container é build 100% estático (sem BPLs, `Link with runtime packages` off). Para apps nativos, Windows é o alvo natural. (app Delphi em container Wine, 2026-09-06.)
## FireDAC SQLite carrega sqlite3.dll de fora — deploy precisa da DLL junto

**Sintoma:** app Delphi com FireDAC + SQLite roda na maquina de dev sem `sqlite3.dll` na pasta do exe, mas o driver NAO embute o SQLite por padrao (embutir exige rebuild com `SQLite_Static`). O wrapper `FireDAC.Phys.SQLite` carrega a DLL externa dinamicamente.

**Onde ela vem:** busca padrao do Windows — diretorio do exe primeiro, depois PATH. Em maquina com Delphi, os `bin\` das versoes ficam no PATH do sistema; empiricamente o app carregou a copia de OUTRA versao (`20.0\bin`) que aparecia primeiro no PATH — mismatch de versao com as BPLs FireDAC 22.0 (funciona porque o ABI C do SQLite e estavel).

**Fix:** copiar `sqlite3.dll` do `bin` do compilador (mesma versao do FireDAC) para o diretorio do exe no build. FireDAC encontra no app dir primeiro. Verificar modulo carregado com `Get-Process -Id <pid> -Module | ? ModuleName -match sqlite3` — deve apontar para a copia local, nao para PATH.

**Prevencao:** qualquer build de app FireDAC+SQLite deve incluir `sqlite3.dll` (do bin do Delphi usado) no deploy; em maquina limpa sem Delphi o app falha com "cannot load sqlite3.dll". (app FireDAC+SQLite, 2026-09-06.)

## FireDAC SQLite Parameter Typing (`ftUnknown -> ftString`) & Auto-Increment

- **Problema 1**: INSERT/UPDATE com colunas contendo valor variant nulo (`Null`) gera exceção `[FireDAC][Phys][SQLite]-335. Parameter [ID] data type is unknown`. O driver SQLite é estrito e rejeita parâmetros com `TFDParam.DataType = ftUnknown`.
- **Fix 1**: sanitização de parâmetros nulos — caso o valor seja nulo, chamar `LParam.Clear` e, se `LParam.DataType = ftUnknown`, forçar `LParam.DataType := ftString`.
- **Problema 2**: incluir `:id` com valor 0 ou nulo no INSERT impede o AUTOINCREMENT nativo do SQLite (rowid=0 é tratado como valor explícito).
- **Fix 2**: omitir a coluna auto-incremental do row quando o valor é `Null` ou `0`; valores explícitos (>0) são preservados para compatibilidade com Mock adapter.
- **Prevenção**: ao trabalhar com SQLite no FireDAC com parâmetros nulos dinâmicos, sempre garantir que `TFDParam.DataType` esteja definido; omitir colunas auto-incrementais no INSERT de novas entidades.

## Breeze Widgets: fluency chaining em hierarquias

- **Problema**: métodos herdados da classe base (`TBreezeWidget.AddClass`, `AddAttribute`, `SetId`) retornam `TBreezeWidget` (a classe base), não o tipo derivado. Encadear métodos especializados após os da base resulta em `E2018 Record, object or class type required`.
- **Fix**: chamar primeiro os métodos fluentes exclusivos da subclasse (`LInput.Required.Placeholder('...').AddClass(...)`) ou configurar propriedades em instruções separadas.
- **Prevenção**: em hierarquias com interface fluente no Delphi, métodos da classe base que retornam a própria classe base quebram o encadeamento das subclasses; sempre invocar as especializações antes dos métodos da classe pai.

## Gateway Reverso Nginx com `sub_filter` para múltiplas aplicações web

- **Problema**: aplicação web feita para rodar na raiz (`/`) exposta via subcaminho reverso (`/App/`) — links absolutos (`href="/logout"`), formulários (`action="/login"`) e `fetch('/api/...')` disparam para a raiz do host, saindo do contexto (HTTP 404/502).
- **Fix**:
  1. `proxy_pass http://backend/;` (barra final remove o prefixo).
  2. `proxy_redirect / /App/;` + `proxy_cookie_path / /App/;` (reescreve headers Location e cookies).
  3. `proxy_set_header Accept-Encoding "";` (desativa compressão upstream para permitir `sub_filter`).
  4. `sub_filter 'href="/' 'href="/App/'; sub_filter_once off;` (reescreve links/formulários no SSR).
- **Prevenção**: ao desenhar gateways reversos com subpaths, sempre aplicar reescrita de redirects, cookies e corpo com gzip desabilitado no upstream.

## Proteção Dual de Rotas Web (302) vs API REST (401) no Horse

- **Problema**: rota de API retornando 302 para `/login` quebra clientes REST/AJAX; rota web retornando 401 JSON mostra tela de erro ao usuário do navegador.
- **Fix**: middleware de autenticação único com branching semântico:
  ```pascal
  if not IsAuthenticated(Req) then begin
    if Req.PathInfo.StartsWith('/v1/') then begin
      Res.Status(THTTPStatus.Unauthorized).Send('{"error":"Unauthorized"}');
      Exit;
    end;
    Res.RawWebResponse.SendRedirect('/login');
    Exit;
  end;
  ```
- **Prevenção**: segregar resposta de autenticação entre API (`401 JSON`) e página (`302 Redirect`) com base no prefixo do path.

## Consumo de lib via Runtime Packages (`-LU` + BPL)

- **Requisito**: apps que consomem a lib como **binário** precisam de `-LU"rtl;FireDAC;<Lib>"` + BPLs copiadas para o Deploy.
- **Errado**: `..\Source\Patterns` no search path faz o dcc32 recompilar as units no exe (link estático).
- **Correto**: search path aponta para o diretório do `.dcp`/`.dcu` compilado (`solution\Builds\Win32\Debug`), NUNCA para o `Source` da lib. O `.dcp` resolve interfaces sem recompilar.
- **Verificação**: buscar `<Lib>.bpl` nos bytes do `.exe` — se presente, link dinâmico; senão, link estático.
- **Prevenção**: `.dcu`/`.bpl` podem estar desatualizados — sempre recompilar a lib (`build.cmd`) antes do app.

## App console com ANSI e smoke test em CI

- `PadRight` NÃO existe como função global no Delphi — é método `TStringHelper` (`'abc'.PadRight(10)`).
- Colorir e depois aplicar `PadRight` desalinha: os bytes ANSI contam como caracteres. Ordem: **pad no texto limpo, cor depois**.
- Smoke test com `-match` sobre saída ANSI falha — strings ficam interrompidas por sequências de cor. Fix: strip de ANSI antes do match `($out -join "\`n") -replace "\`e\[[0-9;]*m", ""`.
- **Prevenção**: em testes/CI que validam texto de apps com cores, sempre limpar ANSI antes do regex.

## DUnitX XML logger: crash "Unable to create directory"

- **Sintoma**: `--xml:TestResults.xml` (sem diretório) gera `EInOutError: Unable to create directory` e a suíte NÃO roda.
- **Causa**: `TDUnitXXMLNUnitFileLogger.Create` faz `ForceDirectories(ExtractFilePath(AFilename))`; com nome sem componente de dir, `ExtractFilePath` retorna `''` e `ForceDirectories('')` explode.
- **Fix**: usar `--xml:.\TestResults.xml` (qualquer path com diretório).

## BOM UTF-8 em `.cmd` — ruído benigno

- BOM (`EF BB BF`) no início do `.cmd` quebra o parsing da 1ª linha — cmd.exe emite `'<BOM>@echo' não é reconhecido`. O restante do script executa normal e termina com exit 0.
- **Fix**: salvar `.cmd` sem BOM (ANSI/UTF-8 sem BOM).

## Fixtures DUnitX fora do registro não executam

- Adicionar `.pas` de teste em `tests/` não registra no `.dpr`; o DUnitX só executa o que está linkado no `uses`/`in`.
- **Prevenção**: ao criar/renomear fixture, verificar que ela está no `.dpr` e rodar a suíte.

## Ownership de memória: TList sem OwnsObjects e `const` de interface

- `TList<T>` não é owned — `LLista.Free` libera só a lista, nunca os itens.
- Criar objeto inline e passar a parâmetro `const` de interface NÃO incrementa refcount (refcount 0, nunca liberado). Fix: variável local de interface.
- `try/except` sem `finally` esconde leaks no caminho feliz.
- **Prevenção**: sempre liberar itens de `TList<T>`; nunca passar `TClass.Create(...)` direto a `const` de interface.

## `.cmd` — path com `\` final quebra args do dcc32

- Variáveis `%~dp0` terminam em `\`; `"-R"A:\MyApp\"` abre quote que engole o restante da linha — dcc32 recebe arg sem nome de arquivo → help (mas `%ERRORLEVEL%` = 0, sintoma enganoso).
- **Fix**: canonicalizar sem barra final: `for %%I in ("%DIR%.") do set ROOT=%%~fI` e usar `-R"%ROOT%"`.

## Conversão Application → Package (.bpl)

- `.dproj` de package precisa de `MainSource=<Lib>.dpk`, `AppType=Package`, `GenDll=true`, `GenPackage=true`.
- Outputs centralizados `..\Builds`/`..\Deploy` (relativo ao `.dproj`), não `.\Deploy`.
- `build.cmd` garante `.res` via `brcc32` antes de compilar (fresh clone não tem `.res`).

## ORM — DB Bridge / Driver Pattern

- Criar `IDbConnectionAdapter` (interface) para desacoplar driver relacional do ORM.
- `TOrmDbProvider` delega 100% ao adapter; providers específicos (`TOrmFireDACProvider`) são classes finas que compõem o adapter.
- Drivers opcionais sob `{$IFDEF USE_X}` para não forçar pacote de terceiros no .dpk.

## Result Pattern: abstract + herança real + Match<Z>

- `TResult<T> = class abstract(TInterfacedObject, IResult<T>)` com construtor `strict protected` (não-instanciável).
- `TSuccess<T>` e `TFailure<T>` são subclasses sealed finas.
- `Match<Z>` como método concreto na base; acesso via cast (Delphi não infere Z de lambdas).
- Guards de nil com `Assigned()` (comparar methodref a `nil` em classe genérica dá E2035).

## Utilitários e Gotchas do Compilador/RTL

- `System.Hash` Enums (SHA256): qualificar sempre `THashSHA2.TSHA2Version.SHA256` (conflito de nome com método da classe).
- `System.Net.HttpClient`: não requer `RESTComponents` — só `System.Net.HttpClient` + `System.Net.URLClient` no uses.
- Funções inline (`System.JSON`): chamadas que usam tipos de outras units genéricas falham se a unit não estiver no uses.
- `Assert.AreEqual` com `Currency`: usar cast explícito `Assert.AreEqual(Currency(1.24), Currency(Result))`.

## Serialize/FilterEvaluator: ownership e contrato

- `ApplyCriteria` (filter evaluator) devolve lista **sem ownership** das rows — quem chamou libera o `TList` filtrado e depois as rows da fonte.
- Teste do projeto é LF+BOM UTF-8 — editar com o encoding real, não assumir CRLF/1252.

## Breeze: filter `default` com argumentos

- `TBreezeNodeVar.Create` dividia por `|` mas não separava nome do filter dos argumentos (sintaxe `filter:arg`).
- **Off-by-one**: `Pos(':')` na string trimmed + `Copy()` na não-trimmed gerava nome truncado.
- Fix: parsear args no constructor, operar sempre na string `Trim`'d, remover aspas dos args.

## FireDAC requer unidades explícitas de registro de componentes

- Sem as units de registro no `uses`, `TFDConnection` não consegue criar queries internas (`Object factory for class {3E9B315B-...} is missing`).
- Bloco mínimo para SQLite: `FireDAC.Stan.Async`, `FireDAC.Stan.Def`, `FireDAC.Stan.Intf`, `FireDAC.DApt`, `FireDAC.Phys.SQLite`.
- A combinação varia conforme o driver.

## AutoIncrement no ORM Context

- `Context.Insert` enviava `ID=0` no INSERT; SQLite tratava como rowid=0 explícito → `last_insert_rowid()` retornava 0.
- Fix: remover coluna AutoIncrement do row **apenas quando valor é Null ou 0**; valores >0 preservados para Mock adapter.

## IOrmContext não expõe métodos genéricos

- `IOrmContext` (interface) só tem `Insert/Update/Delete` (non-generic). Métodos genéricos (`FindAll<T>`, `Query<T>`) existem apenas na classe `TOrmContext`.
- Solução: repository recebe `TOrmContext` (classe) via constructor.

## Horse controllers não suportam constructor injection

- Horse instancia controllers via RTTI para cada request; construtor não recebe parâmetros.
- **Fix**: `class var FRepo` + `class procedure RegisterRepository(...)`. Service Location aceitável para controllers Horse.

## TOrmRow case-sensitive quebra com schema lowercase

- `TOrmRow` usava `TDictionary<string, Variant>` (case-sensitive). Adapter FireDAC guarda nomes no case do schema (`id`, `task`), constantes usam `COL_ID='ID'` → `HasColumn('ID')` nunca casa.
- **Fix**: `TIStringComparer.Ordinal` → lookup case-insensitive.

## TOrmContext requer properties com setter para hidratação via RTTI

- `TOrmMapper.SetPropertyValue` (RTTI) tenta setar TODAS as colunas mapeadas, incluindo `Id` e `CreatedAt`.
- Propriedades read-only causam exceção em `LProp.SetValue`.
- **Fix**: adicionar setter (pode ser private) para todas as properties com `[Column]`. `[Transient]` para computadas.

## VSA + Hexagonal: estrutura de módulos com Ports por ISP

- Cada feature Command tem seu Port mínimo (ISP) com GUID separado (`ICriarRepository`, `IEditarRepository`).
- Adapter implementa todos os Ports de um módulo. DI via `GlobalContainer.RegisterSingleton` com cast `as`.
- `GetRelativePath` não existe no Delphi 11 — derivar com `StringReplace(file, IncludeTrailingPathDelimiter(root), '', [rfIgnoreCase])`.

## Dual-theme CSS (dark/light) com `data-theme`

- Design tokens em `:root` (dark default) + `[data-theme="light"]` override.
- Sidebar collapsed: `260px → 68px` via classe `.collapsed`. Tooltips via `::after` com `data-tooltip` + `position: absolute`.
- Active Notch: pílula `4px × 24px`, `border-radius: 0 4px 4px 0`, `position: absolute; left: 0`.
- Ícones SVG inline (20×20) — evita dependency de static serving.

## Breeze: `[$include]` não aceita argumentos; `[$if]` e `{{ }}` são limitados

- Widget compartilhado não sabe em qual key da lista buscar dados. Solução: padronizar contexto como objeto irmão de `data` (ex.: `paginacao`) e endpoint hoistar com `LContext.AddPair(LJson.RemovePair('key'))`.
- `[$if]` suporta comparação numérica e booleano nu; `{{ }}` **não** faz aritmética — calcular no servidor.
- Widget sempre lê keys fixas de contexto (nunca depende da key da lista).

## Date parsing de `<input type="date">` — ISO primeiro, fallback locale

- `<input type="date">` envia `yyyy-mm-dd`; `StrToDateDef(data, Date)` com locale `dd/mm/yyyy` converte errado (toda data vira "hoje").
- **Fix**: helper que tenta ISO primeiro (`YYYY-MM-DD`), depois fallback `StrToDateDef`.

## F2039 "Could not create output file" — exe rodando trava o arquivo

- `taskkill /F /IM <app>.exe` antes de rebuildar. Comum em ciclo dev rápido.

## TJSONObject.AddPair(string, TJSONPair) não existe no Delphi

- O overload aceita `AddPair(const Pair: TJSONPair)`. Para transferir sem double-free: `AddPair(RemovePair('key'))`.

## Runner de testes não compila endpoints de app

- Fixtures DUnitX não referenciam units de endpoint (dependem de Horse/HTTP). Erro de compilação só aparece no `build.app.cmd`, não no `build.tests.cmd`.
- **Prevenção**: "build.tests OK" não valida endpoints — smoke test de rede é obrigatório.

## Object Calisthenics: Value Objects para primitivos de domínio

- Evitar passar strings mágicas (`'E'`/`'S'`) na interface de Port. Criar Value Object com enum (`TLancamentoFiltroTipo`) e método `DeQuery` para isolar conversão HTTP na borda.

## BreezeStyleSheet: CSS puro sem tags `<style>`

- Função devolve regras CSS puras — sempre envolver em `'<style>' + BreezeStyleSheet + '</style>'`.
- Exportar `RenderBaseCss` na interface para páginas standalone reutilizarem tokens sem duplicação.

## TBreezeBadge.Dot: tamanho fixo 8×8px, padding 0

- Só para indicadores visuais sem texto. Usar `.Pill.Sm` para badges com texto legível.

## Encoding em Pascal para páginas web: usar entidades HTML

- Usar `&aacute;`, `&oacute;`, `&ecirc;`, `&ccedil;`, `&atilde;` em literais estáticos de views para imunidade a desvios de encoding ANSI→UTF-8.

## Layout de módulos: box nunca scrolla, só o grid

- `.o-scroll`/`.o-container` como flex-column sem scroll de página (`overflow:hidden`). Cada módulo: toolbar fixa + `.o-region` flex:1 com `overflow-y:auto` + pager fixo.

## Use-after-free: `TBreezeWidget.Render` após `Free` → AV 500

- Capturar HTML ANTES do `finally Free`. Padrão recorrente — sempre esquecido.

## TJSONArray.Items[I] retorna TJSONValue — cast explícito necessário

- `TJSONObject(Items[I])` para acessar como objeto. E2010 "Incompatible types" sem cast.

## TJSONNumber.AsInt lança em número com casas decimais — usar AsDouble

- `TJSONNumber(Value).AsInt` chama `StrToInt(Value)` internamente e **lança `EConvertError`** para valores como `0.00` (ex.: `'0.00' is not a valid integer value`).
- APIs que serializam inteiros como float (ex.: `{"campo": 0.00}`) quebram parsers que usam `.AsInt`.
- **Fix**: ler como `Round(TJSONNumber(Value).AsDouble)` (ou `StrToFloatDef`) em helpers `JsonGetInt`.

## Breeze: filter `default` com argumentos — off-by-one no parse

- `TBreezeNodeVar.Create` não separava nome do filter dos argumentos. `Pos(':')` na string trimmed + `Copy()` na não-trimmed gerava nome truncado.
- Fix: parsear args no constructor, operar sempre na string `Trim`'d.

## HTMX + JS externo: anti-pattern de JS embutido em Pascal

- Limite 255 chars por literal, sem tooling/lint. Solução: `app.js` externo genérico via convenções `data-*`.
- CRUD via HTMX: `hx-post`/`hx-put`/`hx-delete` + `HX-Refresh: true` para recarregar sem JS.
- `TBreezeModal`: widget composto (padrão Flutter) — title/content/actions como `AlertDialog`.

## Demo = app real: testes do app vivem na pasta do app

- Testes de lib → `solution/tests/`; testes de app/demo → `solution/demos/<app>/tests/`.
- Runner DUnitX próprio consumindo a lib via `-LU` runtime packages.
- **BPLs da lib precisam ser copiados para o Deploy do runner** (senão `STATUS_DLL_NOT_FOUND`).
- Métodos que devolvem `TArray<T>`/`TList<T>` devem definir ownership (quem libera os itens).

## CI Delphi exige runner self-hosted Windows

- Container Linux não tem `dcc32`. Runner genérico (`ubuntu-latest`) nunca agenda jobs Delphi.
- `.res` ausente em fresh clone — `brcc32` no build script.

## Record helper em enums: chamadas estáticas não funcionam

- `record helper for <EnumType>` não permite `TTipoHelper.FromString(...)` qualificado.
- Fix: record utilitário com `class function FromString(...): TTipo; static;`.

## Pattern.Container: singletons via factory lambda

- `GlobalContainer.RegisterSingleton<IInterface>(function: IInterface begin Result := LInstancia; end)`.
- Não existe `RegisterInstance`.

## Horse: redirects via SendRedirect, não manipulação de Location

- `Res.RawWebResponse.SendRedirect('/...')` para redirecionamentos HTTP nativos.

## Horse: crash em URLs malformadas (%5C, %252f)

- **Sintoma**: servidor Horse morre (`ERR_CONNECTION_REFUSED`) ao receber URLs com `%5C` (backslash) ou `%252f` (double-encode `/`).
- **Causa**: exceção não tratada no handler de rota — o Horse não tem middleware de erro por padrão; a exceção mata o processo.
- **Fix**: adicionar try/except nos handlers de rota, especialmente em rotas que manipulam paths de input (assets, uploads);
  usar `THorse.OnException` para handler global de erros.
- **Prevenção**: toda rota que processa input do usuário (path, query, body) deve ter tratamento de exceção;
  testar com URLs malformadas (`%5C`, `%252f`, `%00`, paths vazios) como parte do smoke test de segurança.

## SPA híbrida ≠ SPA pura

- SSR inicial + client-side tabs (`display:none/block`) + HTMX para CRUD = **MPA com interatividade** ou **SSR app com partial updates**. Não é SPA (sem router, sem `history.pushState`).

## Backtrace/exception handler no DPR (OnException)

- Scratch de diagnóstico: `Application.OnException` (VCL) recebe `Exception` já no loop de mensagens — handler no DPR pode logar classe+mensagem, estado de DataSets (`Active`/`RecNo`/campos com `IsNull`+valor) e backtrace raw de 16 frames.
- **`RtlCaptureStackBackTrace` NÃO está declarado no RTL Delphi 22** (nem em `Winapi.Windows`) — declarar: `function RtlCaptureStackBackTrace(FramesToSkip, FramesToCapture: Cardinal; BackTrace: PPointer; BackTraceHash: PCardinal): Cardinal; stdcall; external 'ntdll.dll';`
- **`GetModuleHandleExW` também não está no RTL** (existem `GetModuleHandleW`/`GetModuleFileNameW`); declarar `external 'kernel32.dll'` + `const GET_MODULE_HANDLE_EX_FLAG_FROM_ADDRESS = 4`. `GetModuleName` aceita `HMODULE`, não endereço — resolver módulo via `GetModuleHandleExW(FROM_ADDRESS, addr, @H)` + `GetModuleFileNameW(H, ...)`.
- **Inline `var array[0..N] of T` local falha** em blocos `begin/end` aninhados (E2004/E2029 no DPR) — declarar arrays/variáveis no bloco `var` do procedimento, não inline.
- Para o `Application.OnException` acessar DataSets, incluir as units dos donos no `uses` do DPR; `FindField`+`IsNull`+`VarToStrDef` para dump de campos sem lançar variante.

## Corrigir mojibake/U+FFFD em fontes: gate + restauração ANSI-1252

- **Gate canônico**: `check_delphi_encoding.ps1` (skill delphi-ide) sinaliza três violações por arquivo: `BOM-UTF8`, `U+FFFD-cru` (bytes reais `EF BF BD` no disco) e `UTF8-sem-BOM` (UTF-8 válido sem BOM). Rodar repo-wide ANTES de declarar "0 corrompidos" — claim em doc sem gate executado é imprecisa (as violações costumam ser pré-existentes e o repo nunca esteve íntegro).
- **U+FFFD impresso como `?` é corrupção real, não render**: fazer probe por BYTES (`EF BF BD`), nunca confiar na exibição. Um `U+FFFD` = um byte 1252 perdido (`N?o` → `Não`, `efetiva??o` → `efetivação`). Pode já estar commiteado (git nunca teve o texto íntegro) → restauração manual por inferência do idioma.
- **Conversão segura em lote**: remover BOM → decodificar corpo como UTF-8 **estrito** (`UTF8Encoding($false,$true)`) → re-encodar com `GetEncoding(1252)` + `EncoderExceptionFallback` (lança se algum caractere não couber, ex.: emoji `U+2705` → mapear para `[OK]` antes) → `WriteAllBytes` sem BOM. Fallback `DecoderExceptionFallback` igualmente estrito.
- **Armadilha do placeholder `?`**: script que usa `?` como marcador de U+FFFD e converte via `.Replace('?', $fffd)` corrompe interrogações literais (ex.: `` `// É tributação externa?` ``) → padrão nunca casa. Fix: construir `from` com `[string][char]0xFFFD` concatenado, sem placeholder.
- **`.dfm` não aceita BOM UTF-8** (`Invalid character in stream`); `.dproj` é XML UTF-8 com BOM (exceção aceita).
## Console app + FireDAC: factory de wait cursor (TFDGUIxWaitCursor)

- Sintoma: Object factory for class {3E9B315B-F456-4175-A864-B2573C4A2201} is missing... drop component [TFDGUIxWaitCursor] ao usar FireDAC em runner console/headless.
- Causa: o setter TFDCustomManager.WaitCursor chama FDCreateInterface(IFDGUIxWaitCursor, ...) (FireDAC.Comp.Client) � **o proprio setter exige o factory**; apps VCL registram implicitamente, console nao.
- Fix canonico: referenciar a unit **FireDAC.ConsoleUI.Wait** no uses (registra IFDGUIxWaitCursor para o provider console). WaitCursor := gcrNone NAO ajuda (o setter tambem requer o factory).
- DUnitX: TDateTime e tipo distinto de Double � Assert.AreEqual(0.0, valorTDateTime) falha E2532; usar Assert.AreEqual(TDateTime(0), valorTDateTime).
## Edicao de .pas/.dpr/.dproj via CLI: ASCII round-trip DESTROI bytes >127

- **Sintoma**: script que le e grava fonte com Encoding.ASCII (GetString/GetBytes) converte TODO byte acentuado (0x80-0xFF) em `?` irreversivelmente (`M�dulo no habilitado` -> `M?dulo n?o habilitado`). O compilador NAO acusa; o `?` vira texto literal defeituoso em runtime (mensagens de erro, labels).
- **Causa raiz**: Encoding.ASCII e lossy - decodifica qualquer byte >127 como `?` (0x3F); a re-encodagem nunca recupera os bytes originais. Se commitado, nem git checkout recupera (o texto esctruido e o que fica).
- **Fix**: editar fonte ANSI-1252 via script SEMPRE com GetEncoding(1252) (bijection byte-a-byte sobre os 256 valores, e byte-preserving), ou splice por indices de bytes sem re-encodar. Validar com `git diff` antes do commit (so linhas-alvo, zero `?` novos) e rodar o gate de encoding.
- **Prevencao**: regra de pipeline: `.pas`/`.dfm`/`.dpr`/`.dproj` -> cp1252 ou byte splice; NUNCA Encoding.ASCII; nunca ferramenta de edicao que re-encode UTF-8 conteudo ANSI com acentos. Conteudo comprovadamente ASCII puro (nenhum byte >127) pode usar qualquer encoding.

## Ocultacao de identificador e resolucao case-insensitive na RTL (THttpClient vs THTTPClient)

- **Sintoma**: Compilador acusa `W1020 Constructing instance of 'THttpClient' containing abstract method` ou `E2003 Undeclared identifier: 'Accept'/'ConnectionTimeout'` ao criar classe base wrapper de transporte HTTP.
- **Causa raiz**: O compilador Delphi/Object Pascal e case-insensitive. Declarar uma classe com o nome `THttpClient` oculta o tipo nativo `System.Net.HttpClient.THTTPClient` dentro de seus proprios metodos e construtores.
- **Fix**: Qualificar explicitamente o namespace completo da RTL (`System.Net.HttpClient.THTTPClient.Create`, `procedure ConfigurarClient(const AClient: System.Net.HttpClient.THTTPClient)`).

## Restricoes de Type Aliases Genericos e Metodos Abstratos no Delphi 10.3 Rio

- **E2508 em Type Aliases Genericos**: Delphi 10.3 Rio nao aceita restricoes (constraints) de tipo em aliases genericos (ex: `IModuleContext<T: TFormDefault> = IVisualModuleContext<T>;` falha com `E2508 Type parameters not allowed on this type`). Especializar sempre via heranca direta de interface (`IVisualModuleContext<T: TFormDefault> = interface(IModuleContext)`).
- **Abstract Error (codigo 216) por chamada de `inherited`**: Chamar `inherited Metodo(...)` em subclasses quando o metodo pai e `virtual; abstract;` dispara `EAbstractError` em runtime. Subclasses devem implementar o contrato sem invocar `inherited`.

## Corrupcao de terminadores em .dfm (\r\r\n / CRCRLF) e erro fatal do RLINK32

- **Sintoma**: Compilacao via MSBuild falha com `error E2161: Error: RLINK32: Error opening file "Caminho\MeuForm.dfm"`.
- **Causa raiz**: Manipulacoes automatizadas no Windows em modo texto onde quebras de linha `\n` sao convertidas implicitamente para `\r\n` quando o texto ja continha `\r\n`. Isso gera quebras duplicadas `\r\r\n` (CRCRLF duplo), intercalando linhas em branco espurias e corrompendo o parser do vinculador de recursos do Delphi (`RLINK32.exe`). O gate de encoding `check_delphi_encoding.ps1` nao acusa o problema porque os bytes continuam sendo caracteres validos.
- **Fix**: Manipular e injetar blocos em `.dfm` estritamente em modo binario (`wb`) com terminadores `\r\n` unicos (`b'\r\n'`). Se o arquivo for corrompido, restaurar via `git checkout HEAD <arquivo.dfm>` e reaplicar a alteracao com `newline=''`.

## Memory Leak ao instanciar subclasses de TInterfacedObject sem variavel de interface

- **Sintoma**: FastMM / `ReportMemoryLeaksOnShutdown` acusa vazamento inesperado de pequenos blocos (ex: `21 - 28 bytes: TMeuContexto x 1`).
- **Causa raiz**: Classes que herdam de `TInterfacedObject` dependem do gerenciamento automatico de contagem de referencias (ARC). Ao instanciar `TMeuContexto.Create;` como instrucao avulsa sem atribuir a uma variavel de interface (`var Ctx: IMeuContexto`), o metodo `_AddRef` nunca e disparado (RefCount permanece em 0). Como e uma classe interfaciada, o compilador nao gera desalocacao automatica, gerando vazamento na heap.
- **Fix**: Declarar e atribuir sempre a uma variavel de interface (`var Ctx: IMeuContexto; begin Ctx := TMeuContexto.Create; ... end;`). Ao sair do escopo, o compilador emite o `_Release` automaticamente, destruindo a instancia.

## Colapso de colunas no TDBGridEh com AutoFitColWidths

- **Sintoma**: Colunas de dados importantes (como `descricao`) desaparecem do grid ou sao renderizadas com largura 0 px, enquanto outras colunas aparecem espremidas.
- **Causa raiz**: Ao habilitar `AutoFitColWidths := True;` globalmente no `TDBGridEh` em grids com muitas colunas de larguras fixas (cuja soma excede a largura visivel da janela), colunas configuradas com `AutoFitColWidth := True;` e sem `Width` explicito recebem o espaco residual negativo, colapsando para largura zero.
- **Fix**: Configurar largura explicita em todas as colunas essenciais (`Columns[I].Width := 250; Columns[I].AutoFitColWidth := False;`) e desativar o ajuste automatico global (`AutoFitColWidths := False;`), garantindo scroll horizontal fluido e legibilidade total dos dados.

## Limite de 8191 caracteres do cmd.exe quebra compilacao dcc32 com muitos search paths

- **Sintoma**: `A linha de entrada é muito longa` — o processo `dcc32.exe` nunca e executado.
- **Causa raiz**: O shell nativo do Windows (`cmd.exe`) possui um limite rigido de 8191 caracteres para strings de comando. Em projetos modulares (VSA) ou com muitas bibliotecas terceiras (Horse, FireDAC, ORMs), a concatenacao de flags `-U"..."` no script de build manual excede rapidamente esse limite.
- **Fix**: Priorizar sempre o fluxo **MSBuild-first** via `.groupproj` ou `.dproj` (`msbuild solution/App.groupproj /p:Config=Debug /p:Platform=Win32`), pois o MSBuild resolve os caminhos internamente e os envia via arquivos de resposta (`.rsp`). Se a invocacao direta de `dcc32` for estritamente necessaria, externalizar os search paths em um response file (`dcc32 @paths.rsp App.dpr`).

## Generics com delegates em interfaces causam falhas internas no compilador Delphi

- **Sintoma**: Compilador falha com erros internos ou de resolucao de tipos ao tentar expor metodos com generics e delegates funcionais (ex.: `Match<Z>(TFunc<T, Z>): Z`) diretamente no contrato de uma interface genérica (ex: `IResult<T>`).
- **Causa raiz**: O compilador Delphi tem limitacoes estruturais na resolucao de metodos genericos parametrizados com delegates em interfaces puras.
- **Fix**: Manter metodos de transformacao com tipo generico de retorno (`Match<Z>`) como metodos concretos na classe base genérica (`TResult<T>`), acessiveis via typecast controlado. Na interface (`IResult<T>`), expor apenas operacoes com efeitos colaterais de aridade simples sem retorno generico (`IfSuccess(TProc<T>)`, `IfFailure(TProc<IFailure>)`).

