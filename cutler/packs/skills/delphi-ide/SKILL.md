---
name: delphi-ide
description: >
  Use when working on Delphi/VCL projects: .dproj configuration, build commands (Debug/Release,
  Win32/Win64), component search paths, .gitignore templates, or fixing encoding corruption
  (ANSI-1252 vs UTF-8). Also use when adding units to a project, diagnosing build failures,
  or porting .dproj between machines. Covers MSBuild, DCC32, IDE artifacts (__history,
  __recovery, .identcache), and the checklist for keeping Project Manager in sync with .dpr.
---

# Referência de Configuração de Projetos Delphi (IDE Alexandria 22.x)

## Visão Geral do `.dproj`

O `.dproj` é um arquivo MSBuild XML que o Delphi usa como projeto. Estrutura:

```
<Project>
  <PropertyGroup>               ← Configurações globais (Guid, versão, plataformas)
  <PropertyGroup Condition="..."> ← Config por (Config × Platform)
  <ItemGroup>                    ← Lista de arquivos (.pas, .dfm), BuildConfigurations
  <ProjectExtensions>            ← Metadados IDE (BorlandProject)
</Project>
```

Cada combinação **Config × Platform** gera um `PropertyGroup` condicional:

| PropertyGroup Condition | Significado |
|------------------------|-------------|
| `'$(Config)'=='Base'` | Pai compartilhado |
| `'$(Config)'=='Debug'` → `Cfg_1` | Configuração Debug |
| `'$(Platform)'=='Win32' and '$(Cfg_1)'=='true'` → `Cfg_1_Win32` | Debug + Win32 |
| `'$(Config)'=='Release'` → `Cfg_2` | Configuração Release |
| `'$(Platform)'=='Win32' and '$(Cfg_2)'=='true'` → `Cfg_2_Win32` | Release + Win32 |

---

## Configurações de Build (Debug / Release)

| Aspecto | Debug (`Cfg_1`) | Release (`Cfg_2`) |
|---------|-----------------|-------------------|
| Define | `DEBUG` | `RELEASE` |
| Otimização | desligada (`<DCC_Optimize>false</DCC_Optimize>`) | ligada (padrão) |
| Debug DCUs | sim | não |
| Stack Frames | sim | não |
| Debug Info no EXE | sim | não |
| Range Checking | sim | não |
| Integer Overflow Check | sim | não |
| Local Debug Symbols | sim | não (`<DCC_LocalDebugSymbols>false</DCC_LocalDebugSymbols>`) |
| Symbol Reference Info | — | 0 (desligado) |

---

## Plataformas (Win32 / Win64)

| Platform | Debug | Release | Status |
|----------|-------|---------|--------|
| **Win32** | ✅ `Cfg_1_Win32` | ✅ `Cfg_2_Win32` | **Ativo** — compila e deploy |
| **Win64** | ❌ `Cfg_1_Win64` não existe | ❌ `Cfg_2_Win64` não existe | **Declarado mas inativo** — `Base_Win64` existe na herança mas sem configuração de build |

`<TargetedPlatforms>1</TargetedPlatforms>` = apenas Win32 habilitado.

Para ativar Win64, a IDE criaria `Cfg_1_Win64` e `Cfg_2_Win64` com `DCC_UsePackage`, `DCC_Namespace`, etc. próprios.

---

## Arquivos do Projeto: o que versionar

### Must-VCS (código fonte do projeto)

| Arquivo | Propósito | Observação |
|---------|-----------|------------|
| `*.dproj` | MSBuild project — flags DCC, search paths, file list, version info | Editável à mão, mas IDE sobrescreve ao mudar opções |
| `*.dpr` | Program source — unit uses list, `Application.Initialize` | |
| `*.pas` | Unit source | |
| `*.dfm` | Form/DataModule binary (texto) | |
| `*.res` / `*.vrc` | Version resource | Regenerado a cada build |
| `*.groupproj` | Project group (agrupa múltiplos `.dproj`) | Opcional |

### Do NOT VCS (gerado automaticamente / por usuário)

| Padrão | Motivo | Excluir em `.gitignore` |
|--------|--------|------------------------|
| `__history/*` | IDE faz backup do `.dproj`, `.dpr`, `.pas` antes de cada salvamento | ✅ `__history/` |
| `__recovery/*` | Arquivos de recuperação de crash da IDE | ✅ `__recovery/` |
| `*.dproj.local` | Config per-user (layout janelas, debugger) | ✅ |
| `*.identcache` | Cache de identificadores — reconstruído pela IDE | ✅ |
| `*.tvsconfig` | Config de task list / to-do view | ✅ |
| `*.local` | Config per-user legada | ✅ |
| `*.dcu` / `*.dcpil` | Units compiladas | ✅ |
| `*.bpi` / `*.lib` / `*.obj` | Bibliotecas/objetos pré-compilados | ✅ |
| `*.exe` / `*.dll` / `*.bpl` | Saída do build | ✅ |
| `*.map` / `*.tds` / `*.drc` | Símbolos de debug | ✅ |
| `deploy/` | Diretório de saída do executável | ✅ |
| `builds/` | Diretório de saída DCU | ✅ |

---

## `.dproj` — Guia de Portabilidade

### Problema: caminhos absolutos de componentes

```
DCC_UnitSearchPath contém:
  <DELPHI_COMPONENTS>\ACBR\Lib\Delphi\LibD28\Win32
  <DELPHI_COMPONENTS>\Jedi\jcl\jcl\lib\d28\win32
  <DELPHI_COMPONENTS>\Alpha\17\DX11Alexandria
  ...
```

Isso **quebra em outra máquina**. Soluções:

1. **Usar variáveis de ambiente do Delphi**
   - `$(BDS)` = diretório de instalação da IDE
   - `$(BDSLIB)` = `$(BDS)\lib`
   - `$(BDSUSERDIR)` = `%USERPROFILE%\Documents\Embarcadero\Studio\22.0`

2. **Manter componentes no repositório** em `Libraries\` e usar caminhos relativos
   ```
   ..\Libraries\Jedi\jcl\lib\d28\win32
   ..\Libraries\Alpha\17\DX11Alexandria
   ```

3. **Output relativo** (já configurado neste projeto)
   ```xml
   <DCC_ExeOutput>..\Deploy\$(Platform)\$(Config)</DCC_ExeOutput>
   <DCC_DcuOutput>..\Builds\$(Platform)\$(Config)</DCC_DcuOutput>
   <DCC_DcpOutput>..\Builds\$(Platform)\$(Config)</DCC_DcpOutput>
   <DCC_BplOutput>..\Deploy\$(Platform)\$(Config)</DCC_BplOutput>
   ```

### Editando o `.dproj` manualmente

- É XML MSBuild válido — pode editar com qualquer editor
- A IDE **preserva** o conteúdo de `<ProjectExtensions>` ao salvar
- A IDE **reescreve** `<PropertyGroup>` e `<ItemGroup>` ao mudar opções do projeto

### Lista de arquivos (`DCCReference`)

O `<ItemGroup>` com `<DCCReference>` é a **única fonte da verdade** para o Project Manager.
Adicionar uma unit no `uses` do `.dpr` **não** a faz aparecer no Project Manager — é preciso
adicionar o `<DCCReference>` no `.dproj`. O sincronismo é **bidirecional**: toda reorganização,
remoção ou movimentação de unit no `uses` do `.dpr` deve ser espelhada no `<DCCReference>` do
`.dproj` (e vice-versa), senão Project Manager e lista do compilador divergem.

---

## Build por Linha de Comando (Padrão One-Liner com Subshell Transitória)

Em esteiras de automação, CI/CD e ambientes de agentes de IA rodando sob PowerShell, **evite criar scripts `.cmd`/`.bat` intermediários no repositório** (ex: `build.cmd`, `compile.bat`). Scripts transitórios em disco introduzem risco de quebra de line endings (`LF` vs `CRLF` do `cmd.exe`), poluição do repositório e atrito de permissões.

### O Padrão One-Liner Efêmero
A execução canônica utiliza uma subshell transitória encadeada via operador `&&`:

```powershell
cmd.exe /c ""<DELPHI_BIN>\rsvars.bat" && msbuild /t:Build /p:Config=Debug /p:Platform=Win32 MeuProjeto.dproj"
```

**Mecânica Interna**:
1. **Subshell efêmera**: O `cmd.exe /c` inicia um processo temporário em memória, isolado do shell hospedeiro (PowerShell/Bash).
2. **Carregamento estrito de variáveis**: O `rsvars.bat` popula `%BDS%`, `%PATH%` e variáveis de framework exclusivamente no escopo daquele processo filho.
3. **Short-circuit de segurança (`&&`)**: O MSBuild só é disparado se as variáveis do compilador forem carregadas com sucesso (`errorlevel 0`).
4. **Resolução de Targets CodeGear**: O MSBuild localiza `<Import Project="$(BDS)\Bin\CodeGear.Delphi.Targets"/>` e invoca `dcc32.exe` e `cgrc.exe` de forma 100% headless.
5. **Autocleanup**: Ao finalizar o build, o processo CMD encerra e a memória é descartada, sem deixar arquivos temporários no sistema de arquivos.

### Variações de Build

```powershell
# Debug
cmd.exe /c ""<DELPHI_BIN>\rsvars.bat" && msbuild /t:Build /p:Config=Debug /p:Platform=Win32 MeuProjeto.dproj"

# Release
cmd.exe /c ""<DELPHI_BIN>\rsvars.bat" && msbuild /t:Build /p:Config=Release /p:Platform=Win32 MeuProjeto.dproj"

# Solução Completa (GroupProj com múltiplos projetos)
cmd.exe /c ""<DELPHI_BIN>\rsvars.bat" && msbuild /t:Build /p:Config=Debug /p:Platform=Win32 MinhaSolucao.groupproj"
```

### Runtime package vs link estático

Regra rápida:

- se o exe precisa usar uma `.bpl`, o pacote deve ser compilado e copiado para o diretório do exe
- se o exe usa `Search Path` apontando para os `.dcu` da lib, o comportamento pode virar link estático e recompilar o código dentro do exe
- em projetos de biblioteca, o ideal é separar outputs por `builds/` e `deploy/` e usar runtime package com `.bpl`

Checklist:

- [ ] Compilar a .bpl da biblioteca antes do app
- [ ] Garantir que `.dcp` / `.dcu` estejam em `Builds\$(Platform)\$(Config)`
- [ ] Garantir que `.bpl` e dependências estejam em `Deploy\$(Platform)\$(Config)`
- [ ] Usar `DCC_UsePackage` e/ou `-LU` com o pacote compilado quando a aplicação consome a lib em runtime
- [ ] Não apontar `Search Path` para o `Source` da lib em produção se a intenção for runtime package

---

## Troubleshooting de Compilação

### Erros comuns e diagnóstico rápido

#### 1. `E2003 Undeclared identifier`

Causas mais comuns:

- unit não no `uses`
- unit não incluída no `.dproj`
- `Search Path` incorreto
- unit adicionada ao projeto but not in `DCCReference`

Diagnóstico:

```powershell
# validar se a unit está no .dproj
Select-String -Path "MeuProjeto.dproj" -Pattern "UnitNome.pas"
```

#### 2. `E2010 Incompatible types`

Causas comuns:

- método da classe chamado sem parênteses
- tipos incompatíveis entre variantes do mesmo dado
- conversão implícita faltando

Diagnóstico:

- verificar assinatura do método
- verificar se a expressão está sendo usada como valor ou como invocação

#### 3. `E2035` / `E2531`

Causas comuns:

- conflitos de nomes com enum/constants
- uso de método genérico sem inferência suficiente
- passagem de método/closure com assinatura incorreta

Diagnóstico:

- qualificar enums e constantes
- verificar `TFunc`, `TProc`, `Generic` e assinatura de delegate

#### 4. Exe aparentemente compilou, mas usa código antigo

Sintoma:

- .exe não reflete as mudanças recentes da biblioteca
- build parece OK mas resultados antigos persistem

Diagnóstico:

- verificar se `.dcu`, `.dcp` e `.bpl` estão em diretórios antigos ou não recompilados
- limpar `builds/` e `deploy/`
- compilar a lib antes do app
- garantir que o app não está linkando contra `.dcu` stale do `Source`

#### 5. `E2004 Identifier redeclared` entre `interface` e `implementation` uses

Causa:
No Delphi (DCC32/DCC64), uma mesma unit **não pode** ser declarada simultaneamente na cláusula `uses` da seção `interface` e na cláusula `uses` da seção `implementation` do mesmo arquivo `.pas`.

Sintoma:
```text
error E2004: Identifier redeclared: '<UnitName>'
```

Diagnóstico & Resolução:
- Se a unit já consta no `interface uses`, remova-a imediatamente do `implementation uses`.
- **Regra de Acoplamento Limpo**: Mantenha no `interface uses` exclusivamente interfaces puras, DTOs e tipos de retorno. Mova todas as classes concretas, adapters e handlers para a seção `implementation uses` para diminuir o tempo de compilação e evitar referências circulares.

---

## Checklist Operacional de Manutenção do Projeto

Antes de concluir qualquer mudança em projeto Delphi, validar:

- [ ] `.dproj` e `.dpr` continuam sincronizados
- [ ] `DCCReference` refletindo as units corretas
- [ ] `Search Path` não aponta para caminhos locais quebrados
- [ ] `builds/` e `deploy/` limpos quando necessário
- [ ] `.bpl` e `.dcp` do pacote estão atualizados
- [ ] `Win32`/`Win64` e `Debug`/`Release` configurados corretamente
- [ ] encoding dos arquivos de fonte continua compatível com Delphi
- [ ] `gitignore` cobre artefatos temporários e output gerado
- [ ] build e teste foram executados após a mudança

---

## `.gitignore` Template para Delphi

```gitignore
# Delphi IDE auto-backups
__history*/
__recovery*/

# Per-user settings
*.dproj.local
*.local
*.identcache
*.tvsconfig

# Compiled units & build output
*.dcu
*.dcpil
*.bpi
*.lib
*.obj
*.exe
*.dll
*.bpl
*.map
*.tds
*.drc

# Build directories (configurable output)
deploy/
builds/
```

---

## Sincronização e Adição de Units, Forms e DataModules (A Tétrade Delphi)

Diferente de linguagens baseadas em globbing de diretório (.NET, Rust, TypeScript), o compilador DCC32 e a IDE Delphi exigem sincronização explícita de metadados em 4 pontas. Criar apenas o arquivo no disco corrompe a árvore do Project Manager e quebra a alternância entre Código e Design (F12).

### 1. Registro de Units Puras (sem tela)
- **No `.dpr`**:
  ```pascal
  uses
    MinhaUnit in 'Source\Dominio\MinhaUnit.pas';
  ```
- **No `.dproj`** (dentro de `<ItemGroup>`):
  ```xml
  <DCCReference Include="Source\Dominio\MinhaUnit.pas"/>
  ```

### 2. Registro de Formulários VCL (`.pas` + `.dfm`)
- **No `.dpr`**: Adicionar obrigatoriamente a anotação de designer com a classe do form entre chaves:
  ```pascal
  uses
    MinhaView in 'Source\Views\MinhaView.pas' {FrmMinhaView: TForm};
  ```
  *(Sem `{FrmMinhaView: TForm}`, a IDE abre o arquivo como texto puro e desabilita o F12)*.
- **No `.dproj`**: Adicionar as tags filhas `<Form>` e `<FormType>`:
  ```xml
  <DCCReference Include="Source\Views\MinhaView.pas">
      <Form>FrmMinhaView</Form>
      <FormType>dfm</FormType>
  </DCCReference>
  ```
  *(Sem essas tags filhas, o arquivo `.dfm` não é aninhado sob o `.pas` na árvore do Project Manager)*.

### 3. Registro de DataModules (`.pas` + `.dfm`)
- **No `.dpr`**:
  ```pascal
  uses
    DmDados in 'Source\DataModules\DmDados.pas' {DmDados: TDataModule};
  ```
- **No `.dproj`**:
  ```xml
  <DCCReference Include="Source\DataModules\DmDados.pas">
      <Form>DmDados</Form>
      <FormType>dfm</FormType>
      <DesignClass>TDataModule</DesignClass>
  </DCCReference>
  ```

### 4. A Invariante da Seção `published` (`.pas` ↔ `.dfm`)
Todo evento declarado em componentes no arquivo `.dfm` (ex: `OnClick = BtnSalvarClick`) **deve** existir na seção `published` da classe no arquivo `.pas` com assinatura compatível (geralmente `procedure(Sender: TObject)`).
- **Violação**: Mover métodos vinculados para as seções `public`, `protected` ou `private` faz a IDE exibir o alerta destrutivo: *"Method X not found. Do you want to remove the reference?"*.

### 5. Formato e Escapes de Text DFM
- Formulários visuais devem ser salvos em formato texto (*Text DFM*).
- **Escapes Não-ASCII**: Ao serializar textos com acentuação ou caracteres especiais em `.dfm`, a IDE Delphi utiliza interpolação de caracteres numéricos (ex: `'Aten'#231#227'o'` ou bytes ANSI Windows-1252). Nunca grave `.dfm` em UTF-8 com BOM, pois isso causa erro `Invalid character in stream` no carregamento em tempo de design.

### 6. Princípio Transversal para IAs: "Totalidade Declarativa"
Em sistemas orientados a manifestos rígidos como Delphi:
1. **Nunca crie ou renomeie apenas o arquivo no disco**. A ação deve ser atômica: arquivo (`.pas`/`.dfm`) + entrypoint (`.dpr`) + manifesto (`.dproj`).
2. **Preserve os GUIDs de projeto** (`<ProjectGuid>`). O MSBuild e o Project Group (`.groupproj`) utilizam esse GUID para resolução de dependências e ordem de compilação.
3. **Headless Build Invariance**: Se um `.dpr` declara `{$R *.res}`, um arquivo de recursos (`.res` ou `.vrc` correspondente) deve existir no mesmo diretório para que a compilação por linha de comando (`dcc32` / `msbuild`) funcione em ambientes de CI/CD sem requerer a abertura prévia da IDE.

### Checklist de Adição de Módulo
- [ ] Arquivo criado no disco (`.pas` e opcionalmente `.dfm`)
- [ ] Anotação de designer `{Form: TClasse}` inserida no `uses` do `.dpr` (se visual/datamodule)
- [ ] `<DCCReference>` configurado no `.dproj` com `<Form>` / `<DesignClass>` quando aplicável
- [ ] Métodos vinculados a eventos do `.dfm` declarados estritamente na seção `published` do `.pas`
- [ ] Encoding verificado (ANSI-1252 / escapes numéricos, sem BOM UTF-8)
- [ ] Compilação via MSBuild executada com 0 erros

## Encoding: Delphi usa ANSI (Windows-1252), NÃO UTF-8

### Regra fundamental

A IDE Delphi **padrão** (sem configuração explícita de codificação) salva `.pas`, `.dfm`, `.dpr` em **ANSI (Windows-1252)** — NÃO UTF-8. O compilador `dcc32.exe` espera ANSI. Arquivos com BOM UTF-8 (EF BB BF) ou que contenham caracteres somente válidos em UTF-8 podem compilar, mas:
- A exibição no IDE pode mostrar caracteres quebrados
- Ferramentas externas (diff, grep, edit) podem corromper acentos se assumirem UTF-8

### Padrão de corrupção conhecido

Quando uma ferramenta externa (ex: `edit` tool de um LLM):
1. Lê um `.pas` ANSI
2. Tenta salvá-lo como UTF-8 (com ou sem BOM)
3. Caracteres ANSI que NÃO são UTF-8 válidos (ex: `0xE3` = `ã`) viram `U+FFFD` (substituto Unicode, bytes `EF BF BD`)

### Como detectar e corrigir

```powershell
# Detectar: verificar se há U+FFFD (bytes EF BF BD) em qualquer posição
$bytes = [System.IO.File]::ReadAllBytes($path)
for ($i = 0; $i -le $bytes.Length - 3; $i++) {
    if ($bytes[$i] -eq 0xEF -and $bytes[$i+1] -eq 0xBF -and $bytes[$i+2] -eq 0xBD) {
        Write-Host "U+FFFD encontrado na posição $i"
    }
}

# Corrigir: decodificar UTF-8, re-encodar como Windows-1252
$content = [System.IO.File]::ReadAllText($path, [System.Text.Encoding]::UTF8)
[System.IO.File]::WriteAllText($path, $content, [System.Text.Encoding]::GetEncoding(1252))
```

### Mapa ANSI de caracteres comuns (português)

| Caractere | Byte | Caractere | Byte | Caractere | Byte |
|-----------|------|-----------|------|-----------|------|
| `ç` | `0xE7` | `ã` | `0xE3` | `á` | `0xE1` |
| `Ç` | `0xC7` | `Ã` | `0xC3` | `Á` | `0xC1` |
| `é` | `0xE9` | `ó` | `0xF3` | `ú` | `0xFA` |
| `ê` | `0xEA` | `ô` | `0xF4` | `à` | `0xE0` |

### Prevenção

- Sempre que o `edit` tool for usado para modificar `.pas`/`.dfm`/`.dpr`, **verificar a codificação** do arquivo resultante
- Se o arquivo original era ANSI, o arquivo modificado deve continuar ANSI
- **Nunca usar UTF-8 com BOM** em arquivos Delphi — o compilador pode aceitar, mas ferramentas de texto e diffs terão problemas

### Edição de fontes ANSI-1252 via tooling CLI

O `edit`/`write` tool de um agente lê ANSI-1252, decodifica como UTF-8 e re-salva com **U+FFFD** onde o caractere não decodifica — corrupção **irreversível**. Regra:

1. **Nunca** usar `edit`/`write` para tocar `.pas`/`.dfm`/`.dpr` ANSI-1252 existente — usar PowerShell:
   ```powershell
   $ansi = [System.Text.Encoding]::GetEncoding(1252)
   $c = [System.IO.File]::ReadAllText($path, $ansi)
   # ... substituições ...
   [System.IO.File]::WriteAllBytes($path, $ansi.GetBytes($c))
   ```
2. **Criar arquivo `.pas` NOVO** idem — `WriteAllBytes` com `GetEncoding(1252)`, nunca o `write` tool (default UTF-8)
3. **Verificar após qualquer gravação** com `scripts/check_delphi_encoding.ps1`

### Gate de encoding

`scripts/check_delphi_encoding.ps1` — varre `*.pas/*.dfm/*.dpr/*.inc/*.dpk` e falha ao encontrar BOM UTF-8, U+FFFD cru ou UTF-8-sem-BOM. Defesa em camadas: editor (`files.encoding: windows1252`) + repo padronizado + gate no pre-commit.

---

## Build por Linha de Comando — MSBuild-first & gotchas de batch

### Regra MSBuild-first

Tentar `.groupproj`/`.dproj` via MSBuild **antes** de `dcc32 -U` direto — MSBuild respeita search paths/defines/outputs do `.dproj`. Fluxo do `build.cmd`:

1. Detectar a maior versão Delphi (`<DELPHI_BIN>\dcc32.exe` ou `%ProgramFiles%\Embarcadero\Studio\<ver>\bin\`), derivar `BDS`.
2. Chamar `rsvars.bat` de `%BDS%\bin\` (seta BDS, BDSINCLUDE, FrameworkDir, FrameworkVersion, PATH).
3. `msbuild <proj>.groupproj /p:Config=Debug /p:Platform=Win32`.
4. Fallback `dcc32` com lista `-U`.

- MSBuild do .NET Framework: `C:\Windows\Microsoft.NET\Framework\v4.0.30319\MSBuild.exe`.
- **MSBuild do Delphi usa `%BDS%` (env var) nos targets, não `$(BDS)` (property)** — `rsvars.bat` é OBRIGATÓRIO.
- Projetos de teste precisam de `.dproj` com `DCC_UnitSearchPath` incluindo `$(BDS)\source\DUnitX\DUnitX.Utils.inc`.

### Gotchas de batch files (`.cmd`/`.bat`)

- **LF-only rejeitados pelo cmd.exe** (`. foi inesperado neste momento.`) — copiar um `build.cmd` funcional com `Copy-Item` e editar.
- Encoding deve ser **ANSI 1252** (não UTF-8 com BOM); `chcp 65001` pode quebrar `echo` — preferir 1252/omitir.
- Linhas de continuação `^` **não podem ter espaço depois**.
- Validar `%~dp0`; nunca rodar `build.cmd` via PowerShell sem `cmd /c`; exit code 255 com `. foi inesperado` após MSBuild OK é cosmético.

### `{$R *.RES}` e `brcc32`

- `brcc32.exe` fica no mesmo diretório que `dcc32.exe` — derivar com substituição de string.
- `{$R *.RES}` **EXIGE** arquivo `.res` de mesmo nome do `.dpr` no mesmo diretório (build falha sem) — gerar via `brcc32 -fo"Source\Projeto.res" "Source\Projeto.rc"` e incluir no `build.cmd`.

### DCC64 & deps com Boss

- `-B` (build completo), `--syntax-only`, `--unit-output:<dir>`, `-D<define>`.
- Gerenciamento de deps com Boss: `boss install dunitx`, `boss install delphi-mocks`.

---

## Gotchas Comuns

| Situação | Problema | Solução |
|----------|----------|---------|
| `.res` / `.vrc` | Regenerado no build com base no `.dproj` | Versionar o `.dproj`, não o `.res` |
| `__history` | IDE salva versão anterior antes de cada save | Excluir do VCS |
| `.dproj.local` | Layout de janelas, debugger config, breakpoints | Nunca versionar |
| Caminhos absolutos | Só compila na máquina do desenvolvedor | Usar `$(BDS)` ou caminhos relativos |
| Win64 declarado mas sem build | IDE cria `Base_Win64` automaticamente | Ignorar — só compila se houver `Cfg_N_Win64` |
| Project Manager vs `.dpr` | Adicionar no `.dpr` não mostra no PM | Editar `.dproj` `<DCCReference>` mantendo sincronizado |
| IDE sobrescreve `.dproj` | Mudar opções do projeto reescreve `<PropertyGroup>` | OK — o que importa são defines, paths, file list |

---

## Padrões de Deploy, Configuração e Conectividade

### 1. Padrão Canônico de Arquivos `.ini`
O arquivo de configuração `.ini` de qualquer aplicação Delphi deve **conviver junto com o executável e ter o mesmo nome, diferindo apenas na extensão**:
- Executável: `deploy/release/<app>.exe`
- Configuração: `deploy/release/<app>.ini`
- **Resolução Canônica em Pascal**:
  ```pascal
  function FindAppIniPath: string;
  var
    LIniSameName: string;
  begin
    // 1. Mesmo nome e mesmo diretório do executável
    LIniSameName := ChangeFileExt(ParamStr(0), '.ini');
    if FileExists(LIniSameName) then
      Exit(LIniSameName);

    // 2. Fallback de desenvolvimento na raiz do projeto
    Result := ExtractFilePath(ParamStr(0)) + '..\..\' + ExtractFileName(LIniSameName);
    if FileExists(Result) then
      Exit;

    Result := LIniSameName;
  end;
  ```

### 2. FireDAC Connection Pooling e Healthchecks
- **Unit Obrigatória de Pooling**: Sempre que `Pooled=True` for usado no `TFDManager` / ConnectionDef, a unit **`FireDAC.Stan.Pool`** (e `FireDAC.Stan.Async`) deve ser explicitamente adicionada na cláusula `uses`. Sem ela, ocorre `Exception: Object factory for class {3E9B315B...} is missing`.
- **Query de Ping / HealthCheck**: Para validar a conectividade com queries `SELECT` (ex: `SELECT 1 FROM RDB$DATABASE`), use **`LConnection.ExecSQLScalar`** ou `Open`. O método `ExecSQL` é restrito a comandos sem retorno de dataset e levanta `EFDException: [FireDAC][Phys][FB]-310`.

### 3. Runtime Packages (BPL) e Deploy Autocontido
Ao compilar com pacotes de runtime (`<UsePackages>true</UsePackages>`), o executável depende dos pacotes dinâmicos em tempo de execução. Para rodar em servidores limpos, Windows sem IDE instalada ou containers Linux (Wine/Docker), a pasta de distribuição (`deploy/`) deve conter:
1. Executável e configuração: `<App>.exe` + `<App>.ini`.
2. Pacotes corporativos/próprios: `<NomeDoPacote>.bpl`.
3. Pacotes da Embarcadero: `rtl280.bpl`, `dbrtl280.bpl`, `FireDAC280.bpl`, `FireDACCommon280.bpl`, `FireDACCommonDriver280.bpl`, `FireDACIBDriver280.bpl`, `vcl280.bpl`, `vclimg280.bpl`, `bindcomp280.bpl`, `bindengine280.bpl`, `xmlrtl280.bpl`, `soaprtl280.bpl`, `inet280.bpl`.
4. Drivers de banco de dados: `fbclient.dll` e `GDS32.DLL` (Win32).

### 4. Padrões de Interfaces, Generics e Ciclo de Vida (ARC)
- **Métodos Genéricos em Interfaces (`Error: E2535`)**: O compilador Delphi não permite declarar métodos genéricos parametrizados individuais dentro de interfaces COM (ex: `procedure Insert<T: class>(...)` dentro de `IOrmContext`). Padrão canônico: o contrato de interface expõe métodos com `TObject` (`Insert(const AEntity: TObject)`), enquanto a classe concreta implementa a interface e adiciona sobrecargas genéricas parametrizadas (`Insert<T: class>(const AEntity: T)`).
- **Vida Útil ARC de Instâncias em Coleções de Interface**: Ao passar uma instância concreta de `TInterfacedObject` para coleções que armazenam interfaces (ex: `TList<IOrmInterface>.Add(LObj)`), a contagem de referências sobe para 1. Ao remover o item (`Remove(LObj)`), o ref count cai para 0 e a memória é liberada automaticamente. Para manter a instância viva no escopo local após remoção, mantenha uma referência de interface local (`LObjIntf: IOrmInterface := LObj`).
- **Ordem de Declaração de Records e Tipos de Retorno em Interfaces**: Records genéricos (ex: `TPagedResult<T: class>`) retornados por interfaces devem ser declarados **antes** da interface consumidora no arquivo Pascal para evitar erros `E2003 Undeclared identifier`.
- **Custom Attributes e Metaclasses `TClass`**: Ao aplicar atributos que recebem parâmetros `TClass` (ex: `[HasMany(TPedido, 'Fk')]`), a classe alvo deve estar totalmente declarada (não apenas forward-declared `TPedido = class;`) para compatibilidade com o avaliador de tipos de atributos do DCC32.

### 5. Propriedades Array e SetLength (`E2197: Constant object cannot be passed as var parameter`)
No Delphi, propriedades de array (ex: `property Items: TArray<T> read FItems write FItems`) não podem ser passadas diretamente para a função intrínseca `SetLength()`. Isso ocorre porque propriedades não são variáveis reais em memória para serem passadas como referência `var`, disparando o erro confuso `Constant object cannot be passed as var parameter`.
- **Incorreto:** `SetLength(LLista.Items, 10);`
- **Correto:** 
  ```pascal
  var LTemp: TArray<T>;
  SetLength(LTemp, 10);
  // ... popular LTemp ...
  LLista.Items := LTemp;
  ```

### 6. Poda Iterativa de DUnitX após Refatoração (F2063 / F2613)
Após refatorações massivas (como VSA), arquivos legados ficam órfãos e quebram a cláusula `uses` do projeto de testes `.dpr`. Para recuperar a estabilidade:
- O compilador acusa `F2613 (Unit not found)` ou `F2063 (Could not compile used unit)`.
- Use scripts iterativos para extrair o nome da unit que falhou a partir do stdout do `build.tests.cmd` e aplique Regex para removê-la tanto do `.dpr` quanto do `.dproj`. 
- Ao editar a uses do `.dpr` programaticamente, sempre garanta a sintaxe correta do terminador da lista (`uses ..., UnitX; var ...`). O último elemento deve terminar em ponto-e-vírgula e anteceder a diretiva `var` ou o `begin`.

### 7. Parâmetros de Execução do Runner DUnitX para CI/CD e CLI (`-exit:Continue`)
Por padrão, o console runner do DUnitX (`DUnitXConsoleLogger`) entra em pausa (`TDUnitXExitBehavior.Pause`) ao término dos testes, aguardando que o usuário pressione `<Enter>` no teclado. Esse comportamento trava scripts em lote (`.cmd`), automações PowerShell e pipelines de CI/CD.

- **Incorreto:** Não utilize `--ci` (incompatível com DUnitX nativo, dispara `ECommandLineError: Unknown command line option`).
- **Correto (Não-bloqueante):** Passe o parâmetro `-exit:Continue` (ou `--exitbehavior:Continue`):
  ```cmd
  Deploy\<Projeto>.Tests.exe -exit:Continue
  ```
- **Execução sem Banner:** Para logs mais enxutos em pipelines:
  ```cmd
  Deploy\<Projeto>.Tests.exe -exit:Continue -b
  ```
- **Integração no GroupProj:** Ao incluir o projeto de testes no `<Projeto>.groupproj`, a compilação do binário da aplicação e da suíte de testes é disparada atomicamente com um único comando MSBuild:
  ```cmd
  msbuild /t:Build /p:Config=Debug /p:Platform=Win32 <Projeto>.groupproj
  ```

### 8. Padrão Strangler Fig em Formulários VCL com Layouts `.dfm`
Ao modernizar formulários VCL legados acoplados a God-Controllers ou repositórios diretos sem quebrar os arquivos de formulário (`.dfm`):

1. **Preserve os identificadores de eventos publicados (`published`)**: Os arquivos `.dfm` referenciam métodos por nome estrito (ex: `BtnSalvarClick`, `FormKeyDown`). Alterar assinaturas ou remover métodos da seção `published` corrompe a carga do formulário em design-time e runtime.
2. **Substitua a implementação interna por delegação**: Redirecione o corpo do manipulador do evento para acionar diretamente a porta de comando ou handler da fatia através da Composition Root da aplicação:
   ```pascal
   procedure TMinhaView.BtnSalvarClick(Sender: TObject);
   begin
     // Delegação direta sem passar por controllers legados
     FCompositionRoot.GetSalvarHandler.Executar(Dados);
   end;
   ```
3. **Poda progressiva de código morto**: Apenas após todas as ações visuais do formulário estarem delegadas para os novos handlers, proceda com a remoção dos métodos e dependências obsoletas do controller legado.

### 9. Cache em Memória com Chave Composta para Processamento em Lote
Em processamentos em lote (ex: iteração de 1.000+ registros), consultas repetitivas de lookup ao banco de dados sobre entidades com estados idênticos causam degradação severa por I/O.

- **Padrão Canônico**: Crie um cache em memória leve baseado em `TDictionary<string, string>` ou `TDictionary<string, TId>` encapsulado por interface.
- **Normalização de Chave Composta**: Gere chaves imutáveis normalizadas a partir das propriedades determinísticas da entidade:
  ```pascal
  function BuildCompositeKey(const AParam1, AParam2, AParam3: string): string;
  begin
    Result := AParam1.Trim + ':' + AParam2.Trim + ':' + AParam3.Trim;
  end;
  ```
- **Fluxo de Resolução**: Consulte o cache primeiro (`TryGetValue`). Em caso de miss, execute a query no banco de dados uma única vez e alimente o cache (`AddOrSetValue`). Em lotes com alta redundância de dados, essa estratégia reduz round-trips de banco em até 99%.
