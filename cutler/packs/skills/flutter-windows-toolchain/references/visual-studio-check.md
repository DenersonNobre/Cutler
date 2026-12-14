# O check "Visual Studio" e a instalação cirúrgica

> Medido em 2026-10-17, Windows desktop, Flutter v3.47.6 (SDK via Puro). Números são
> observação, não constante: revalide no host alvo.

## O contrato, lido do código (não da doc)

Arquivo: `packages/flutter_tools/lib/src/windows/visual_studio.dart` do SDK ativo.

- `_requiredWorkloads` (linhas 278-281): `Workload.NativeDesktop` **ou** `Workload.VCTools`.
  O validador tenta **um por vez** (`_bestVisualStudioDetails`, 443-449).
- `_requiredComponents()` (287-315): mapa com **duas** entradas —
  `Component.VC.Tools.x86.x64` e `Component.VC.CMake.Project`. O comentário do próprio
  código diz que o que já é *Required* do workload (ex.: MSBuild) não precisa entrar aqui.
- `_visualStudioDetails()` (338-348): monta
  `vswhere -format json -products * -utf8 -latest -version 16 -requires <workload>
  <componente> <componente>`. `-requires` é **E** lógico; o workload entra isolado.
- O Windows SDK **não** aparece em `-requires`. Em
  `visual_studio_validator.dart` (49-52) ele é apenas **mensagem**: a versão é lida de
  `HKLM\SOFTWARE\Wow6432Node\Microsoft\Microsoft SDKs\Windows\v10.0`.

Consequência: existe um "verde" que certifica nada (workload + 2 componentes, sem SDK). Por
isso o Gate 3 (E2E) é obrigatório.

## Instalação cirúrgica (Build Tools, sem IDE)

```powershell
winget install --id Microsoft.VisualStudio.2022.BuildTools `
  --accept-package-agreements --accept-source-agreements `
  --override "--quiet --wait --norestart `
    --add Microsoft.VisualStudio.Workload.VCTools `
    --add Microsoft.VisualStudio.Component.VC.Tools.x86.x64 `
    --add Microsoft.VisualStudio.Component.VC.CMake.Project `
    --add Microsoft.VisualStudio.Component.Windows11SDK.26100"
```

- `--override` substitui os switches do manifesto (a passada completa é a sua).
- `Microsoft.VisualStudio.2022.BuildTools` não instala `devenv.exe`; `Community` instala a IDE.
- `Component.Windows11SDK.<build>` é o SDK de verdade — e é *Recommended* no workload, não
  exigido pelo check. `Component.Windows10SDK` (Required) é o **Universal CRT**: nome
  parecido, papel diferente.
- Elevação: `Start-Process -Verb RunAs -Wait`; o bootstrapper roda elevado de fato.

Resultado medido: Build Tools **17.14.42**, exit 0, 8,8 min; ARP **1 → 37** entradas
(produto + Windows SDK 10.0.26100.7705 + ~33 MSIs independentes); **−6,42 GB** em C:.

## Verificação espelhada (Gate 4)

`scripts/check-toolchain.ps1` roda a consulta **idêntica** à do validador e exige:

| Campo | Exigido | Significado |
|---|---|---|
| `isComplete` | `True` | todos os componentes pedidos estão presentes |
| `isLaunchable` | `True` | instalação utilizável (não corrompida/pendente) |
| `rebootRequired` | vazio | sem reboot pendente — se vier preenchido, o doctor fica `[!]` até reiniciar |

Também confere o Windows SDK no registro **e** no disco (headers presentes), porque SDK
declarado sem `Include\` é a assinatura do verde falso.

Além do `vswhere`, o script lê a **fonte de verdade da instalação**:
`C:\ProgramData\Microsoft\VisualStudio\Packages\_Instances\<id>\state.json` → `selectedPackages`
(medido: 15 entradas no Build Tools mínimo, com `type` = Workload/Component; a lista contém
`Microsoft.VisualStudio.Component.Windows10SDK` — o Universal CRT que veio como *Required*).
Exigir cada ID pedido nessa lista é o que detecta ausência de verdade: o `vswhere` filtra
correto, mas um resultado **vazio** mal consumido (`@($null).Count == 1`) já produziu um "PASS"
sem nada instalado. Duas fontes, um veredito.

Prova negativa do próprio gate (rodar sempre que mexer nele): com
`-Workload Microsoft.VisualStudio.Workload.Inexistente` o veredito tem de ser `FAIL`/exit 1.

## Prova de capacidade (Gate 3)

```powershell
puro flutter create --platforms=windows e2ewin
cd e2ewin
puro flutter build windows --debug
# esperado: "Built build\windows\x64\runner\Debug\e2ewin.exe"
```

Medido: exit 0, 2,2 min, binário de 1.029.632 bytes. `warning MSB8029` aparece quando o
build roda sob `%TEMP%` (dirs intermediários lá) — benigno; fora de Temp não ocorre.

Nota de escopo: o Windows SDK entra por [INFERÊNCIA] de que o build precisa dele (é o
cabeçalho/lib de sistema que o MSVC linka). O contrafactual — buildar **sem** o SDK para
provar a falha — não foi executado; se precisar de `[FATO]`, remova só esse componente,
rode o Gate 3 e registre o resultado.

## Reverter

1. **Primeiro o umbrella do SDK**: o Windows SDK instalado pelo VS não sai com a
   desinstalação do produto — são dezenas de MSIs próprios. Caminho: `winsdksetup.exe
   /uninstall` (o bootstrapper do próprio SDK), e depois `msiexec /x {GUID}` no que sobrar.
2. **Depois o produto**: `setup.exe uninstall --installPath "<...>\2022\BuildTools" --quiet
   --norestart` (exit 0 medido).
3. **Auditar a ARP** por `InstallDate`/`DisplayVersion` em HKLM **e** `Wow6432Node`; a
   contagem antes/depois **é** a prova de completude.
4. **`ProgramData\Package Cache` só a mao e com gate**: a pasta é compartilhada. Casa o
   GUID de cada entrada com o código de produto da ARP **antes** de apagar — medido: 59 MB
   restantes eram cache do .NET runtime instalado, não resíduo do VS. Apagar quebraria o
   `repair` de produto alheio.
5. Todo o ciclo exige elevação; o processo real é um bootstrapper elevado (um shell não
   elevado não o mata nem escreve sob `Program Files`).
