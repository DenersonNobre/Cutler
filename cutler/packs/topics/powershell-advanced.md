# Tópico: PowerShell Avançado

## npm shims no Windows não repassam stdin

Invocar um CLI npm pelo shim `.ps1` (`& gemini.ps1`) com pipe (`"texto" | & gemini ...`) pode perder o stdin — o CLI responde "No input provided via stdin" mesmo com pipe aparente. O shim `.cmd` via cmd.exe/subprocess repassa corretamente.

Regra: para CLIs que leem stdin (payload de prompt), chamar o `.cmd`/binário real (subprocess Python com `shell=True`, ou `cmd /c`), nunca o shim `.ps1`. Diagnóstico rápido: se o CLI reclama de stdin vazio sob pipe pwsh, teste via subprocess antes de culpar o payload.

## PowerShell → processo nativo: argumentos multilinha são corrompidos

- **Sintoma (2026-08-03)**: passar um prompt com quebras de linha como argumento para um executável nativo (ex.: `python -m ... "<prompt de 30 linhas>"`) faz o PowerShell truncar no 1o newline, injetar o fragmento ` ||  goto :error` e **engolir os argumentos seguintes** (`--agent` sumiu). O processo filho recebe so a linha 1 → o CLI "roda" com o problema truncado e nenhum debatedor engaja (o prompt quebrado nem e o mesmo problema).
- **Args de linha unica passam corretamente**; so strings multilinha corrompem.
- **Interpolacao `$var:` quebra o parse**: em string com aspas duplas, `"$var:..."` lança "Variable reference is not valid. ':' was not followed by a valid variable name character". Usar `"${var}:..."` quando a variavel for seguida de `:`.
- **Diagnostico**: comparar o argumento como recebido (ex.: imprimir `sys.argv` no CLI) com o esperado; um `tema` que chega so com a 1a linha + ` || goto :error` no fim e assinatura inequivoca deste bug de quoting, nao do app.
- **Workaround robusto**: nao passar texto longo pela linha de comando. Escrever o prompt num arquivo e ler de dentro do processo (Python: `open(path, encoding="utf-8").read()` → `sys.argv` montado in-process), ou passar um path/env. Nunca depender de quoting aninhado pwsh → nativo para payloads multilinha.

## Dirigir o WSL a partir do PowerShell: o quoting morre, o script em `/mnt/c` nao

- **`wsl -e sh -c '<script com aspas>'` NAO sobrevive ao caminho PowerShell → `wsl.exe` → Linux**: as
  aspas do payload sao consumidas no marshalling de argumentos do Windows. Medido: `awk "{s+=\$2} ..."`
  chegou ao `sh` como `\$2}` e `$((r*4))` como texto cru, com `sh: 1: Syntax error: "(" unexpected`
  (dash) — o erro aparece no Linux, a causa esta no Windows. **Falha silenciosa**: o resultado sai vazio
  e parece "a distro nao respondeu".
- **Padrao robusto**: escrever o script num arquivo **LF** no temp do Windows e executa-lo pelo
  auto-mount — `wsl -d <distro> -e sh /mnt/c/Users/<user>/AppData/Local/Temp/.../x.sh`. Zero quoting
  aninhado. CRLF quebra (`/bin/sh^M: not found`): gravar com
  `[IO.File]::WriteAllText($p, ($t -replace "`r`n","`n"), ...)` e conferir a contagem de bytes CR.
- **`awk`/`ps` do BusyBox mudam a superficie**: distros enxutas (as que hospedam engine de containers)
  tem BusyBox `ps` (sem `--no-headers`/`--sort`) e `sh` = dash. Em vez de `ps`, somar RSS por
  `/proc/<pid>/statm` (campo 2, paginas de 4 KB) — funciona em qualquer distro.
- **`free`/`/proc/meminfo` dentro de QUALQUER distro reporta o VM inteiro, nao a distro**: todas as
  distros WSL2 compartilham um kernel/VM, entao `MemTotal` e identico em todas e nao serve para
  atribuir consumo por distro (leitura ingenua faz double-count). Atribuicao real = somar RSS por
  distro via `/proc/*/statm`; o numero que o usuario ve no host e o working set de `vmmemWSL`
  (`Get-Process vmmemWSL`).
- **`.wslconfig` (conferido na doc atual, 2026-10-17)**: `autoMemoryReclaim` fica sob `[experimental]` e
  o **default ja e `dropCache`** (reclama cache imediatamente) — nao e lever de RAM ociosa; o lever e
  `[wsl2] memory=<GB>`, que limita o **teto** do VM (default observado: ~50% da RAM host) e so importa
  sob carga pesada. Vale aplicar em `.wslconfig` dormente (so passa a valer no proximo start do WSL).
- **`wsl -u <usuario>` falha quando o usuario nao tem sessao systemd**: erro
  `wsl: Failed to start the systemd user session for '<user>'` — e nao e' problema de permissao. Para
  rodar como outro usuario, entre como root e troque de usuario dentro da distro:
  `wsl -u root -e bash -c "su <user> -c '<comando>'"`. `sudo -n` tambem nao serve como atalho: sem
  regra NOPASSWD ele responde `sudo: interactive authentication is required` (e o shell do agente nao
  tem TTY). Descubra o caminho barato antes de planejar: `wsl -u root -e id -u` responde 0 sem senha.
- **Servico rodando no WSL2 e' alcancavel do Windows em `127.0.0.1`**: com `localhostForwarding`
  (default), um PostgreSQL em `listen_addresses=localhost` na porta 5432 dentro da distro responde em
  `127.0.0.1:5432` no host — da para rodar a suite de integracao **do Windows** contra o banco do WSL
  sem mexer em `pg_hba`, sem expor a LAN e sem `bind 0.0.0.0`. Corolario: cada `wsl -e` e' um processo
  novo, entao variavel exportada num comando nao persiste no proximo; e script entregue ao `bash` via
  `/mnt/c` precisa de CRLF removido (`tr -d '\r' < arquivo | bash`). (2026-10-24)

## Windows (transversal): build, processos, tarefas agendadas

- **`copy /y` para um `.exe` em uso falha SILENCIOSAMENTE** (lock do processo; com `>nul` o erro fica invisível e o `Deploy` fica obsoleto — sintoma: "o app não mudou" depois de rebuild). Fix em scripts de build: sempre checar `errorlevel` após o copy e imprimir `WARNING` explícito ("Deploy não atualizado — arquivo em uso?"), e matar o processo antigo antes de rebuild. (script de build de app desktop, 2026-09-10)
- **Detach de processo**: `Start-Process -NoNewWindow` prende o filho ao pai (pai morre → filho morre) e ao stdout do pai. Detached real: `Start-Process -WindowStyle Hidden` (sem `-NoNewWindow`); validar com `Get-Process`. Para servidores longos, iniciar e checar a porta (`Get-NetTCPConnection -LocalPort <porta>`).
- **Glob brace NAO e expandido pelo PowerShell**: `{src,test}/**/*.ts` chega literal ao CLI (ESLint/NestJS quebra no Windows). Usar padroes separados (`"src/**/*.ts" "test/**/*.ts"`) ou `"**/*.ts"` + `ignores`.
- PowerShell **nao** suporta redirecionamento `<` de stdin para processo nativo — usar `Get-Content arquivo.sql | docker exec -i <c> psql ...` (comando de pipe).
- **Task agendada com PC desligado na hora marcada**: sem `<StartWhenAvailable>true</StartWhenAvailable>` o agendador SKIPA a execucao perdida (ex.: backup das 18:00 nunca roda se o PC estava off). Flags que o `schtasks /change` nao expoe: exportar o XML (`schtasks /query /tn "<task>" /xml > arquivo.xml`), editar `<StartWhenAvailable>true`, `<DisallowStartIfOnBatteries>false`, `<StopIfGoingOnBatteries>false`, re-registrar `schtasks /create /tn ... /xml arquivo.xml /f`. Manter `LogonType=InteractiveToken` para tasks interativas.
- **`git commit -m "...$(VAR)..."` corrompe a mensagem**: o PowerShell expande `$(...)` ANTES do git ver a string. Texto com `$(Platform)`/`$(Config)` vira vazio + `The term 'Platform' is not recognized`; commit criado truncado. Fix: nunca usar `-m` com `$(...)` literal — gravar a mensagem num arquivo e `git commit -F arquivo.txt` (ou `-m` sem `$`). Mesma regra para qualquer argumento nativo com `$(`.
- **`-match`/`-notmatch` com LHS array devolve ELEMENTOS, nao bool**: `$out` (array) `-notmatch "x"` retorna os elementos que NAO casam (array nao-vazio → truthy), entao `if ($out -notmatch "x") { throw }` **sempre dispara** — falso positivo enganoso em Gitea Actions. Fix: `if (-not ($out -match "x"))` ou `if (($out -join "`n") -notmatch "x")`. Diagnostico: reproduzir no pwsh com array contendo a linha esperada.
- **Python vs PowerShell para gates/hooks de projeto**: para gate local de commit (ex.: validacao de encoding em fonte ANSI), **PowerShell vence em projeto Windows** por disponibilidade (sempre no SO vs `python` que depende de pyenv/setup), coerencia com a stack e zero runtime externo — o hook `sh` le o exit code do `powershell.exe -File` direto (o gotcha do `$LASTEXITCODE` aninhado NAO se aplica quando quem invoca e o hook). Python leva apenas em portabilidade Linux futura. Como o hook git nao viaja (config local), a decisao e da maquina-alvo.
- **Tool shell aninhado sofre dupla expansao de `$var`**: invocar `pwsh -NoProfile -Command "$files = ...; foreach ($f in $files) ..."` dentro de um ambiente que JA roda pwsh faz o pwsh EXTERNO expandir `$files`/`$f` (para vazio) antes do interno ver o comando — erro `Missing variable name after foreach` sem causa aparente. Fix: rodar o comando inline direto (o tool ja e pwsh; nao aninhar) ou gravar `.ps1` e executar com `-File`. Mesmo mecanismo do getcha do `$(VAR)` no `git commit -m`. (opencode agent tool, 2026-08-22)
- **Parenteses literal no `echo` dentro de bloco `if (...)` do cmd.exe fecham o bloco prematuramente**: num script `.cmd`, `if %x% neq 0 ( echo ERRO: falhou (com detalhe) & exit /b 1 )` — o `)` no texto age como terminador de bloco; o `exit /b 1` seguinte "vaza" para fora e executa **incondicionalmente**, e os `echo` anteriores sao pulados (exit 1 mudo). Fix: nunca usar `(`/`)` no texto de `echo` dentro de blocos parentizados — reescrever a frase ou escapar com `^(` e `^)`. (script de gate de planejamento, 2026-09-14)
- **`pwsh -File script.ps1 -FlagBool 1` falha com `Cannot convert value 'System.String' to type 'System.Boolean'`**: o binder de `-File` entrega argumentos como string literal e `[bool]` rejeita `"1"`/`"True"`. Fix: para parametros de script invocavel via `-File`, usar `[ValidateSet("PASS","FAIL","SKIP")][string]$X` (parsear internamente) em vez de `[bool]`; ou, se precisar de bool, invocar com call operator `& script.ps1 -FlagBool:$true` (colchete dois-pontos), nunca `pwsh -File`. (gate de metricas em script, 2026-09-16)
- **Exit code real de outro `.ps1`**: invocar/dot-source `& script.ps1` NAO propaga o `exit N` interno para `$LASTEXITCODE` do chamador (`$LASTEXITCODE` so vale para processo nativo). Para capturar o codigo real, subprocesso: `& pwsh -NoProfile -ExecutionPolicy Bypass -File script.ps1 2>&1; $code = $LASTEXITCODE` (usado no drift check do `auto-backup.ps1`).
- **Atribuir pipeline a propriedade de hashtable colapsa array de 1 elemento em escalar**: `$h = @{}; $h.lsp = $set.Keys | Sort-Object` com UM unico item grava um `[String]`, nao um `[Object[]]` - e `$h | ConvertTo-Json` emite `{"lsp":"x"}` em vez de `{"lsp":["x"]}`. Com 2+ itens funciona, o que faz o bug parecer intermitente e atrasar a descoberta. **`ConvertTo-Json -InputObject` NAO corrige**: o valor ja foi gravado escalar no hashtable antes da serializacao, e o `-InputObject` recebe o hashtable (objeto unico) que nao sofre unroll. Fix: `@()` na atribuicao - `$h.lsp = @($set.Keys | Sort-Object)`. Vale para TODO `$h.campo = <pipeline>` que alimenta JSON, e o campo mais critico e o que vira `@(...) | ForEach-Object { @{...} }` (muda o SHAPE de array para objeto, quebrando o consumidor de forma diferente). **Sintoma no consumidor: `.campo[0]` devolve o PRIMEIRO CARACTERE em vez do primeiro elemento, silenciosamente** - e `.campo.forEach`/`.length` fica `undefined`. **Prevencao**: nenhum `$result.X = <pipeline>` sem `@()`; e provar com fixture de 1 elemento, porque fixture com 2 esconde o bug. Armadilha de teste: replicar o padrao com o array PIPED direto no `ConvertTo-Json` (em vez de armazenado num hashtable) da conclusao oposta - o unroll do pipeline e o que colapsa, e ele so ocorre na atribuicao. (2026-09-26)

- **`wsl.exe -- bash -c "..."` com corpo inline QUEBRA SEMPRE** (4 falhas na mesma sessão): o
  PowerShell parseia a string dupla ANTES de despachar e morre em `||`, `$(...)`, `$var` e
  redirects (`2>/dev/null`) com `ParserError`/`InvalidEndLine` — mesmo com `\$` escapado. Assinatura:
  `O token '||' nao e um separador de instrucoes valido`. Fix: **sempre gravar o `.sh` em arquivo**
  (dir temporário aprovado) e invocar `wsl -d <distro> -- bash /mnt/c/<caminho>/x.sh`, capturando
  exit via `EXIT=$LASTEXITCODE`. Vale para QUALQUER shell não nativo (`wsl.exe`, `bash.exe`, `ssh host cmd`).
  (validação dual-OS, 2026-10-10 — a regra já era conhecida e foi violada 4x)

## Pester (PowerShell testing)

- **`-ForEach` e avaliado na DISCOVERY, antes de `BeforeAll`**: `It "x <_>" -ForEach $var` com `$var` definida em `BeforeAll` chega vazia → falha "Value can not be null or empty array" no discovery. Inline o array literal (`-ForEach @('a','b')`) ou defina a variavel no topo do arquivo, fora do Describe.
- **`2>&1` NAO captura a stream de Warning (3) nem as mensagens "What if:"** do `ShouldProcess` — so o erro (2). Para capturar TUDO num teste (assertar saida de script com `Write-Warning`/`-WhatIf`), usar `(& script ... *>&1) -join "`n"`.
- **`Should -StartWith` nao existe em Pester 6** (ParameterBindingException). Comparar paths com `$path.StartsWith(...) | Should -BeTrue` ou `Should -Match [regex]::Escape(...)`.

## Auditoria por varredura: "0 ocorrencias" precisa provar que ENUMEROU

- **Sintoma**: um gate/auditoria por grep reportou "0 ocorrencias" e a correcao foi declarada concluida — mas o termo procurado continuava em 6 linhas do mesmo repo, em bloco que a varredura anterior nao tinha visto. **O falso negativo do scan e mais perigoso que o falso positivo**: o falso positivo cria ruido, o falso negativo cria falsa garantia.
- **Causa raiz 1 (enumeracao)**: `Select-String -Path` com lista de globs (`a\**\*.md`, `b\**\*.md`) **nao expande `**` como recursivo** e a cobertura real da lista depende da forma da lista. Duas listas "equivalentes" produziram 19 e 0 ocorrencias no mesmo conteudo. `**` e tratado como `*`.
- **Causa raiz 2 (padrao)**: `-Pattern 'A:\\Desenvolvimento'` depende de escaping de regex por tras da string; um padrao mal escapado casa silenciosamente outra coisa (ou nada) sem erro.
- **Fix**: enumerar explicitamente e contar, para o total ser auditavel:
  ```powershell
  $files = Get-ChildItem -Path $root -Recurse -File -Include *.md
  $hits  = @($files | Select-String -Pattern ([regex]'[A-Za-z]:\\Desenvolvimento') -AllMatches)
  "varridos: $($files.Count)  ocorrencias: $($hits.Count)"   # imprime as duas contagens
  ```
  Usar `Get-ChildItem -Recurse | Select-String` (pipeline) em vez de `-Path` com globs; sempre com `[regex]` explicito em vez de string com escape ambiguo.
- **Implicacao para gates (regra de ouro simetrica)**: existe a regra "um gate precisa de um harness que prove que ele FALHA". A contraparte obrigatoria e: **um gate que passa precisa provar que olhou a superficie certa**. Imprimir `total de arquivos varridos` no output do gate e comparar com `total de arquivos na arvore` — sem esse par, "0 ocorrencias" e indistinguivel de "nao olhei".
- **Filtros tambem mentem**: `Where-Object { $_.Line -notmatch '...' }` com regex frouxa (ex.: `'C:\\Users'` sem `.*` no fim) remove linhas que **nao** deveriam ser removidas. Contar o antes e o depois de todo filtro.
- **Corolario (git)**: remover um termo proibido exige **revarredura com metodo diferente** da que detectou a violacao. Se a deteccao usou filtro de extensao (`*.md`), a revisao tem de cobrir `*.txt`, `*.json`, `*.ps1` — a superficie do termo nao e a mesma dos arquivos que voce leu.

## PowerShell Editor Services (LSP)

- **Instalacao**: download de `https://github.com/PowerShell/PowerShellEditorServices/releases/latest/download/PowerShellEditorServices.zip`, extrair para `$env:LOCALAPPDATA\PowerShellEditorServices`. Requer `pwsh` (PowerShell 7+) no PATH.
- **Configuracao no opencode.json**: `"powershell": { "command": ["pwsh", "-NoProfile", "-Command", "Import-Module $env:LOCALAPPDATA/PowerShellEditorServices/PowerShellEditorServices; Start-EditorServices -HostName opencode -HostProfileId opencode -HostVersion 1.0.0 -BundledModulesPath $env:LOCALAPPDATA/PowerShellEditorServices -LogPath $env:TEMP/pses.log -SessionDetailsPath $env:TEMP/pses-session.json -Stdio"], "extensions": [".ps1", ".psm1", ".psd1"] }`.
- **Inclui PSScriptAnalyzer**: validacao de sintaxe e best practices para scripts PowerShell.
- **Reiniciar opencode** apos alterar config de LSP (nao e hot-reload).

## pwsh -File nao serializa arrays; Write-Host contamina JSON; return duplica saida

- **`pwsh -File script.ps1 -Projects @("a","b")` nao entrega array**: `-File` achata os
  argumentos; o parametro `[string[]]$Projects` recebe 1 elemento (ou vazio). Sintoma real:
  detector varreu o repo errado (caiu no default `Get-Location`) e emitiu stacks fantasma.
  **Fix**: invocar com `-Command ". 'script.ps1' -Projects @('a','b') -Json"`, onde o array
  sobrevive. Tambem vale para `-Paths "a,b"` — normalizar no receptor (split por virgula).
- **`Write-Host "Escaneando..."` antes do JSON quebra `ConvertFrom-Json`** quando capturado
  com `2>&1 | Out-String`: no processo filho o info stream vaza para stdout e o JSON comeca
  depois do prefixo ("E" de `Escaneando` no erro `Unexpected character`). **Fix no harness**:
  extrair o span JSON (`$raw.Substring($raw.IndexOf("{"))`). `6>$null` no pai NAO adianta
  (o vazamento e no filho). Regra: script que emite JSON para consumo NUNCA deve `Write-Host`
  antes do payload — ou o harness deve extrair o span.
- **`return $result` depois de `ConvertTo-Json -Json` emite DOIS objetos**: o JSON impresso
  mais o objeto retornado (erro `Additional text encountered after finished reading JSON`).
  **Fix**: `if (-not $Json) { return $result }`. Com `-Json` a saida e o JSON puro.
- **Get-ChildItem sem -Force: dirs ocultos SIM, arquivos ocultos NAO, `.git` NUNCA**:
  `Get-ChildItem -Directory` lista `.gitea`/`.githooks`/`.idea`/`.vscode` (so Hidden);
  `Get-ChildItem -File` nao lista `.gitignore`/`.env.example` (ocultos). E `.git`
  (System+Hidden) nao aparece nem em dirs. **Impacto real em detector**: sem replicar isso,
  `.gitignore` dispara stack `git` e `.env.example` dispara `security` — o ps1 original nao
  dispara nenhuma das duas. Porta fiel (Go) exige: ignorar arquivos que comecam com `.`,
  manter dirs ocultos, pular `.git` explicitamente.

## Get-Content + Set-Content em arquivo UTF-8 = MOJIBAKE de arquivo inteiro

- **Sintoma**: reescrever um script UTF-8 com `$lines = Get-Content f; ... ; Set-Content f -Value $lines -Encoding UTF8`
  converteu 597 linhas: `válido` -> `vÃ¡lido`, `—` -> `â€”`. Nenhum erro, nenhum warning.
- **Causa raiz**: `Get-Content` **sem `-Encoding`** em PS 5.1 le como ANSI (Windows-1252), entao
  os bytes UTF-8 viram caracteres Latin-1; o `Set-Content -Encoding UTF8` entao grava esse
  mojibake como se fosse UTF-8 valido. Duas etapas, um unico erro, e o arquivo fica
  *permanentemente* corrompido no disco.
- **Fix**: **nunca** editar arquivo em lote por `Get-Content`/`Set-Content` nesta repo. Use a
  ferramenta de edicao/EScrita (que trata encoding) ou, se for obrigatorio, leia e escreva por
  bytes: `[System.IO.File]::ReadAllText($p, [Text.Encoding]::UTF8)` /
  `[System.IO.File]::WriteAllText($p, $t, (New-Object Text.UTF8Encoding($false)))`.
  Ao passar `-Encoding`, passe **nos dois lados** (ler e gravar) — o mix e o que corrompe.
- **Prevencao**: apos qualquer escrita em lote, varrer por **bytes** (nao por `Select-String`,
  que depende do console): contar `U+FFFD` e CJK num Python com `decode("utf-8")` estrito.
  Comparar `git diff --stat`: queda grande de bytes em edicao local = suspect de encoding.
- **`python` no PATH pode ser o STUB da Store** ("Python nao foi encontrado; executar sem argumentos
- **`curl.exe --data @arquivo.json` com `invalid character 'ÿ'` = JSON em UTF-16**:
  gerar o body com `python -c "print(json.dumps(...))" > body.json` grava UTF-16
  (redirecionador `>` do PS 5.1), e o curl le `FF FE` como `ÿþ` — o erro parece
  do servidor, mas e do arquivo. **Fix**: nunca gerar JSON via `>`; escrever
  direto no Python (`open(p, "w", encoding="utf-8").write(...)`) ou
  `Set-Content -Encoding utf8`. **Diagnostico barato**: a mensagem de erro cita
  `ÿ`/`þ` (== `FF`/`FE`) — selo de UTF-16 lido como Latin-1. (2026-10-30)
  para instalar") — nao executa nada, e o harness que dependia dele deixa de verificar. Alternativa
  nativa para bytes crus: `cmd /c "git cat-file blob HEAD:<path> > arquivo"`. **O `>` do pwsh NAO
  serve**: grava UTF-16 (`FF FE`) e o pipeline ainda decodifica o stdout pelo codepage do console.
  Leia com `[IO.File]::ReadAllBytes` e valide UTF-8 estrito.
- **Veredito de encoding e DELTA, nao regra absoluta**: BOM UTF-8 em `.ps1` e convencao (o BOM esta
  no `HEAD` do proprio arquivo) — um scan que grita "BOM = corrompido" reprova arquivo intacto, que
  e o mesmo falso positivo do `ParseFile` acima. Acuse a **mudanca** (blob do `HEAD` vs working
  tree); veredito absoluto so para o que nunca e convencao (`U+FFFD`, CJK, mojibake).

## `[Parser]::ParseFile` da FALSO POSITIVO em UTF-8 sem BOM com acentos

- **Sintoma**: 3 erros `"}' de fechamento ausente` em `function`/`foreach`/`if` de um script
  **inteiramente valido** — que rodava verde toda noite. A contagem de erros era a mesma
  (3) num arquivo nunca tocado, o que denunciou o falso positivo.
- **Causa raiz**: `ParseFile` le o arquivo como ANSI quando nao ha BOM, e em PS 5.1 o
  tokenizer se perde nos bytes de acento, desalinhando o casamento de chaves.
- **Fix**: decodificar explicitamente e usar `ParseInput`:
  ```powershell
  $t = [Text.Encoding]::UTF8.GetString([IO.File]::ReadAllBytes($p))
  $e = $null; [void][System.Management.Automation.Language.Parser]::ParseInput($t,[ref]$null,[ref]$e)
  ```
  0 erros no arquivo real, 0 falsos positivos. Confirme sempre o *baseline* (arquivo
  intocado) antes de confiar no verificador: verificador que acusa erro em arquivo bom
  faz o agente "consertar" bug inexistente.
- **Mesma causa, lado da SAÍDA**: uma string com caractere nao-ASCII dentro de um `.ps1` UTF-8
  sem BOM ja entra na memoria mangled, e o efeito aparece no **stdout** (medido: a linha de
  veredito de um gate imprimiu `VEREDITO: PASS \uFFFD?` no lugar do travessao). Nao corrompe
  arquivo nenhum — mente no log, que e exatamente onde o operador le o resultado.
  **Regra pratica**: script `.ps1` que roda sob `powershell.exe` (PS 5.1) deve ser **so-ASCII**;
  se precisar de simbolo, emita por escape (`[char]0x2014`) ou grave por
  `[IO.File]::WriteAllText($p, $txt, [Text.UTF8Encoding]::new($false))`.

## `@($null).Count` e 1: resultado VAZIO passa por lista de 1 item

- **Sintoma medido (2026-10-17)**: gate de toolchain devolveu `PASS` para um requisito
  **inexistente**. A cadeia: comando externo devolveu JSON vazio (`[]`) -> `ConvertFrom-Json`
  devolveu `$null` -> `@($null).Count` = **1** -> o loop "viu" uma instalacao com todos os campos
  vazios -> nenhuma regra violada -> PASS.
- **Causa raiz**: `@($null)` nao e array vazio, e array de **um** elemento nulo. Toda asserção
  "existe pelo menos um resultado" escrita como `@(x).Count -gt 0` e falsa-positiva quando `x` e nulo.
- **Fix**: filtrar nulos antes de contar E conferir um campo que prove conteudo real:
  ```powershell
  $parsed = @(($texto | ConvertFrom-Json)) | Where-Object { $null -ne $_ }
  if ($parsed.Count -eq 0) { <falha explicita> }
  if (-not $o.campoQueProvaConteudo) { <falha explicita> }
  ```
- **Deteccao barata**: controle NEGATIVO — alimente o gate com um valor absurdo (ID inexistente,
  caminho vazio, arquivo ausente) e exija exit != 0. Gate sem controle negativo nao esta provado;
  o defeito so aparece quando alguem roda o caso ruim.

## Variavel local com o MESMO nome (case-insensitive) de um parametro `[switch]`

- **Sintoma medido (2026-10-17)**: `param([switch]$Json)` + `$json = $obj | ConvertTo-Json` no
  corpo -> `ConvertToFinalInvalidCastException` ("nao e possivel converter String no tipo
  SwitchParameter") e o arquivo gravado saiu com a string `False` em vez do JSON.
- **Causa raiz**: PowerShell nao diferencia caixa em nome de variavel, entao `$json` **e** o
  parametro `$Json`; atribuir string a um `[switch]` e cast invalido. Aqui o erro e ruidoso, mas a
  consequencia silenciosa e pior: o valor do switch (`$false`) segue para o consumidor.
- **Fix/prevencao**: nunca reutilizar nome de parametro nem variando a caixa (`$jsonText`,
  `$snapshotJson`). `ParseFile` **nao** acusa isso — so a **execucao** pega; por isso todo script de
  gate precisa ser rodado (caso bom e caso ruim) antes de ser considerado pronto.

## Harness de gate: o fixture pode fazer o OPOSTO do que a propriedade promete

- **Sintoma**: propriedade "origem github nao autorizada -> exit 1" passou **verde**, mas a
  mensagem de detalhe provava o contrario: `gate saiu exit=0 e o classificou como 'OK'`.
  O switch `-UnapprovedGithub` fazia `$lines += 'find-skills'` — **autorizava** a skill em vez
  de remove-la da allowlist, e como ela ja estava autorizada, o gate a aprovou. A assercao
  exigia `exit 0`, entao o verde era consistente com um teste que nao testava nada.
- **Causa raiz**: nome de propriedade descreve a **intencao**; o switch implementa a
  **operacao**. Nada liga os dois, e o detalhe impresso (que mostra `exit=0`) era a unica
  evidencia contraditoria — hide-se porque o `if ($Passed)` so imprime em modo nao-JSON.
- **Fix (3 partes)**: (1) o parametro de fixture faz a operacao com o MESMO verbo da
  assercao (`-UnapprovedGithub` => `Where-Object { $_ -notmatch ... }`, nunca `+=`);
  (2) a assercao afirma o **exit code e o status esperados**, nao o que saiu — se a
  propriedade promete exit 1, ela exige `-eq 1`; (3) **leia a linha de detalhe** de cada
  propriedade verde: detalhe que contradiz o nome da propriedade e o sinal de teste vazio
  mais barato que existe.
- **Sintoma mais sutil (mesmo harness)**: em `-Json` o `Write-Host` de progresso deixava o
  stdout nao-JSON e o consumidor fazia `ConvertFrom-Json` no stream inteiro. Aqui o erro foi
  ALTO (nao-JSON => "harness nao produziu relatorio"), mas houve fix de baixo nivel no lugar
  errado. Padrao: **toda** `Write-Host` do harness (banner, progresso, resumo, por-propriedade)
  dentro de `if (-not $Json)`, como `test-gate-agnosticism.ps1`.

## Nome de parametro que colide com alias embutido (`-Db` x `-Debug`)

- **`param([switch]$Db)` nao pode ser invocado como `-Db`**: o PowerShell resolve o token como alias
  do parametro comum `-Debug` e aborta **antes de executar** com
  `MetadataError: The parameter 'Db' cannot be specified because it conflicts with the parameter alias
  of the same name for parameter 'Debug'`. Nao ha stack trace do seu script — o erro e' de binding de
  metadados, entao parece "o script nao existe".
- **Fix**: nome inequivoco (`-Database`, `-UseDatabase`). **Regra**: antes de publicar um switch de
  1–3 letras, invoque-o pelo nome curto; prefixos de parametros comuns (`-Debug`, `-Verbose`,
  `-ErrorAction`, `-PipelineVariable`) sao armadilha silenciosa porque o nome "parece" livre. Vale
  tambem para aliases declarados por modulo importado no mesmo escopo. (medido em `tools/test.ps1`
  do projeto DevTasks, 2026-10-24)

## Diretorio orfao com nome `A:` — win32 nao abre, e ` -Recurse` estoura pilha (2026-10-27)

- **[FATO]** Um comando com path malformado (`A:/Projeto/...` com **barra**, cwd dentro do projeto)
  fez o sistema criar um diretorio **literal** chamado `A:` (2 chars) dentro do cwd. `A:` e reservado
  no NTFS (letra de drive + `:` para stream), entao o nome so existe porque nasceu via API com
  prefixo `\\?\` — e por isso o Win32 **nao consegue reabrir** o path depois.
- **Sintomas medidos (todos no mesmo diretorio):**
  - `git status`/`commit`: **`warning: could not open directory '<pai>/A:/'`: Invalid argument`** —
    permanente, em todo comando; o Git **nao** lista o item (ele fica invisivel ao `git status`).
  - `Get-ChildItem -Recurse` no repo: **`CallDepthOverflow`** ("estouro de capacidade da
    profundidade da chamada") — o diretorio e **recursivo** (contem uma copia do proprio pai), entao
    a recursao nao termina.
  - `Remove-Item -Recurse`: **`StackOverflowException`** (exit 253) — mesmo problema, e o processo
    morre **antes** de apagar (ficou intacto, confirmado).
  - Python (`WinError 123`), .NET (`FormatException`/path2), `cmd` ("nao e um dispositivo
    reconhecido"): **nenhum** abre o path, porque `A:` no meio/fim e parseado como **drive**.
  - `robocopy ... \\?\A:\...\A:`: "caminho da rede nao foi encontrado" — o `\\?\` **nao resolve**
    letra de drive, tenta **criar** o destino.
- **Unico caminho de leitura**: `Get-ChildItem <pai> -Force | Where Name -eq 'A:'` e depois os
  **metodos do objeto** (`$item.EnumerateFileSystemInfos()`), que usam o handle ja aberto sem
  reconstruir o path. `Rename-Item`/`Remove-Item` no objeto **tambem falham** (reconstruem o path ou
  precisam do handle de escrita).
- **Handle de escrita**: `Rename-Item` falha com *"sendo usado por outro processo"* se algum processo
  (SearchIndexer, LSP do editor, analyzer) estiver com handle aberto. Sem `handle.exe` e sem admin
  (`net stop WSearch` exige elevacao) nao da para identificar/limpar por fora — **reiniciar o
  ambiente** (editor/opencode) e o jeito practical.
- **Prevencao (regra dura)**: **nunca** montar path com `/` apos letra de drive no Windows
  (`A:/x` e so `A:\x`); preferir `Join-Path`. E **antes** de rodar qualquer `Get-ChildItem -Recurse`
  num repo, checar com `git status` se ha warning de diretorio ilegivel — se houver, **nao recursar**
  (o proprio comando de medicao estourou pilha uma vez por ignora-lo).
- **Se ja existir**: nao tentar `Remove-Item -Recurse` (estoura). Ordem que funciona: **(1)** liberar o
  handle (fechar editor/analyzer que tenha o dir aberto), **(2)** `Rename-Item` no objeto para nome
  valido, **(3)** dai sim remover com path valido.
- **[CAUSA RAIZ DA PERDA — prova final, 2026-10-27]**: o objeto devolvido pelo `Get-ChildItem` tem
  **`FullName` = `'A:'`** (2 bytes `41 3A`), **nao** o path completo `...\android\app\A:` — o
  PowerShell **nao monta o path** para item cujo nome termina em `:`. Logo o `Remove-Item -Recurse`
  operou em `"A:"` -> Win32 resolve como **drive** -> **cwd do drive** -> **raiz do projeto** (o cwd da
  sessao). Comecou a apagar a **raiz** e o `.git` (milhares de objetos) consumiu a pilha ->
  `StackOverflowException` **antes** de chegar em `lib`/`docs`/`pubspec` — por isso sumiu **so** o
  `.git` e o codigo ficou intacto. O `Target = {<workspace>` visto antes era o
  **mesmo cwd** (artefato de parse, **nao** junction; confirmado: `dir /a:l` = "Arquivo nao encontrado"
  em `android/app` e na raiz, ou seja **zero reparse points**).
- **Prevencao (regra dura — antes de TODA operacao destrutiva com objeto)**: imprimir
  **`$obj.FullName`** e exigir path completo valido (terminando no nome esperado) **antes** de
  `Remove-Item`/`Move-Item`. Se `FullName` for so `A:` (ou qualquer `letra:`), **abortar** — a
  operacao atingiria o **drive/cwd**, nao o item. Checagem de 1 linha: `Write-Output $obj.FullName`.
- **Diagnostico complementar do item (mesma data)**: e **copia fisica** (27 itens, **nenhum oculto**
  -> o `.git` la **nunca existiu**, logo **nao ha recuperacao dentro dele**). `handle.exe` **mesmo com
  admin** mostra **0 handles** no item, mas `Rename-Item` devolve estavel `HRESULT 0x80070020`
  (ERROR_SHARING_VIOLATION); `SearchIndexer` (**servico parado + processo ausente**) e `Defender`
  (**exclusao de pasta aplicada**) **refutados por teste**. Item segue bloqueado para escrita; causa do
  sharing violation **sem explicacao concluida**.

## `git ls-files --error-unmatch` + `$ErrorActionPreference='Stop'` = aborto silencioso (2026-10-27)

- **[FATO — reproduzido]** Em script com `$ErrorActionPreference='Stop'`, uma chamada
  `git ls-files --error-unmatch <arquivo> *> $null` **aborta o script** quando o arquivo **NAO** esta
  rastreado — que frequentemente e o **estado correto** (ex.: `pubspec_overrides.yaml`, que tem de ser
  gitignored). Mecanismo: git devolve **exit !=0** ("pathspec did not match"), o PowerShell converte o
  **stderr do comando nativo em excecao** (`NativeCommandError`) e o `Stop` derruba tudo.
  **`*> $null` NAO impede** — ele redireciona streams, nao a transformacao em erro.
- **Sintoma classico**: o script imprime `ok: ...` na linha anterior e morre com `Exited with code 1`
  **sem mensagem de falha propria** — output parece "meio cortado".
- **Fix**: nao usar `--error-unmatch`. `git ls-files <caminho>` **sem** esse flag retorna **exit 0
  sempre** (com ou sem matches) e a **contagem** da o sentido:
  `@(git ls-files arquivo 2>$null).Count -eq 0` (nao versionado) / `-gt 0` (rastreado).
- **Corolario de diagnostico**: gate que **passava** e passa a **falhar** apos voce corrigir outro
  check **nao e regressao sua** — e **bug latente exposto** (aqui o check do PATH morria antes de
  alcancar o override, mascarando o aborto). Sempre rodar o gate **inteiro** apos mexer nele, com exit
  limpo (`2>$null`).
- **Prevencao**: em `.ps1` com `ErrorActionPreference='Stop'`, **nunca** usar flag de git que codifica
  "nao encontrado" em exit !=0 (`--error-unmatch`, `git show`, `git cat-file`) sem validar por
  **saida**, nao por exit code.
## Pasta com nome de letra de drive (`A:`) — `Remove-Item -Recurse` apaga o CWD (2026-10-27)

- **[FATO — reproduzido e provado com `cmd /c dir /a`]** O NTFS aceita uma pasta chamada literalmente
  `A:` (nome com dois-pontos so e criavel por API nativa; Explorer/PowerShell nao criam). **.NET e
  PowerShell NAO conseguem endereca-la**: `Path.Combine("X:\pai", "A:")` devolve `A:` — um path
  **drive-relative**, que o Win32 resolve para o **diretorio atual do drive A:**, nao para a pasta.
- **Sintoma catastrofico**: `Remove-Item -Recurse -Force` sobre um diretorio que CONTEM essa pasta
  desce nela, resolve para o CWD do drive e **esvazia o diretorio atual** — apaga o projeto vivo
  inteiro (`lib/`, `.git/`, `docs/`, ...) sem erro, sem aviso, terminando antes do esperado.
- **Sintomas secundarios que enganam o diagnostico**: (a) `handle.exe` mostra **0 handles** (nao e
  lock, e resolucao de path); (b) `Rename-Item`/`Remove-Item` retornam
  `ERROR_SHARING_VIOLATION (0x80070020)` estavel; (c) `Test-Path`/`Get-ChildItem` na mesma pasta
  alternam entre "vazia" e "lista o projeto" conforme o CWD; (d) `Listagem` mostra o item com
  `FullName = 'A:'` (sem prefixo do pai) — **esse e o sinal definitivo**.
- **Diagnostico correto**: `[System.IO.Directory]::GetFileSystemEntries($pai)` devolve `A:` cru, e
  `cmd /c dir /a "$pai"` mostra a pasta fisica com data de criacao. Nao perder tempo com handle/lock.
- **Mitigacao (provada)**: antes de deletar/renomear a arvore, colocar o **CWD num diretorio VAZIO e
  descartavel**: entao `A:` resolve para o vazio (0 itens) e a delecao e inofensiva.
  ```powershell
  New-Item -ItemType Directory -Force 'D:\scratch' | Out-Null
  Set-Location 'D:\scratch'                       # CWD vazio, no MESMO drive da arvore
  Remove-Item -LiteralPath 'D:\pai\arvore' -Recurse -Force
  ```
- **Nao resolve**: prefixo `\\?\` (`cmd` responde "nao e um dispositivo reconhecido" porque interpreta
  `\\?\A:` como dispositivo), e `robocopy` sofre da mesma resolucao.
- **Prevencao**: nunca criar pasta com nome de drive; ao auditar uma arvore antes de apagar, procurar
  filhos cujo `FullName` **nao comece** com o prefixo do pai — esse item e a bomba.

## PowerShell / Windows (transversal)

- Detalhe operacional (deploy/build silencioso em .exe em uso, detach de processo,
  glob brace, stdin pipe, tarefa agendada offline, `$(VAR)` no `git commit -m`,
  `-match` com array, gate em pwsh, dupla expansao aninhada, parenteses no `echo`
  cmd, `pwsh -File` com bool, exit code de `.ps1` aninhado) vive no topico
  **`topics/powershell-advanced.md`** (carregar sob demanda ao debugar scripts/build/CI no Windows).
- **Desinstalar um produto guarda-chuva no Windows nao remove os MSIs que ele instalou avulso**: o
  residuo fica no disco e na lista de Add/Remove (`Uninstall` em HKLM **e** no ramo `Wow6432Node`).
  Auditar por `InstallDate`/`DisplayVersion` **antes** de remover (contar entradas antes/depois e a
  prova), remover pelo uninstaller registrado do proprio produto e limpar a mao o que sobrar em
  `ProgramData\Package Cache` — **com gate por codigo de produto da ARP**, porque a pasta e
  compartilhada: medido, apos remover VS + Windows SDK os 59 MB restantes eram cache de manutencao
  do .NET 10 runtime instalado, e apaga-los quebraria o `repair` de produto alheio. Exige elevacao: o processo real roda como bootstrapper **elevado** e um
  shell nao-elevado nao o mata nem escreve sob `Program Files`. Detalhe: `topics/visual-studio.md`.
- **Prepend no `User PATH` (`HKCU\Environment`) tem validade de uma desinstalacao**: um instalador/
  desinstalador guarda o PATH em memoria no boot e o regrava inteiro ao final, perdendo qualquer
  entrada acrescentada no meio-tempo — medido: um prepend de 2 entradas sumiu e `WindowsApps` voltou
  para o indice 0 quando outro produto foi desinstalado entre duas sessoes. O sintoma (comando
  resolvendo para o alias errado) aparece **em terminal novo**, o que engana o diagnostico de
  "falta abrir terminal novo". **Verificar sempre o registro**, nao a propria gravacao:
  `([Environment]::GetEnvironmentVariable('Path','User') -split ';')`. A correcao reativa e re-prependar;
  a estrutural e remover a causa da disputa (proxima nota).
- **App Execution Alias e reparse point de 0 bytes, nao executavel**: `python.exe`/`python3.exe` em
  `%LOCALAPPDATA%\Microsoft\WindowsApps` sao arquivos de 0 bytes com atributo `ReparsePoint`; sem
  argumentos abrem a Loja da Microsoft e com argumentos emitem "Python nao foi encontrado". Somem por
  cima de qualquer ferramenta de versoes (pyenv-win, uv, conda) **enquanto estiverem antes dela no PATH**.
  `Remove-Item` neles resolve e e reversivel (Configuracoes > Aplicativos > Aliases de execucao do
  aplicativo religa). A ordem de PATH nao basta: e a defesa que sobrevive ao proximo rewrite.


## Execução Efêmera de Toolchains Batch no Windows (Padrão Subshell Transitória)

- **Contexto**: toolchains Windows legados (Delphi `rsvars.bat`, `vcvarsall.bat`, Intel OneAPI, SDKs proprietários) injetam `PATH`/env via `.bat`/`.cmd`.
- **Anti-Padrão**: criar `.cmd`/`.bat` intermediários no workspace — salvo com `LF` o `cmd.exe` rejeita com erro críptico `". foi inesperado neste momento"` e polui o Git.
- **Padrão canônico (memória, zero resíduo)**:
  ```powershell
  cmd.exe /c "call ""<path_to_setup.bat>"" && <tool_command> <args>"
  ```
  O `.bat` popula o env no processo filho efêmero; `&&` garante `errorlevel 0`; término descarta a memória sem tocar no disco.


## Regex PowerShell: '[' + padrao + ']' vira CLASSE de caracteres, nao aspas

- **Sintoma**: detector de stack detectava deps fantasma num pyproject.toml que so tinha
  `fastapi` - `express|8`, `gitea|8`, `opencode|8`, `whatsapp|7`... Tudo errado.
- **Causa raiz**: `-match ("(?im)['" + [regex]::Escape($pattern) + "']")` produz o regex
  `['express']` = uma CLASSE de caracteres `['express']` que casa QUALQUER um de `e,x,p,r,s`.
  O `[` literal no inicio vira abertura de classe; a intencao (aspas ao redor do padrao) e
  perdida. Qualquer texto contendo uma letra do padrao "casa".
- **Fix**: exigir aspas reais ao redor: `("(?i)['\x22]" + [regex]::Escape($pattern) + "['\x22]")`
  (classe de aspas simples e dupla, nao do padrao). `\x22` = aspas duplas em regex, evita
  o inferno de escape de aspas no PowerShell.
- **Prevencao**: ao montar regex com `'` + pattern + `'` dentro de string, conferir que o
  resultado NAO comeca com `[` literal. Um teste de detector com caso "nao deve detectar"
  pega isso - o harness de paridade Go vs ps1 (test-detect-project.ps1) revelou o bug.

## Armadilhas de host restrito: expansao `$x:` e cmdlet ausente (2026-11-01)

- **`"$tag:"` em string dupla vira variavel com escopo (ParserError)**: `"bloco sem '$tag:'"` nao
  interpola `$tag` + `:` — o parser le `$tag:` como referencia a variavel `tag` no drive/scope
  `:` e o script nem carrega (`syntax error near...`, medido num gate com etiquetas dinamicas).
- **Fix**: interpolar com chaves — `"bloco sem '${tag}:'"`. Vale para qualquer `$var:` seguido de
  texto em string dupla.
- **`Get-FileHash` pode nao existir no host** (shell hospedado/restrito): medido duas vezes no
  mesmo host onde `go`, `git` e `.NET` funcionavam. Fallback sem dependencia, iso de resultado:
  ```powershell
  $sha = [Security.Cryptography.SHA256]::Create()
  $h = ([BitConverter]::ToString($sha.ComputeHash([IO.File]::ReadAllBytes($f)))).Replace("-","").ToLower()
  $sha.Dispose()
  ```
- **Prevencao**: script que depende de cmdlet utilitario (`Get-FileHash`, `Select-String -Raw`,
  `Compress-Archive`) testa a existencia no primeiro uso com fallback documentado — "cmdlet de
  caixa" nao e contrato em host restrito.

## Stderr nativo redirecionado deixa `$?` falso e o host sai 1 (2026-11-01)

- **Sintoma**: bloco de shell termina com `Exited with code 1` embora o comando tenha dado
  certo e `$LASTEXITCODE` seja `0`. Medido em `git commit` criado com sucesso (o commit existe
  no log) cujo bloco terminou em exit 1 só porque o `git` escreveu um *warning* em stderr.
- **Causa raiz**: no PowerShell 5.1, o stderr de comando nativo vira **ErrorRecord** na
  pipeline quando é redirecionado. `$?` fica `False`; `$LASTEXITCODE` continua `0`. Host que
  deriva o exit code de `$?` (o shell do opencode e `pwsh -Command`) reporta 1.
  O gatilho é o **redirect**, não o stderr: sem redirect, `$?` é `True`.
  Medido: `cmd /c "echo x 1>&2"` → `$?` `True`; com `2>&1` **ou** `2>$null` → `$?` `False`.
- **Não corrige**: `if ($LASTEXITCODE -ne 0) { exit 1 }` como última instrução. O `if` não
  dispara, `$?` permanece `False` e o bloco sai 1 do mesmo jeito (medido).
- **Fix verificado**: terminar o bloco com instrução bem-sucedida — `exit 0` explícito,
  uma impressão, ou a captura do código antes:
  ```powershell
  $out = git commit -m "..." 2>&1 | Select-Object -Last 4
  $code = $LASTEXITCODE
  if ($code -ne 0) { throw "commit falhou ($code)" }
  "commit ok ($code)"   # <- ultima instrucao bem-sucedida fecha o bloco em 0
  ```
- **Prevencao**: em automação, decida sucesso por `$LASTEXITCODE` + `throw`, nunca pelo `$?`
  implícito do host; e nunca deixe a pipeline com `2>&1` como última instrução de um bloco
  que precisa reportar sucesso. Ao ler um `Exited with code 1` de harness, verifique primeiro
  se o efeito (commit/arquivo/push) aconteceu antes de tratar como falha.

## Substituir binário em execução sem derrubar quem o usa (2026-11-02)

- **Sintoma**: `Copy-Item -Force`, `[IO.File]::Copy(...,$true)` e `Move-Item -Force` falham ao
  instalar a versão nova de um `.exe` que já está rodando — `O processo não pode acessar o
  arquivo ... porque ele está sendo usado por outro processo`. `Move-Item -Force` ainda devolve
  mensagem enganosa ("Não é possível criar um arquivo já existente").
- **Causa**: o Windows mantém a **imagem mapeada** travada para escrita e exclusão enquanto o
  processo vive — mas **rename é permitido**.
- **Fix verificado**: `Rename-Item herald.exe → herald.old.exe` e em seguida copiar o novo para
  `herald.exe`. Processos já rodando continuam na imagem antiga (por handle); **spawns novos**
  (ex.: launcher que invoca o exe a cada poll) pegam a versão nova imediatamente, sem downtime.
- **Cuidado obrigatório em ambiente multiagente**: o mesmo `.exe` costuma ser compartilhado por
  várias sessões (dois vigias no mesmo binário). Matar o processo para liberar o lock derruba a
  vigia de **outro** agente; o rename não toca em ninguém.
- **Resíduo**: o `*.old.exe` só pode ser apagado depois que **todos** os processos que o mapeiam
  morrerem — deixe-o e remova no próximo restart coordenado (é artefato de build, fora do Git).

## Parametro array via `-ArgumentList`: passar UMA vez, valores com virgula (2026-11-02)

- **Sintoma**: processo filho PowerShell morre no boot com `Não é possível associar o
  parâmetro porque o parâmetro 'X' foi especificado mais de uma vez` — sem deixar rastro
  no destino (o erro vai para o stderr do launcher, que ninguém lê se não for redirecionado).
- **Causa**: `[string[]]` aceita múltiplos valores **numa** ocorrência (`-X "a,b"`); repetir
  a flag (`-X a -X b`) quebra o binder. Montar o array com `+= @("-X", $v)` num loop sobre
  N valores gera N ocorrências — funciona com N=1 e quebra quando a lista cresce, o que
  torna o defeito intermitente por construção.
- **Fix**: achatar antes (`($lista -join ",")`) e passar `-X` uma única vez; com lista vazia,
  omitir a flag. Caso concreto: `watch.ps1` × `wake.ps1 -AllowChats` (2 chats no allowlist
  derrubaram o wake; o stderr redirecionado para `logs/` revelou a causa).
- **Prevenção**: todo `Start-Process -ArgumentList` montado em loop precisa de um caso de
  teste com N=2 (N=1 sempre passa e esconde o defeito).

## Scan de encoding por codepoint, nunca por regex com `\uXXXX` (2026-11-02)

- **Sintoma**: gate de contaminação (`CJK`, `U+FFFD`) escrito como
  `[regex]::Matches($t, '[\u4e00-\u9fff\ufffd]')` acusou 18/107/39 "contaminados" em
  arquivos limpos — a faixa virou `U+0200–U+9FFF` no caminho (Latin Extendido, Cirílico
  e CJK juntos), um falso positivo por construção.
- **Causa**: escapes `\uXXXX` dentro de string podem ser interpretados/reescritos por
  uma camada do transporte antes de chegar ao PowerShell; o regex resultante não é o
  que foi escrito. É a mesma família do gotcha "gate com literal se auto-acusa", mas no
  sentido oposto: aqui o padrão se alarga em vez de se estreitar.
- **Fix verificado**: iterar chars e comparar inteiros, sem escape nenhum:
  `([int]$ch -ge 0x4E00 -and [int]$ch -le 0x9FFF) -or ([int]$ch -eq 0xFFFD)` → 0/0/0
  nos mesmos arquivos. BMP cobre `CJK` básico + `U+FFFD`; acima do BMP não interessa
  ao gate.
- **Prevenção**: em gate de encoding, o padrão proibido nunca viaja como literal ou
  escape — viaja como número.




## `$PSCommandPath` e vazio em `-Command`: dot-source dele sempre falha (2026-11-02)

- **Sintoma**: o runner do wake nunca liberava o lock pelo dono; todo ciclo caia no reap. Turnos chegavam, mas cada entrega pagava reap + warning invisivel (runner sem stderr).
- **Causa**: dot-source de `$PSCommandPath` expande para vazio em `-Command` (sem script); com `Continue` default, a falha e nao-terminante e a execucao segue sem as funcoes, silenciosamente.
- **Fix**: runner autocontido (sem dot-source; lock/owner/prompt/sessao por argumento ou env) + stderr em `logs/`. [Status: PROPOSTO, nao implementado.]
- **Prevencao**: nunca confie em variaveis automaticas de escopo de script dentro de `-Command`; passe tudo explicitamente.

## Saída colorida e emojis em scripts (2026-11-12)

- **[PADRÃO]** Funções padronizadas para logs visuais:

```powershell
function Log-Info { Write-Host "ℹ️  $args" -ForegroundColor Cyan }
function Log-Success { Write-Host "✅ $args" -ForegroundColor Green }
function Log-Warn { Write-Host "⚠️  $args" -ForegroundColor Yellow }
function Log-Error { Write-Host "❌ $args" -ForegroundColor Red }
function Log-Step { Write-Host "📦 $args" -ForegroundColor Magenta }
function Log-Done { Write-Host "🎉 $args" -ForegroundColor Green }
```

- **[DICA]** Emojis funcionam bem no Windows Terminal/VS Code. Cores ajudam a identificar sucesso/erro/aviso rapidamente.
- **[APLICAÇÃO]** Usar em scripts longos/orquestradores para melhorar legibilidade e experiência.

## Inserir helpers antes de `param`/`[CmdletBinding()]` quebra o script (2026-11-12)

- **Sintoma:** inserção em lote de bloco (`$ErrorActionPreference`, funções `Write-*`/`Log-*`) antes de `param(...)` ou `[CmdletBinding()]` faz o PowerShell falhar no parse com `O termo "param" não é reconhecido...` na linha do `param` — hooks/gates deixam de executar.
- **Causa:** `param` e `[CmdletBinding()]` devem aparecer no topo do script (após comentários/help e `using`), antes de código executável/definições no corpo.
- **Fix:** mover o bloco de inicialização/helpers para **após** o fechamento do bloco `param(...)` (mantendo a efetividade sem quebrar o binding).
- **Prevenção:** em edições em lote de scripts PowerShell, validar parse (`[System.Management.Automation.Language.Parser]::ParseInput`) e, quando aplicável, rodar o script/hook antes de commitar. (medido ao padronizar helpers em 14 `scripts/gates/*.ps1`, 2026-11-12)

## opencode `edit` em oldString multi-linha pt-BR e quebradico; use here-string + `.Contains()` + UTF8 sem BOM (2026-11-16)

- **Sintoma**: a ferramenta `edit` falhou repetidamente em blocos multi-linha de um arquivo
  pt-BR com acentos, mesmo com line endings LF (erro opaco de oldString nao encontrado).
- **Causa**: casamento exato de blocos longos com acentos e aspas tipograficas e propenso a
  quase-igual-mas-diferente; quanto maior o bloco, maior a chance de mismatch silencioso.
- **Fix que funcionou**: script `.ps1` temporario com here-strings que:
  1. le/grava com `[IO.File]::ReadAllText`/`WriteAllText` em UTF8 **sem BOM**;
  2. valida trechos com `.Contains()` parciais antes de substituir (guard fail-fast) e grava
     somente se TODOS os guards passarem;
  3. duplica aspas simples (`''`) dentro de here-strings delimitadas por `'@`;
  4. e apagado ao fim; nunca entra no stage (ficar fora de `.tmp/` e fora do indice).
- **Armadilhas de PS que acompanham o padrao**: `-contains`/`-notcontains` comparam IGUALDADE
  contra elementos de colecao, nao substring de string — para substring use o metodo
  `.Contains()` da instancia; aqui-string com `'@` exige duplicar `''`; gravar com
  `New-Object Text.UTF8Encoding($false)` evita BOM em arquivo consumido por tooling.
