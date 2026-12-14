# Topico: Go (ferramentas da esteira)

> Ferramentas da esteira em Go: binarios unicos, zero deps (so stdlib), multi-OS.
> Build: `go build -o bin/<nome> .` com Go >= 1.22. Binarios NUNCA entram no git
> (`tools/<nome>/bin/` gitignored). Cada tool tem `build.ps1` + harness de paridade.

## Raw string e regex: `\\` sao DOIS backslashes literais

- **Sintoma**: regex de pastas geradas nunca casava — detector varria `ios/Flutter/ephemeral/`
  e `build/` como se fossem codigo, gerando stacks fantasma (`python` num app Flutter puro).
- **Causa raiz**: em raw string Go (backticks), `\\` NAO e escape — sao dois caracteres `\`
  literais. `regexp.MustCompile(`\\(\.git|...)\\`)` procura `\\.git\\` (duas barras), que
  nunca casa um path com barra unica. Em raw string, **uma barra e `\`**.
- **Fix**: `regexp.MustCompile(`\(\.git|node_modules|...|html\)`)`.
- **Prevencao**: ao portar regex de PowerShell (onde `'\\'` = uma barra) para Go raw string,
  DIVIDIR as barras por 2. Conferir contando: `\.git` precisa de 1 barra no raw.

## RE2 (Go) nao tem lookahead `(?=...)` — reescrever split de secoes

- **Sintoma**: `regexp.MustCompile(`(?ms)^## .+?(?=^## |\z)`)` da panic em runtime:
  `error parsing regexp: invalid or unsupported Perl syntax: (?=`.
- **Causa raiz**: o motor RE2 do Go nao suporta lookahead/lookbehind (nem backreference).
  O ps1 usava lookahead para fatiar `LEARNINGS.md` em secoes `## `.
- **Fix**: `FindAllStringIndex` do marcador `(?m)^## ` + fatiar por intervalos
  `[inicio[i], inicio[i+1])`. Mesmo resultado observavel, sem lookahead.
- **Prevencao**: ao portar regex .NET/PCRE para Go, auditar `(?=`, `(?<=`, `\1` antes de
  compilar. A lista do que RE2 nao tem esta em `https://github.com/google/re2/wiki/Syntax`.

## JSON: `json.Marshal(float64(1.0))` emite `1`, .NET emite `1.0`

- **Sintoma**: harness de paridade falhava — Go emitia `"evidence_rate":1`, ps1 emitia
  `"evidence_rate":1.0`. `ConvertTo-Json` do PowerShell preserva o formato round-trip
  do double (.NET distingue `1` de `1.0`).
- **Causa raiz**: `encoding/json` do Go usa o formato mais curto (`1`).
- **Fix**: pos-processar o JSON com regex nos campos conhecidos:
  `("evidence_rate":)(-?\d+)([,}])` -> `${1}${2}.0${3}`. Feio mas deterministico;
  alternativa limpa e `json.RawMessage` com `strconv.FormatFloat` dedicado — so vale
  o esforco se houver muitos campos float.
- **Prevencao**: em porta com paridade byte-a-byte de JSON numerico, testar `1.0` vs `1`
  no primeiro harness. `null` (pointer nil) coincide nos dois — nao e problema.

## Criacao atomica de arquivo: `O_CREATE|O_EXCL` (race de claim)

- **Padrao da esteira** (`tools/claims`): um JSON por slice em `<git-common-dir>/claims/`,
  criado com `os.OpenFile(path, O_CREATE|O_EXCL|O_WRONLY, 0644)`. Arquivo existente =
  `*PathError` com `EEXIST` (no Windows: `syscall.EEXIST` via `errors.Is(err, os.ErrExist)`).
  Dois processos concorrentes: exatamente um vence. Sem lock, sem mutex, sem `FileShare`.
- **Por que nao `O_TRUNC` + lock**: lock em Windows (`FileShare.None`) serializa mas nao
  elimina check-then-act; `O_EXCL` elimina a janela por construcao e e o que o harness
  de race prova (`go test` em claim_test.go, cenario "exatamente um vence").

## Biblioteca Interna Compartilhada (`tools/shared/`) e Replace Local

- **Objetivo**: eliminar duplicacao de boilerplates e utilitarios entre as ferramentas da esteira sem introduzir dependencias externas nem quebrar a compilacao offline.
- **Convencao de Consumo**:
  Cada modulo consumidor (`tools/<tool>/go.mod`) declara:
  ```go
  require oraculo/shared v0.0.0
  replace oraculo/shared => ../shared
  ```
- **Pacotes Disponiveis**:
  - `oraculo/shared/repo`: resolucao deterministica da raiz do repositorio (`FindRepoRoot`, `IsRepoRoot`) ancorada no marcador canonico `opencode/config/agent`.
  - `oraculo/shared/redact`: sanitizacao centralizada de segredos (`RedactSecrets`, `Secrets`) cobrindo tokens, senhas e credenciais.
  - `oraculo/shared/cli`: resolucao agnostica de executaveis no Windows/Linux (`ResolveExe`, `ExeName`, `ExeFromShim`, `IsFile`), com suporte a shims npm/PowerShell.
  - `oraculo/shared/text`: manipulacao de texto comum (`SplitCSV`).
- **Invariantes**:
  - Zero dependencias externas (100% Go stdlib).
  - Sempre testado com suite propria em `tools/shared/`.
  - Compilacao deterministica compativel com `tools/promote.ps1` e `tools/build-all.ps1`.

## gofmt via stdin acusa o arquivo inteiro (BOM) — julgar so no arquivo real (2026-11-01)

- **Sintoma**: `git show HEAD:main.go | gofmt -d` sugeriu reescrever as 475 linhas; `gofmt -d main.go`
  no arquivo real acusou 1 linha (newline final ausente). O gate de formato bloqueou o commit pelo
  veredito errado antes da correcao certa.
- **Causa raiz**: via stdin o gofmt nao preserva o BOM UTF-8 do arquivo Windows, entao o diff
  inclui a "normalizacao" do BOM como se fosse defeito de formato — falso positivo de arquivo
  inteiro por 1 byte de transporte, nao de codigo.
- **Fix**: rodar `gofmt -l/-d` sempre sobre o path real, nunca sobre pipe; corrigir so o hunk
  apontado (aqui: 1 byte `0x0A` no EOF via FileStream, sem reescrever o arquivo).
- **Prevencao**: gate de formato que roda `gofmt -w` para "limpar" um arquivo com BOM gera diff
  gigante e pode brigar com edicao concorrente — formatar e sempre cirurgico, nunca em lote.

