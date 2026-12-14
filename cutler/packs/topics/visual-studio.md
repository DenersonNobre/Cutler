# Visual Studio / Windows SDK — instalação, componentes e desinstalação

Conhecimento de toolchain Windows verificado em máquina real (2026-10-17): o que um
validador de SDK realmente exige, o custo em disco e por que a desinstalação deixa resíduo.
Nada aqui é específico de um projeto — vale para qualquer repo que precise (ou recuse)
toolchain C++ da Microsoft.

## O que um validador de SDK exige (check "Visual Studio")

- O check não pergunta "existe Visual Studio?": consulta o `vswhere.exe` e exige um
  **produto VS instalado** com workload + componentes específicos.
  - `vswhere.exe` só existe como parte de um produto VS. Sem nenhum produto, "não instalado"
    e "nenhuma instalação registrada" produzem o **mesmo** vermelho — não há estado
    intermediário verde.
  - **O conjunto exigido é exatamente este** (lido do próprio validador, Flutter v3.47.6,
    `visual_studio.dart` linhas 287-315 e 343-347): `vswhere -requires <um workload>
    <Component.VC.Tools.x86.x64> <Component.VC.CMake.Project>` — o workload é tentado um por
    vez (`Workload.NativeDesktop`, depois `Workload.VCTools`) e `-requires` é **E** lógico.
  - **O workload sozinho NÃO satisfaz**: `Workload.VCTools` puxa apenas os componentes
    *Required* — `VC.Tools.x86.x64` e `VC.CMake.Project` são *Recommended*, logo exigem
    `--add` explícito para cada um (sem `--includeRecommended`, que arrastaria o pacote
    *Recommended* inteiro do workload).
  - **O Windows SDK NÃO é exigido pelo check**: não aparece no mapa de componentes
    obrigatórios; o doctor apenas *informa* a versão encontrada, lida de
    `HKLM\SOFTWARE\Wow6432Node\Microsoft\Microsoft SDKs\Windows\v10.0`. O SDK é dependência
    de **build**, não do check — instalar sem ele produz `[✓]` certificando capacidade morta.
  - Armadilha de nome: `Microsoft.VisualStudio.Component.Windows10SDK` (*Required*) é o
    **Universal CRT**, não o Windows SDK. O SDK de verdade é `...Windows11SDK.<build>`.

## Receita mínima (Build Tools, sem IDE) e o custo real

- Produto: `Microsoft.VisualStudio.2022.BuildTools` — não instala `devenv.exe`, ou seja, não
  é a IDE, apesar de o workload arrastar um componente chamado `VC.CoreIde` (é a camada de
  suporte C++, não o shell da IDE).
- Peso medido dos 4 itens (workload VCTools + VC.Tools.x86.x64 + VC.CMake.Project +
  Windows11SDK.26100): ~2,8 GB de produto + ~1,7 GB de cache de pacote + ~1,7 GB de
  Windows SDK = **~6,2 GB**. Não existe recorte "leve" que deixe o validador verde:
  MSVC + SDK **são** a parte gorda. **O recurso disputado é o DISCO, não RAM/boot** (ver
  abaixo) — "leve" sem qualificador é ambíguo e leva à decisão errada.
- **Footprint de boot/RAM: zero (medido 2026-10-17)**. A camada de instalador (pasta
  `Installer`) registra **1 serviço** — `VSInstallerElevationService`, `StartMode=Manual` e
  `State=Stopped` —, **0 tarefas agendadas**, **0 entradas** em `...\CurrentVersion\Run` e
  **0 processos residentes**. Medido **com o produto já instalado**, pelo gate antes/depois dos
  4 mecanismos de auto-start: **+1 serviço** (`VSStandardCollectorService150`, também
  `Manual`/`Stopped`), **0** serviços que viraram `Automatic`, **0** tarefas agendadas,
  **0** itens em `Startup`, **0** chaves `Run` e **0** processos residentes. Delta zero **por
  construção** — os 4 mecanismos de auto-start são enumeráveis, então não é preciso reboot para
  provar. O toolchain é **on-demand por natureza**: `cl.exe`/`link.exe` entram na RAM só
  enquanto compilam. Logo "sistema leve = nada carregado no boot" **não** é motivo para recusar
  o validador verde; só a falta de espaço em disco é.
- Consequência de diagnóstico: se o objetivo real é RAM/boot, o ganho instalando o toolchain
  é **zero** — o ganho tem que vir dos residentes de verdade (VM de container, sync de
  nuvem, navegador), e otimizar o compilador não move a métrica.
- Nunca falsificar o check (stub de `vswhere.exe` / chave de registro): produz gate verde com
  capacidade morta — pior que vermelho honesto.

## Instalação cirúrgica medida, sem IDE e sem `--includeRecommended` (2026-10-17)

- Comando que deixa o check verde instalando **só o necessário** (1 UAC, ~9 min de download +
  instalação):

  ```text
  winget install --id Microsoft.VisualStudio.2022.BuildTools `
    --accept-package-agreements --accept-source-agreements `
    --override "--quiet --wait --norestart `
      --add Microsoft.VisualStudio.Workload.VCTools `
      --add Microsoft.VisualStudio.Component.VC.Tools.x86.x64 `
      --add Microsoft.VisualStudio.Component.VC.CMake.Project `
      --add Microsoft.VisualStudio.Component.Windows11SDK.26100"
  ```

  `--override` **substitui** os switches do manifesto, então a lista acima é completa e
  auto-auditável; sem `--includeRecommended`, que arrastaria todo o pacote *Recommended* do
  workload. As 3 primeiras linhas são o que o check exige; a 4ª é o SDK, que o check **não**
  exige mas sem o qual o verde certifica capacidade morta.
- Resultado medido: Build Tools **17.14.42**, `EXIT=0`; ARP **1 → 37** entradas (produto +
  Windows SDK 10.0.26100.7705 + ~33 MSIs independentes); disco **−6,42 GB**; doctor **7/7**
  (`No issues found!`) com `[✓] Visual Studio - develop Windows apps`.
- **Verificação independente do texto do doctor**: repetir a consulta exata do validador
  (`vswhere -format json -products * -utf8 -latest -version 16 -requires <workload>
  <Component.VC.Tools.x86.x64> <Component.VC.CMake.Project>`) e exigir `isComplete=True`,
  `isLaunchable=True` e `rebootRequired` vazio. Verde no doctor com esses campos falsos seria
  gate morto; aqui deram `True`/`True`/vazio.
- **Prova de capacidade (E2E)** — o que separa `[✓]` real de `[✓]` morto: `flutter create
  --platforms=windows` + `flutter build windows --debug` → `✓ Built
  build\windows\x64\runner\Debug\<app>.exe` (medido: 1.029.632 bytes, exit `0`, 2,2 min).
  Nota de harness: build dentro de `%TEMP%` emite `warning MSB8029` (dir intermediário sob
  Temp) — benigno, mas rode o E2E fora de Temp para log limpo.

## Desinstalar o produto NÃO remove o Windows SDK (medido)

- O Windows SDK é instalado pelo VS mas registrado como **~33 produtos MSI independentes**
  (`Windows SDK Desktop Libs x64`, `...Include`, `Signing Tools`, `Redistributables`, ...).
  Por isso o desinstalador do VS remove o produto e **deixa o SDK inteiro no disco**.
- Caminho correto, nesta ordem:
  1. **Umbrella primeiro** — o produto guarda-chuva ("Windows Software Development Kit -
     Windows <build>") registra como uninstall
     `"<ProgramData>\Package Cache\{GUID}\winsdksetup.exe" /uninstall`; rodar com
     `/uninstall /quiet /norestart` resolve os componentes em cascata (medido: 33 → 1).
  2. **Varredura** — o que sobrar, `msiexec.exe /x {GUID} /qn /norestart /noreboot`
     (exit `0` ok; `3010`/`1641` = reboot pendente; `1605` = já não instalado).
  3. **Restos no disco** — o desinstalador não remove arquivo que ele não rastreia; limpar só
     o que tem data de criação da instalação alvo, nunca o diretório inteiro às cegas.
- **Auditoria antes de remover** (evita levar produto alheio junto): enumerar
  `HKLM:\SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall\*` **e** o ramo
  `Wow6432Node\...`, filtrando por `InstallDate`/`DisplayVersion`. Contar entradas antes e
  depois é a prova do que sobrou.
- Resíduo esperado após o ciclo: `Microsoft Visual Studio\Installer` (~140 MB); o
  `ProgramData\Package Cache` só sai à mão — **e nunca sem gate**.
- **Gate obrigatório no `ProgramData\Package Cache` (medido 2026-10-17)**: a pasta é
  **compartilhada com produtos alheios ao VS**. Depois de remover o VS Build Tools e o Windows SDK,
  os 59 MB restantes eram, todos, cache de manutenção do **.NET 10.0.13** (`InstallDate=20261016`) —
  apagá-los quebraria o `repair`/`uninstall` de produto instalado. Regra: para cada entrada
  `{GUID}[v...]`, casar o GUID com os códigos de produto da ARP (as duas hives **e** o
  `UninstallString`); **sem produto instalado = órfão, pode sair**; com produto = intocável.
  Filtrar por data de criação só serve quando o resíduo é do alvo da própria instalação (foi o caso
  dos 15 MB criados no dia, removidos com essa data como âncora).

## Operação no Windows (sem shell interativo)

- Instalar/desinstalar produto VS exige **elevação**: o processo real roda como
  `vs_setup_bootstrapper.exe` elevado — um shell não-elevado não consegue matá-lo
  ("Acesso negado") nem escrever sob `Program Files`. Planeje 1 UAC por fase.
- Matar o instalador no meio deixa estado parcial e **é recuperável**: o Instalador do VS
  (pasta `Installer`) desinstala uma instância incompleta depois
  (`setup.exe uninstall --installPath "<path>" --quiet --norestart`, exit 0 medido).
- Rodar o instalador por script só é determinístico com `--quiet`/`-Wait` e log em arquivo;
  em background. Matar o processo no meio faz o `winget` devolver `0x8A150006`
  (= instalação cancelada) — é esse o sinal de "parei eu", não uma falha do pacote.

## Procedimento empacotado

O passo-a-passo com os gates — derivar o requisito do próprio validador, instalar só o mínimo,
verificar por duas fontes independentes (consulta espelhada **+** `selectedPackages` do
`state.json` do instalador), provar capacidade por E2E e medir o delta de auto-start — vive na
skill **`flutter-windows-toolchain`** (`agents/skills/flutter-windows-toolchain/`), que traz
`scripts/check-toolchain.ps1` e `scripts/boot-footprint.ps1` (ambos com controle negativo
medido).
