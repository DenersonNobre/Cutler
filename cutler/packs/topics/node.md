# Topico: Node / npm no Windows (nvm-windows, shims, MCP via npx)

Escopo: qualquer projeto que use Node.js/npm no Windows, em especial com **nvm-windows v2**
("NVM for Windows" da Author Software, `nvm.exe` v2.x, modo `shim` por padrao) e ferramentas que
resolvem pacote em runtime via `npx` (MCP local, CLIs de esteira).

## nvm-windows v2 (shim): `NVM4306` bloqueia npm/npx por USN divergente, nao por arquivo alterado

- **Sintoma**: qualquer invocacao de `npm`/`npx` falha com

  ```text
  NVM blocked package-manager execution because a delegated command could not be trusted.
  Command: npx
  File: <...>\node_modules\npm\bin\npx-cli.js
  Reason: delegated script identity changed since it was trusted
  Action: Reinstall this Node.js version or run `nvm reshim` after a trusted install.
  Event code: NVM4306
  ```

  Ferramentas que dependem do gerenciador ficam **mudas**: um MCP local declarado como
  `npx -y <pacote>@<versao>` nunca sobe e o host registra apenas um erro generico de transporte
  (`mcp transport error` / "MCP server process exited with code 1") — a causa real fica no corpo do
  erro, entao **ler a saida do processo antes de culpar a config do MCP**.
- **Causa (medida)**: no modo shim, o trust cache
  (`HKCU\Software\Author Software\Preferences\nvm\VerifyCache`, subchave `scripts`) guarda por script
  delegado `Size`, `Mtime`, `Digest` (SHA-256), `VolumeSerial`, `FileID`, `USN` e uma `Sig` que cobre
  essa identidade. O **`USN` (update sequence number do NTFS) e volatil**: avanca com qualquer toque
  de metadados (atualizacao de ultimo acesso, antivirus, backup, reificacao do proprio npm) **sem
  alterar um byte do arquivo**. Quando ele diverge do registrado, o shim recusa delegar — e a
  mensagem sugere "arquivo alterado", o que e **falso** quando `Digest`/`Size`/`Mtime`/`FileID`/
  `VolumeSerial` continuam identicos ao registro.
- **Diagnostico** (tudo somente-leitura):
  1. Conteudo: `HKCU:\Software\Author Software\Preferences\nvm\VerifyCache\scripts\*` -> `Path`,
     `Digest`, `Mtime`, `USN`, `FileID`, `VolumeSerial`.
  2. Disco: `Get-FileHash -Algorithm SHA256` (vs `Digest`), `fsutil file queryfileid` (vs `FileID`),
     `fsutil usn readdata` (vs `USN`).
  3. **Armadilha de unidade**: o registro guarda `Mtime` como **FILETIME** (100 ns desde 1601) e o
     PowerShell expoe `.NET ticks` (desde 0001). Comparar os dois direto acusa divergencia em
     *todos* os arquivos; a diferenca e constante (`504911232000000000`). Converta para a mesma
     unidade (`[DateTime]::FromFileTime($t)` vs `.LastWriteTimeUtc`) antes de acusar qualquer coisa.
- **Reparo**: `nvm use shim` **re-registra** o trust (grava o USN atual) e desbloqueia na hora.
  O sintoma pode **recorrer** (o USN volta a divergir com o uso normal do sistema): o reparo e o mesmo
  e continua sendo uma linha.
  - **Nao** resolvem (testados, um a um, com probe em processo novo depois de cada): `nvm reshim`,
    `nvm use <versao>` ("Already using"), `nvm config set pm_mismatch_action=warn|ignore` (esse knob
    trata mismatch de *versao* npm<->Node, nao a identidade do script), `nvm off`/`nvm on`,
    `nvm use link` (nesta build o link cai no fallback e `.nodejs` continua junction para os shims).
  - `nvm doctor` e **inerte** na build Community v2.0.0: `No checks directory found`.
  - A mensagem do erro sugere "Reinstall this Node.js version": **evite** como primeiro recurso — e
    destrutivo para a versao instalada (apaga `node_modules` global, incluindo CLIs globais que vivem
    ali) e, se o proprio agente roda de dentro desse diretorio, os arquivos estao em uso.
- **Prevencao**: quando um CLI/MCP baseado em `npx` parar de subir sem motivo, checar
  `nvm config get mode` e a identidade dos scripts de pacote **antes** de mexer na config do MCP.

## MCP local via `npx`: dependencia de runtime invisivel

- `npx -y <pacote>@<versao>` depende do gerenciador de pacotes **a cada start**. Qualquer falha do
  `npx` vira sintoma generico no host (nao do pacote) — o primeiro passo do diagnostico e reproduzir
  o comando declarado **fora** do host, no mesmo shell que ele usaria.
- Pin exato (`@X.Y.Z`) e requisito de reprodutibilidade; `@latest`/pacote nu resolvem em runtime e
  mudam de comportamento sem commit.
- Alternativa mais robusta (troca consciente): instalar o pacote num diretorio estavel e apontar
  `command` para o `cli.js` executado por `node` — zero resolucao em runtime, mas introduz caminho
  absoluto na config (que deixa de ser portavel entre maquinas).

## Playwright: o default do MCP e o Chrome do sistema, nao o chromium empacotado

- **Default medido no codigo do produtor** (`@playwright/mcp@0.0.83` ->
  `playwright-core/lib/coreBundle.js`, `validateBrowserConfig`): sem `browserName` ele usa
  `browserName = "chromium"` **com** `launchOptions.channel = "chrome"` — o **Chrome instalado no
  sistema**, sem download. Declarar `--browser chrome` **nao muda comportamento**: e pin explicito
  do default, nao conserto.
- **Nao inferir default pelo help nem pela biblioteca irma**: o help lista os valores de `--browser`
  (`chrome`, `firefox`, `webkit`, `msedge`; `chromium` aparece no Docker) e **nao imprime o default de
  nenhum**; e a biblioteca `playwright` (`chromium.launch()` sem `channel`) **exige** o browser
  empacotado enquanto o MCP **nao exige**. Falha medida com a biblioteca nao se transfere como
  diagnostico do MCP — inferir dai foi erro real, corrigido em `LEARNINGS.md`.
- **Sintoma do browser empacotado ausente** (canal explicitamente `chromium`, ou uso da biblioteca):
  o servidor **sobe normalmente** e falha so quando o browser e aberto —
  `Executable doesn't exist at %LOCALAPPDATA%\ms-playwright\chromium_headless_shell-<rev>\...`.
  Sintoma classico de "MCP conectado mas o primeiro uso morre".
- **Sonda do canal do sistema** (sem client MCP): `chromium.launch({ channel: 'chrome' })` ->
  `CHROME_CHANNEL_OK version=<versao>` — prova o browser instalado sem baixar nada.
- **Sonda de saude do MCP** (sem client): `initialize` + `notifications/initialized` + `tools/list`
  (JSON-RPC, um por linha) no stdin do comando declarado, lendo o `serverInfo` no stdout — prova que o
  **servidor** sobe. **Nao prova a capacidade de abrir browser**; o gate de pin do harness fica verde
  com o MCP morto (ver "gate que valida declaracao" em `global_learnings.md`).
- O MCP grava artefatos de sessao (snapshots `.yml`) em **`.playwright-mcp/` no diretorio de
  trabalho** — em repo versionado e lixo untracked: entrar no `.gitignore`.
- **O MCP e spawnado/retentado durante a sessao do host**: um MCP que falhou no boot volta a subir na
  **mesma** sessao apos o fix (medido) — testar antes de mandar reiniciar.

## Bun v1.3.x no Windows: `mkdir(..., { recursive: true })` falha com `EEXIST` em diretorio `ReadOnly`

- **Sintoma**: binarios compilados com Bun no Windows (`Bun v1.3.14` / sidecars standalone) abortam
  com `EEXIST: file already exists, mkdir '<caminho>' (errno: -17)` mesmo quando `<caminho>` ja existe
  e e um diretorio valido.
- **Causa**: quando `CreateDirectoryW` retorna `ERROR_ALREADY_EXISTS`, o fallback interno do Bun abre
  o caminho existente para validar que e um diretorio gravavel. Se a pasta existente no NTFS tiver o
  atributo `FILE_ATTRIBUTE_READONLY` (`R` em `attrib /d`), a verificacao falha e o Bun propaga
  `EEXIST` como se fosse um arquivo regular.
- **Diagnostico e Reparo**:
  - Inspecionar atributos de diretorio: `cmd /c "attrib /d <pasta>\*"` (procurar `R` na coluna de
    atributos).
  - Limpar recursivamente o bit `ReadOnly` nos diretorios: `cmd /c "attrib -R /S /D <pasta>\*"`.

## Playwright MCP para testing de segurança web

- **Contexto**: validar achados de segurança (auth, traversal, XSS) contra um servidor web rodando — Playwright MCP (`playwright_browser_*`) navega/interage/inspeciona.
- **Padrão**: navegar → interagir (`fill_form`/`click`) → `snapshot` (DOM tree) → HTML raw via `page.content()` → `pty_kill` ao concluir.
- **Gotchas**: seletores CSS ambiguos quebram (strict mode); `allTextContents()` retorna DOM decodificado (NAO indica XSS) — usar `page.content()`; servidores que crasham em URLs malformadas precisam de restart entre testes.
- **Prevenção**: registrar estado empírico (não só inspeção de código) em docs de segurança.

