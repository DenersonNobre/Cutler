---
name: lazarus-ide
description: >
  Use when working on Lazarus and Free Pascal (FPC) projects: .lpi project and .lpk package
  XML configuration, lazbuild CLI automation, build modes (Debug/Release), package dependency
  DAGs, search paths, LCL vs VCL differences, .gitignore templates, UTF-8 encoding standards
  (BOM and no-BOM), FPC modes ({$mode objfpc} vs {$mode delphi}), unit and form (.pas + .lfm)
  registration, Heaptrc memory leak detection, and troubleshooting common FPC compiler errors.
---

# Referência de Configuração e Engenharia para Projetos Lazarus / Free Pascal (FPC)

Guia de engenharia, arquitetura de pacotes, automação de compilação e diagnóstico para projetos desenvolvidos em **Lazarus** e compilados com **Free Pascal (FPC 3.2+)**.

---

## 1. Visão Geral do Ecossistema de Arquivos

O ecossistema Lazarus adota uma separação rigorosa entre código-fonte, metadados de projeto, definições de pacotes modulares e sessões de usuário:

```text
[Projeto Principal]
  ├── MeuProjeto.lpi        ← Configuração e opções de build do projeto (XML Lazarus)
  ├── MeuProjeto.lpr        ← Ponto de entrada do programa (Lazarus Program Source)
  ├── MeuProjeto.lps        ← Sessão de usuário (NUNCA versionar - estado local da IDE)
  ├── Units/
  │   ├── FormPrincipal.pas ← Código da unidade (.pas)
  │   └── FormPrincipal.lfm ← Layout visual do formulário (Lazarus Form - texto UTF-8)
  └── resource.rc / *.res   ← Recursos compilados

[Pacotes Modulares / Reutilizáveis]
  ├── MeuPacote.lpk         ← Manifesto do pacote Lazarus (XML)
  └── MeuPacote.compiled    ← Cache de compilação gerado pelo lazbuild (NUNCA versionar)
```

### Anatomia dos Arquivos

| Arquivo | Papel e Estrutura | Versionar no Git? |
|---------|-------------------|-------------------|
| `*.lpi` | **Lazarus Project Information** — XML contendo `<CONFIG><ProjectOptions>` e `<CompilerOptions>`. Define search paths, build modes, unidades do projeto e required packages. | ✅ **SIM** |
| `*.lpr` | **Lazarus Program Source** — Código Pascal principal. Inicializa aplicação, widgetset (`Interfaces`) e cria formulários. | ✅ **SIM** |
| `*.lpk` | **Lazarus Package** — XML de pacote modular (equivalente ao `.dpk` do Delphi). Lista units expostas, search paths e dependências de outros pacotes. | ✅ **SIM** |
| `*.lfm` | **Lazarus Form** — Layout do designer visual (equivalente ao `.dfm` do Delphi). Salvo em formato texto UTF-8 por padrão. | ✅ **SIM** |
| `*.pas` / `*.pp` | Código-fonte das unidades em Object Pascal. | ✅ **SIM** |
| `*.inc` | Arquivos de inclusão Pascal (`{$I ...}`). | ✅ **SIM** |
| `*.lps` | **Lazarus Project Session** — Estado efêmero da IDE (abas abertas, cursores, breakpoints). Varia por desenvolvedor. | ❌ **NUNCA** |
| `*.compiled` | Arquivo de timestamp/estado gerado pelo `lazbuild` após compilar um pacote. | ❌ **NUNCA** |
| `lib/` | Diretório padrão de saída de unidades compiladas (`*.ppu`, `*.o`). | ❌ **NUNCA** |
| `backup/` | Backups automáticos gerados pela IDE antes de salvar. | ❌ **NUNCA** |

---

## 2. Estrutura do `.lpi` e Modos de Compilação (`BuildModes`)

O `.lpi` armazena as opções do compilador e os modos de build:

```xml
<?xml version="1.0" encoding="UTF-8"?>
<CONFIG>
  <ProjectOptions>
    <Version Value="12"/>
    <General>
      <SessionStorage Value="InProjectDir"/>
      <Title Value="MeuApp"/>
      <Scaled Value="True"/>
      <ResourceType Value="res"/>
      <UseXPManifest Value="True"/>
    </General>
    <BuildModes>
      <Item Name="Debug" Default="True"/>
      <Item Name="Release"/>
    </BuildModes>
    <Units>
      <Unit>
        <Filename Value="MeuApp.lpr"/>
        <IsPartOfProject Value="True"/>
      </Unit>
      <Unit>
        <Filename Value="Source/Views/FrmPrincipal.pas"/>
        <IsPartOfProject Value="True"/>
        <ComponentName Value="FrmPrincipal"/>
        <HasResources Value="True"/>
        <ResourceBaseClass Value="Form"/>
      </Unit>
    </Units>
  </ProjectOptions>
  <CompilerOptions>
    <Version Value="11"/>
    <Target>
      <Filename Value="../../Deploy/$(TargetCPU)-$(TargetOS)/MeuApp"/>
    </Target>
    <SearchPaths>
      <IncludeFiles Value="$(ProjOutDir)"/>
      <OtherUnitFiles Value="Source;Source/Views"/>
      <UnitOutputDirectory Value="../../Builds/$(TargetCPU)-$(TargetOS)"/>
    </SearchPaths>
    <RequiredPackages>
      <Item>
        <PackageName Value="LCL"/>
      </Item>
    </RequiredPackages>
  </CompilerOptions>
</CONFIG>
```

### Matriz de Flags: Debug vs. Release

| Aspecto | Debug | Release | Flag FPC Equivalente |
|---------|-------|---------|----------------------|
| **Otimizações** | Nenhuma | Nível 2 ou 3 (`-O2` / `-O3`) | `-O-` vs `-O3` |
| **Símbolos de Debug** | DWARF2 / DWARF3 (`dsDwarf2Set`) | Nenhum (`-Xs` Strip Symbols) | `-gw2` vs `-Xs` |
| **Line Numbers no Backtrace** | Habilitado (`-gl`) | Desabilitado | `-gl` |
| **Memory Leak Detection (Heaptrc)** | Habilitado (`-gh`) | Desabilitado | `-gh` |
| **Range Checking** | Habilitado | Desabilitado | `-Cr` |
| **Overflow Checking** | Habilitado | Desabilitado | `-Co` |
| **I/O Checking** | Habilitado | Desabilitado | `-Ci` |
| **Stack Checking** | Habilitado | Desabilitado | `-Ct` |
| **Assertions** | Habilitadas | Desabilitadas | `-Sa` |
| **Smart Linking** | Opcional | Habilitado (`-XX`) | `-XX` |

### Diagnóstico com Heaptrc (`-gh`)

O Free Pascal possui o detector de vazamentos de memória **Heaptrc** integrado nativamente ao compilador:

1. **Ativação**: Compile com `-gh` ou marque `Debugging > Use Heaptrc unit` no `.lpi`.
2. **Saída em Arquivo em Testes / CI/CD**: Por padrão, no encerramento da aplicação o Heaptrc exibe um modal ou escreve em `stdout`. Para capturar o resultado em arquivo de log durante testes automatizados:
   ```pascal
   // No início do .lpr ou runner de testes:
   {$IFDEF DEBUG}
   if (ParamStr(1) = '--ci') or (ParamStr(1) = '-exit:Continue') then
     SetHeapTraceOutput('heaptrace.log');
   {$ENDIF}
   ```
3. **Interpretação**: Se houver blocos não desalocados, o Heaptrc imprime a contagem exata e a call stack completa com nome de arquivo e linha da alocação (`-gl` mandatório).

---

## 3. Build por Linha de Comando: `lazbuild` e `fpc`

Em pipelines de CI/CD, esteiras de testes e automações sob PowerShell, a ferramenta canônica para construir projetos e pacotes é o **`lazbuild`**.

### Pré-Requisito Mandatório: O Diretório de Binários do FPC no `PATH`

O `lazbuild` não inclui seu próprio compilador; ele invoca o executável `fpc.exe`. Para que o `lazbuild` localize o compilador, o diretório do target CPU-OS do FPC **deve** constar na variável de ambiente `PATH` da sessão:

> Placeholders usados nos exemplos: `<LAZARUS_ROOT>` = raiz de instalação do Lazarus e `<VERSAO_FPC>` = versão do FPC embarcada (ex.: `3.2.2`). Substitua pelos valores reais da sua máquina.

```powershell
$env:PATH = "<LAZARUS_ROOT>\fpc\<VERSAO_FPC>\bin\x86_64-win64;" + $env:PATH
```

### O Padrão One-Liner Efêmero (Isolado e Headless)

Para evitar poluição de variáveis no shell hospedeiro e isolar a execução:

```powershell
# Compilar Package modular (.lpk)
cmd.exe /c "set PATH=<LAZARUS_ROOT>\fpc\<VERSAO_FPC>\bin\x86_64-win64;%PATH% && lazbuild --build-all --build-mode=Debug Source\Core\MeuPacote.lpk"

# Compilar Projeto Principal (.lpi)
cmd.exe /c "set PATH=<LAZARUS_ROOT>\fpc\<VERSAO_FPC>\bin\x86_64-win64;%PATH% && lazbuild --build-all --build-mode=Release Source\App\MeuProjeto.lpi"
```

### Parâmetros Críticos do `lazbuild`

| Parâmetro | Função | Uso Recomendado |
|-----------|--------|-----------------|
| `-B`, `--build-all` | Força a recompilação de todos os arquivos do projeto/pacote. | Sempre usar em CI/CD. |
| `-r`, `--recursive` | Aplica o rebuild recursivo a todas as dependências (`.lpk`). | Usar quando packages mudaram. |
| `-q`, `--quiet` | Reduz a verbosidade. Se passado 2 vezes (`-q -q`), silencia warnings e hints. | Em CI para logs limpos. |
| `--bm=<Modo>`, `--build-mode=<Modo>` | Especifica o Build Mode declarado no `.lpi` (`Debug`, `Release`). | Mandatório para builds direcionados. |
| `--pcp=<dir>`, `--primary-config-path=<dir>` | Define o diretório de configurações da IDE. O padrão grava em `%APPDATA%\lazarus`. | **Essencial em CI**: isole a config com `--pcp=.lazconfig`. |
| `--no-write-project` | Não regrava o arquivo `.lpi` após o build (evita alterações sujas de build number no Git). | **Obrigatório em CI**. |
| `--ws=<widgetset>` | Sobrescreve o widgetset visual (`win32`, `win64`, `gtk2`, `qt5`, `cocoa`). | Cross-compilação ou testes de backend. |
| `--add-package-link=<lpk>` | Registra o pacote no registro global de pacotes do Lazarus sem compilar imediatamente. | Preparação de ambiente. |

### Compilação Direta com `fpc` (Ultra-rápida para Test Runners)

Para aplicações de console ou runners de testes de unidade que não dependem da LCL visual, compilar diretamente com o `fpc.exe` elimina o overhead do `lazbuild`:

```powershell
& "<LAZARUS_ROOT>\fpc\<VERSAO_FPC>\bin\x86_64-win64\fpc.exe" `
    -Mobjfpc -Scghi -O- -gw2 -gl `
    -Fi"Builds" `
    -Fu"Source\Core" `
    -Fu"Source\Utils" `
    -Fu"Tests\Units" `
    -FE"Builds" `
    -o"Builds\TestRunner.exe" `
    "Tests\TestRunner.lpr"
```

---

## 4. Arquitetura Modular de Pacotes (`.lpk`) e Resolução de DAG

O sistema de pacotes do Lazarus (`.lpk`) organiza código compartilhado em bibliotecas modulares reutilizáveis.

### Regras de Ouro da DAG (Directed Acyclic Graph)

1. **Pacote Core no Topo da DAG**:
   - `Core.lpk` **nunca** depende de pacotes de infraestrutura, ORM, LCL visual ou utilitários externos.
   - Módulos de domínio e infraestrutura (ex: `ORM`, `Breeze`, `LCL`, `Toolkit`) apontam para `Core`.
2. **Ordem Estrita de Compilação**:
   - A compilação em lote deve respeitar rigorosamente a ordem topológica:
     `Core` ➔ `ORM` ➔ `Breeze` ➔ `LCL` ➔ `Toolkit` ➔ `Aplicações / Testes`.
3. **RTL e FCL Não São `.lpk`**:
   - A RTL (Run-Time Library) e a FCL (Free Component Library) são embutidas no compilador Free Pascal.
   - **NUNCA** adicione `RTL` ou `FCL` na seção `<RequiredPkgs>` de um `.lpk`.
4. **Resolução de `LazarusPackageIntf`**:
   - Pacotes de DesignTime ou pacotes que registram componentes necessitam da unit `LazarusPackageIntf`.
   - Adicione ao `<OtherUnitFiles>` do pacote o caminho:
     `$(LazarusDir)\packager\units\$(TargetCPU)-$(TargetOS)`.

---

## 5. Encoding: Lazarus usa UTF-8 Nativo, NUNCA ANSI-1252

> [!CAUTION]
> **Diferença Crítica com Delphi Legado**: Enquanto projetos legados Delphi utilizam ANSI (Windows-1252), o Lazarus e a LCL operam nativamente em **UTF-8**. Tratar arquivos de código Lazarus como ANSI-1252 destrói acentos e quebra compilações.

### Diretrizes de Codificação

1. **Padronização**: Todos os arquivos `.pas`, `.pp`, `.lpr`, `.lfm`, `.lpk`, `.lpi`, `.inc` devem ser salvos em **UTF-8**.
2. **BOM (Byte Order Mark)**:
   - No Windows, o padrão clássico do editor Lazarus é salvar arquivos UTF-8 com BOM (`0xEF 0xBB 0xBF`).
   - O compilador FPC aceita tanto UTF-8 com BOM quanto sem BOM. Porém, **nunca** salve arquivos em ANSI-1252.
3. **Prevenção de Mojibake**:
   - Se uma ferramenta externa lê um arquivo Lazarus UTF-8 e o salva como ANSI/Windows-1252, caracteres como `ç`, `ã`, `é` viram caracteres corrompidos (`U+FFFD` ou `?`).
   - Strings na LCL (ex: `Label1.Caption`, `Button1.Caption`) esperam strings formatadas em UTF-8. Passar strings ANSI causa exibição corrompida na interface visual.

---

## 6. Modos de Linguagem do FPC: `{$mode objfpc}` vs `{$mode delphi}`

O Free Pascal suporta múltiplos dialetos através da diretiva `{$mode}`.

### Comparativo: `objfpc` vs `delphi`

| Recurso | Modo `{$mode objfpc}` (Padrão Lazarus) | Modo `{$mode delphi}` |
|---------|----------------------------------------|-----------------------|
| **Ponteiros de Métodos e Eventos** | **Exige operador `@`**: `Btn.OnClick := @MeuHandler;` | Omissão de `@`: `Btn.OnClick := MeuHandler;` |
| **Sintaxe de Generics** | Exige `generic` e `specialize`: <br>`type generic TBox<T> = class ... end;`<br>`var B: specialize TBox<Integer>;` | Estilo Delphi clássico: <br>`type TBox<T> = class ... end;`<br>`var B: TBox<Integer>;` |
| **`TArray<T>`** | Não suportado nativamente sem modoswitch; prefira `array of T` ou `TList`. | Suportado nativamente. |
| **Class Helpers** | Requer `{$modeswitch typehelpers}` ou `{$modeswitch advancedrecords}`. | Habilitado nativamente. |
| **Strings Longas** | Depende da diretiva `{$H+}`. | `string` = `AnsiString` por padrão (`{$H+}`). |

### A Diretiva `{$H+}` (Obrigatória em Units)

Por padrão herdado do Turbo Pascal, o tipo `string` sem diretivas específicas pode ser tratado como `ShortString` (tamanho fixo de 255 bytes).
- **Regra**: Todo início de arquivo Pascal deve declarar:
  ```pascal
  {$mode objfpc}{$H+}
  // ou
  {$mode delphi}{$H+}
  ```
- Com `{$H+}` (ou switch `-Sh`), `string` passa a ser `AnsiString` (gerenciada, alocada dinamicamente e com contagem de referência).

### Interfaces: COM vs. CORBA

O FPC permite definir o modelo de ciclo de vida das interfaces:
1. **Interfaces COM (`-SIcom` ou `{$interfaces com}`)**: Padrão do Delphi. Herdam de `IUnknown` e realizam ARC (Automatic Reference Counting) via `_AddRef` e `_Release`.
2. **Interfaces CORBA (`-SIcorba` ou `{$interfaces corba}`)**: Não possuem contagem de referência nem dependem de `IUnknown` ou GUIDs. Ideais para desacoplamento puro em DDD onde o ciclo de vida dos objetos é controlado explicitamente por contêineres ou escopos, sem overhead de ARC.

---

## 7. Diferenças Críticas entre LCL e VCL

A LCL (Lazarus Component Library) compartilha grande parte da API com a VCL, mas possui fundamentos arquiteturais distintos:

### 1. A Regra Sagrada da Unit `Interfaces`

Em **qualquer** projeto GUI/LCL, a unit `Interfaces` **DEVE ser a primeira unit** declarada na cláusula `uses` do arquivo principal `.lpr`:

```pascal
program MeuApp;

{$mode objfpc}{$H+}

uses
  {$IFDEF UNIX}
  cthreads, // No Linux/macOS, cthreads DEVE vir antes de tudo!
  {$ENDIF}
  Interfaces, // OBRIGATÓRIO: primeira unit para inicializar o Widgetset da LCL
  Forms,
  FrmPrincipal in 'Views/FrmPrincipal.pas' {FrmPrincipal};
```

> [!WARNING]
> Se `Interfaces` for omitida ou posicionada após unidades que inicializam componentes gráficos no `initialization`, o binário compilará com sucesso, mas abortará imediatamente em runtime com o erro:
> `TGApplication: No widgetset found`.

### 2. Mensagens do Sistema Operacional (`LM_*` vs `WM_*`)

- Na VCL (Windows puro), utilizam-se mensagens Win32 (`message WM_USER + ...`).
- Na LCL (multiplataforma), utilize as mensagens abstratas da LCL presentes na unit **`LMessages`** (ex: `LM_USER`, `LM_CLICK`).
- Evite invocar funções diretas da Windows API (`SendMessage`, `PostMessage`); utilize a unit `LCLIntf` (ex: `LCLIntf.PostMessage`) para manter portabilidade entre Windows, Linux e macOS.

### 3. Sistema de Layout e Âncoras (`Anchors`)

Na LCL, o sistema de ancoragem é mais avançado que na VCL:
- Além de `akLeft`, `akTop`, `akRight`, `akBottom`, a LCL provê **`AnchorSide`**, permitindo ancorar o lado de um componente ao lado de outro controle arbitrário (evitando cálculos manuais de coordenadas).

---

## 8. APIs e Units Ausentes ou Diferentes (FPC vs Delphi)

Ao portar código ou desenvolver para FPC, utilize as bibliotecas corretas:

| Recurso / API Delphi | Equivalente no Free Pascal / Lazarus | Observações |
|----------------------|---------------------------------------|-------------|
| `TJSONParser` / `TJSONObject` | `fpjson` + `jsonparser` | No FPC, `TJSONObject` vive em `fpjson`, mas `TJSONParser` fica na unit separada `jsonparser`. |
| `jtInteger` | `jtNumber` | Em `fpjson`, números inteiros e flutuantes são unificados em `jtNumber`. |
| `CopyFile()` | `FileUtil.CopyFile()` ou `TFileStream` | Não existe função global `CopyFile` no RTL básico do FPC. Use `FileUtil` (LazUtils) ou stream. |
| `EncodeDateTime()` | `DateUtils.EncodeDateTime()` | Requer adicionar explicitamente `DateUtils` ao `uses`. |
| `Min()`, `Max()` | Unit `Math` | No Delphi antigo ficavam no `SysUtils`; no FPC estão estritamente em `Math`. |
| `TCustomAttribute` | RTTI limitada no FPC | FPC 3.2+ suporta `{$modeswitch customattributes}`, mas não possui a RTTI estendida do Delphi XE. Evite meta-programação pesada. |
| Hashes (`md5`, `sha1`, `sha256`) | `md5`, `sha1` (FCL) ou `DCPcrypt` | `md5` e `sha1` estão no FCL. Para SHA-256/512, use biblioteca dedicada (ex: DCPcrypt ou implementação interna). |
| `TDictionary<K, V>` | `fgl` (`TFPGMap`) ou `Generics.Collections` | Em FPC 3.2+, a unit `Generics.Collections` está disponível em `{$mode delphi}`. Em `{$mode objfpc}`, use `fgl`. |
| Palavras Reservadas | `To`, `Index`, `Name` | Cuidado com campos de records nomeados `To` (ex: em e-mails); use `ADestTo` ou `DestTo` para não conflitar com a palavra reservada do loop `for`. |

---

## 9. Sincronização de Units, Forms e Pacotes (A Tríade Lazarus)

Para manter o Project Manager e o compilador perfeitamente alinhados:

### 1. Adição de Unidade Pura (sem interface gráfica)

- Crie o arquivo `.pas` no diretório correspondente.
- Registre a unit no `.lpi` sob `<Units>`:
  ```xml
  <Unit>
    <Filename Value="Source/Services/MeuServico.pas"/>
    <IsPartOfProject Value="True"/>
  </Unit>
  ```
- Se a unit fizer parte de um pacote `.lpk`, registre-a sob `<Files>` no `.lpk`:
  ```xml
  <Item>
    <Filename Value="Source/Services/MeuServico.pas"/>
    <UnitName Value="MeuServico"/>
  </Item>
  ```

### 2. Adição de Formulário LCL (`.pas` + `.lfm`)

- O arquivo `.pas` deve conter a diretiva de recurso visual:
  ```pascal
  implementation

  {$R *.lfm}
  ```
- Registre no `.lpi` com os metadados de componente:
  ```xml
  <Unit>
    <Filename Value="Source/Views/FrmMinhaTela.pas"/>
    <IsPartOfProject Value="True"/>
    <ComponentName Value="FrmMinhaTela"/>
    <HasResources Value="True"/>
    <ResourceBaseClass Value="Form"/>
  </Unit>
  ```
- **Invariante dos Eventos `published`**: Todos os manipuladores de eventos vinculados no `.lfm` (ex: `OnClick = BtnSalvarClick`) **DEVEM** ser declarados na seção `published` da classe do form. Mover métodos vinculados para `public` ou `private` causa erro de `Method not found` ao carregar o formulário.

---

## 10. Estratégia de Testes Automatizados para CI/CD

Para garantir pipelines de integração contínua determinísticos:

### Console Test Runner Leve e Não-Bloqueante

Evite test runners com interfaces visuais ou comandos bloqueantes (`ReadLn`):

```pascal
program TestRunner;

{$mode objfpc}{$H+}

uses
  SysUtils,
  Test.Core,
  Test.ORM;

begin
  WriteLn('=== Executando Suite de Testes ===');
  try
    Test.Core.RunTests;
    Test.ORM.RunTests;
    WriteLn('Todos os testes passaram com sucesso!');
    Halt(0); // Exit code 0 para sucesso no CI
  except
    on E: Exception do
    begin
      WriteLn(ErrOutput, 'FALHA NOS TESTES: ' + E.Message);
      Halt(1); // Exit code diferente de zero sinaliza quebra no pipeline
    end;
  end;
end.
```

---

## 11. Troubleshooting: Diagnósticos Rápidos de Erros Comuns

### 1. `Fatal: Can't find unit <UnitName> used by <Caller>`
- **Causa**: Search path não configurado no `.lpi` ou `.lpk`.
- **Solução**: Verifique `<OtherUnitFiles>` no `.lpi`/`.lpk`. Lembre-se de que os caminhos são relativos à pasta onde o arquivo `.lpi`/`.lpk` reside.

### 2. `Error: Incompatible types: got "<address of procedure...>" expected "<procedure variable type>"`
- **Causa**: Omissão do operador `@` em `{$mode objfpc}`.
- **Solução**: Em `{$mode objfpc}`, atribuições de métodos exigem `@` (ex: `OnClick := @MeuClique;`).

### 3. `Error: Identifier not found: specialize`
- **Causa**: Uso de generics sem `{$mode objfpc}` ou fora do contexto de instanciação.
- **Solução**: Use `specialize TMinhaClasse<T>` ou migre a unit para `{$mode delphi}` onde `specialize` é omitido.

### 4. `TGApplication: No widgetset found`
- **Causa**: Aplicação visual LCL sem a unit `Interfaces` no `.lpr`.
- **Solução**: Coloque `Interfaces` como primeiríssima unit no `uses` do `.lpr`.

### 5. `lazbuild: Can't find compiler: fpc.exe`
- **Causa**: Binários do FPC não estão na variável de ambiente `PATH`.
- **Solução**: Adicione `<LazarusDir>\fpc\<versao>\bin\<target>` ao `PATH` antes de chamar o `lazbuild`.

### 6. `EAccessViolation` aleatória na finalização de objetos que implementam Interface
- **Causa**: Variável declarada com classe concreta herdando de `TInterfacedObject`, chamando `Objeto.Free` manualmente enquanto há referências de interface ativas ou após contagem de referência (`_AddRef`/`_Release`).
- **Solução**: Em testes, injeção de dependência e composition roots, sempre declare a variável com o tipo da **interface** (`var Repo: ITransactionRepository;`), instancie a classe e libere atribuindo `Repo := nil;`. Nunca chame `.Free` diretamente em instâncias gerenciadas por interface refcounted.

### 7. `INSERT: columns/values count mismatch` em Queries SQL com strings formatadas
- **Causa**: Parsers SQL ingênuos baseados em `Pos(')', S)` que se perdem ao encontrar parênteses literais dentro de strings (como telefones `'(11) 98888-2222'`).
- **Solução**: Nunca injetar parênteses literais em scripts SQL de seed ou queries diretas; formate sem parênteses (ex: `'11 98888-2222'`) ou utilize parâmetros estruturados / serialização direta por entidade.

---

## 12. Checklist Operacional de Manutenção

Antes de submeter qualquer modificação em repositório Lazarus / Free Pascal:

- [ ] `.lpi` e `.lpr` continuam sincronizados quanto à lista de units.
- [ ] Novos componentes de pacote foram registrados no arquivo `.lpk` correspondente.
- [ ] Diretórios de saída configurados de forma relativa (`Builds/`, `Deploy/`), sem paths absolutos de máquina local.
- [ ] A codificação de todos os fontes alterados está estritamente em **UTF-8** (sem conversão acidental para ANSI).
- [ ] Em projetos visuais, `Interfaces` é a primeira unit do `.lpr`.
- [ ] Build efêmero executado via `lazbuild` ou `fpc` com retorno `errorlevel 0`.
- [ ] Heaptrc habilitado no modo Debug e encerrando com **0 memory leaks**.
- [ ] Arquivos de sessão do usuário (`*.lps`) e de compilação (`*.compiled`, `*.ppu`, `*.o`) não foram commitados.

---

## 13. Template de `.gitignore` para Projetos Lazarus

```gitignore
# Arquivos de sessao e configuracoes de usuario da IDE
*.lps
*.lps.bak

# Backups automaticos gerados pelo Lazarus
backup/
*.bak
*.~*

# Unidades compiladas e objetos intermediarios do FPC
*.ppu
*.o
*.a
*.s
*.or
*.rst
lib/

# Arquivos de estado e cache do lazbuild
*.compiled
fpc-res.res
link.res

# Simbolos de debug externos
*.dbg
*.map

# Binarios gerados
*.exe
*.dll
*.so
*.dylib
*.bin

# Pastas de saida de build do projeto
Builds/
Deploy/
```

---

## 14. Linguagem sem LSP: diagnóstico por compilador (V2) e `pasls` no editor

**[FATO] O opencode V2 não roda language servers.** Doc oficial: *"V2 accepts and preserves `lsp`
configuration, but it does not run language servers, expose LSP tools, or produce LSP diagnostics."*
Ou seja: o `lsp` de `opencode.json`/`opencode.local.json` é **inerte** no V2 — não há hover,
go-to-def nem diagnóstico de LSP chegando ao agente.

### O substituto no agente: o compilador

O diagnóstico passa a vir de `lazbuild`/`fpc` (§3), que devolvem **arquivo(linha,coluna) + mensagem**:

```powershell
# projeto (.lpi) — rebuild completo no modo Debug
& "<LAZARUS_ROOT>\lazbuild.exe" -B --build-mode=Debug C:\caminho\Projeto.lpi 2>&1 `
  | Select-String -Pattern '\.(pas|pp|lpr|p?p)\([0-9]+|Fatal:|Error:|Warning:'

# pacote (.lpk)
& "<LAZARUS_ROOT>\lazbuild.exe" -B C:\caminho\Pacote.lpk

# unit isolada / test runner de console (sem LCL) — bem mais rápido para diagnóstico
& "<LAZARUS_ROOT>\fpc\3.2.2\bin\x86_64-win64\fpc.exe" -Mobjfpc -Scghi -FuSource/Core -FuORM -FEbuild Source/Runner.lpr
```

- O FPC reporta no formato `arquivo.pas(linha,coluna) Error: mensagem` — dá para o agente ler e
  corrigir sem LSP. Use `-B` para forçar rebuild (cache pode mascarar erro).
- GUI/LCL exige widgetset disponível: para diagnóstico rápido, prefira compilar o **runner de
  console** (§10) em vez do binário visual.

### Se você quer hover/go-to-def (no editor, não no agente)

Isso não é papel do opencode: use o editor. O `pasls` (`<LAZARUS_ROOT>\Tools\bin\pasls.exe`) funciona no
**Antigravity IDE** / VS Code:

- variáveis que o `pasls` espera: `PP`, `FPCDIR`, `LAZARUSDIR` (e `FPCTARGET`/`FPCTARGETCPU`);
- `.pasls.json` na raiz do projeto continua válido para opções de compilação:

```json
{
  "fpcPath": "<LAZARUS_ROOT>/fpc/3.2.2/bin/x86_64-win64/fpc.exe",
  "lazarusPath": "<LAZARUS_ROOT>",
  "compilerOptions": ["-Mobjfpc", "-Scghi", "-FuSource/Core"]
}
```

- **Nunca** habilite `DelphiLSP` sobre `.pas` de Lazarus: ele não entende `{$mode objfpc}`,
  `specialize` nem o operador `@`, e gera centenas de erros falsos.

> `configure-lsp.ps1` e `opencode.local.json` são **V1-only** (o V2 ignora o arquivo): mantidos para o
> fluxo V1; no V2 o caminho é o compilador acima.

---

## 15. Arquitetura de Aplicações Web/Backend em Free Pascal (VSA & fcl-web)

### 15.1. Topologia Vertical Slice Architecture (VSA)
Para aplicações modernas e modulares em Free Pascal, organizar cada contexto de negócio em fatias verticais autossuficientes sob `Source/Modules/<NomeDoModulo>/`:

```text
Source/
├── Shared/                      ← Candidatos à biblioteca compartilhada / biblioteca corporativa compartilhada (Money, Html, Toast, Dialogs genéricos)
├── Core/                        ← Núcleo estrutural da aplicação (Layout/PageLayout, Persistence/Context central, Views globais Breeze *.brz)
└── Modules/
    └── <NomeDoModulo>/          ← Contexto de negócio (ex: Customers, Financial)
        ├── Domain/
        │   ├── Entities/        ← Entidades puras e constantes de schema/tabela (*.Consts.pas)
        │   └── ValueObjects/    ← DTOs imutáveis, records e formulários
        ├── Infra/
        │   └── Persistence/     ← Adaptadores de repositório e queries de banco
        └── Features/<Feature>/  ← Cada feature isolada
            ├── <Feature>.Handler.pas   ← Regras puras e renderização HTML/widgets (sem TRequest)
            └── <Feature>.Endpoint.pas  ← Binding HTTP, extração de parâmetros e rotas
```

- **Units Pontuadas no FPC**: Ao declarar `unit Shared.PageLayout;`, o nome do arquivo físico no disco deve conter o identificador pontuado completo (`Shared.PageLayout.pas`).
- **Desacoplamento de HTTP**: O Handler nunca deve depender de `TRequest` ou `TResponse`. Toda extração de query/form e emissão de cabeçalhos deve residir no Endpoint.

### 15.2. Reatividade com `fcl-web` e HTMX
- **Detecção Segura de Requisições HTMX**: No Free Pascal `fcl-web`, `GetNextHeaderLine` não é acessível publicamente. Use sempre:
  ```pascal
  IsHtmx := (ARequest.GetCustomHeader('HX-Request') <> '') or
            (ARequest.CustomHeaders.Values['HX-Request'] <> '');
  ```
- **Fechamento de Modais Reativos**: Ao salvar dados com sucesso via requisição HTMX no modal, responda com cabeçalho `HX-Refresh: true` para que a listagem principal seja atualizada instantaneamente sem código JavaScript no cliente:
  ```pascal
  AResponse.SetCustomHeader('HX-Refresh', 'true');
  AResponse.Code := 200;
  ```

### 15.3. Governança em Repositórios Desacoplados (Single Source of Truth)
- Quando uma aplicação de demonstração ou subprojeto é desacoplada em repositório Git autônomo (ex: `Demos/<Nome>/`):
  - O `CHECKPOINT.md` da biblioteca/repositório pai deve atuar estritamente como **ponteiro** (`[Demo](caminho/CHECKPOINT.md)`).
  - **Nunca** duplicar nem espelhar métricas de testes, status detalhado de epics ou backlog de produto do subprojeto no `CHECKPOINT.md` do repositório pai.

---

## 16. Referências Oficiais e Manuais

- [Lazarus Documentation/pt](https://wiki.freepascal.org/Lazarus_Documentation/pt) — Portal de documentação oficial em português.
- [Online documentation - Free Pascal](https://www.freepascal.org/docs.html) — Manuais oficiais de linguagem (Ref, Prog, RTL, FCL).
- [lazbuild - Compilador de Linha de Comando](https://wiki.freepascal.org/lazbuild) — Referência completa do utilitário `lazbuild`.
- [Lazarus para Usuários do Delphi](https://wiki.freepascal.org/Lazarus_For_Delphi_Users/pt) — Guia de transição e equivalências LCL/VCL.
- [Main Page Wiki Free Pascal](https://wiki.freepascal.org/Main_Page/pt) — Wiki principal da comunidade.
