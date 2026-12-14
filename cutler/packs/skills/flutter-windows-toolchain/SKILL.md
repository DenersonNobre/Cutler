---
name: flutter-windows-toolchain
description: >
  Use when a Windows toolchain validator must go green and "green" must mean real build
  capability instead of a dead gate: the `[✗] Visual Studio - develop Windows apps` check
  of `flutter doctor`, a missing MSVC / Windows SDK, or deciding whether to install VS
  Build Tools without the IDE. Derives the exact requirement from the validator's own
  source (`vswhere -requires`), installs only the required components with explicit
  `--add` (no `--includeRecommended`, no IDE), verifies by mirroring the validator's own
  query (`isComplete` / `isLaunchable` / `rebootRequired`), proves capability with a real
  build, and measures the boot/RAM auto-start delta before and after. Also for "deixar o
  flutter doctor verde", "check do Visual Studio vermelho", "instalar Build Tools sem
  IDE", "toolchain Windows leve", "sistema leve / nada carregado no boot".
---

# Toolchain Windows verde com prova de capacidade (Flutter / MSVC)

## When to Use

- `flutter doctor` acusa `[✗] Visual Studio - develop Windows apps` (ou o check equivalente
  de MSVC / Windows SDK) e precisa ficar verde.
- Decidir **se** e **o que** instalar para satisfazer o check **sem IDE** e sem arrastar o
  pacote completo do workload.
- Provar que o verde corresponde a capacidade real (`flutter build windows` compila de fato)
  e que o custo é de **disco**, não de **RAM/boot**.
- Reverter a instalação com trilha medida.

**Não use para**: instalar o Visual Studio **IDE** (desnecessário — o produto é o Build
Tools); nem como análise de boot de uma máquina que não vai receber toolchain.

## O contrato: o verde tem 5 gates

Nenhum substitui o outro. O gate 3 é o que separa `[✓]` real de `[✓]` morto.

### Gate 1 — Derivar o requisito do CÓDIGO do validador, não da documentação

Doc e mensagem do doctor mentem (a mensagem diz "including all of its default components",
que é vago). Leia o validador:

```bash
# no SDK do Flutter ativo:
#   packages/flutter_tools/lib/src/windows/visual_studio.dart
#     _requiredWorkloads               -> workload(s) aceitos
#     _requiredComponents()            -> componentes exigidos
#     _visualStudioDetails()           -> monta o `vswhere -requires ...`
grep -n "requiredWorkload\|_requiredComponents\|vswhere\|-requires" \
  <SDK>/packages/flutter_tools/lib/src/windows/visual_studio.dart
```

Medido (Flutter v3.47.6): `vswhere -requires <um workload> <Component.VC.Tools.x86.x64>
<Component.VC.CMake.Project>`, onde o workload é tentado um por vez
(`Workload.NativeDesktop`, depois `Workload.VCTools`) e `-requires` é **E** lógico.

### Gate 2 — Instalar só o exigido, com `--add` explícito

```powershell
winget install --id Microsoft.VisualStudio.2022.BuildTools `
  --accept-package-agreements --accept-source-agreements `
  --override "--quiet --wait --norestart `
    --add Microsoft.VisualStudio.Workload.VCTools `
    --add Microsoft.VisualStudio.Component.VC.Tools.x86.x64 `
    --add Microsoft.VisualStudio.Component.VC.CMake.Project `
    --add Microsoft.VisualStudio.Component.Windows11SDK.26100"
```

- `--override` **substitui** os switches do manifesto: a lista acima é completa e auditável.
- **Sem `--includeRecommended`** (arrastaria todo o pacote *Recommended* do workload) e
  **sem IDE** (`Microsoft.VisualStudio.2022.BuildTools`, não `...Community`).
- A 4ª linha (Windows SDK) é a única que o **check não exige** — ela entra para o verde
  significar capacidade. Se ela for removida, o Gate 3 passa a ser obrigatório como
  contrapeso (e provavelmente falha).
- Exige elevação: 1 UAC (`Start-Process -Verb RunAs -Wait`). Medido: ~9 min, +6,4 GB de disco.

### Gate 3 — Prova de capacidade (E2E real)

```powershell
puro flutter create --platforms=windows e2ewin; cd e2ewin
puro flutter build windows --debug      # esperado: Built build\windows\x64\runner\Debug\<app>.exe
```

Sem este gate, `[✓]` é declaração. Medido: 1.029.632 bytes, exit 0, 2,2 min.
Build dentro de `%TEMP%` emite `warning MSB8029` (dir intermediário sob Temp) — benigno,
mas rode fora de Temp para log limpo.

### Gate 4 — Verificação pela consulta espelhada do validador

Não confie no texto do doctor. Repita a consulta dele e exija os campos:

```powershell
pwsh -NoProfile -File scripts/check-toolchain.ps1        # veredito + campos
```

Exigir `isComplete=True`, `isLaunchable=True` e `rebootRequired` **vazio**. Um doctor verde
com esses campos falsos é gate morto. O script confere em **duas fontes independentes**:
(a) a consulta `vswhere -requires` espelhada e (b) a lista real de pacotes selecionados que o
instalador grava em `C:\ProgramData\Microsoft\VisualStudio\Packages\_Instances\<id>\state.json`
(`selectedPackages`). A (b) responde "o componente está instalado de fato?" sem depender da
semântica de filtro do `vswhere` — e sobrevive a um JSON vazio, que é exatamente como nasce um
gate "verde com nada instalado" (`@($null).Count` é `1` em PowerShell).

### Gate 5 — Delta de auto-start (é isto que responde "vai pesar no boot?")

```powershell
pwsh -NoProfile -File scripts/boot-footprint.ps1 -Snapshot -Path before.json
# ... instale ...
pwsh -NoProfile -File scripts/boot-footprint.ps1 -Snapshot -Path after.json
pwsh -NoProfile -File scripts/boot-footprint.ps1 -Compare -Before before.json -After after.json -FailOnDelta
```

Os 4 mecanismos de auto-start (serviços `Automatic`, tarefas agendadas, pasta `Startup`,
chaves `Run`) são **enumeráveis** — logo o delta prova o footprint de boot **sem reboot**.
Gate = delta zero nos 4. Medido no Build Tools: **0** em todos; nasce 1 serviço
(`VSStandardCollectorService150`) mas em `Manual`/`Stopped` — **não** é falha, e deve ser
reportado ao usuário para ele não se surpreender no `services.msc`.

## Armadilhas (todas medidas)

| Armadilha | Efeito |
|---|---|
| Assumir que o workload sozinho satisfaz | `VC.Tools.x86.x64` e `VC.CMake.Project` são *Recommended* → segue vermelho |
| `Component.Windows10SDK` | É o **Universal CRT**, não o Windows SDK |
| Concluir que o SDK é exigido pelo check | Não está no `-requires`; ele é dependência de **build** |
| Stub de `vswhere.exe` / chave de registro à mão | Gate verde com capacidade morta — pior que vermelho honesto |
| Usar `flutter doctor` como gate de CI | Exit code é `0` **mesmo** com `[✗]` |
| Caractere não-ASCII em `.ps1` (PS 5.1, UTF-8 sem BOM) | Bytes viram lixo e o **log mente** (ex.: veredito "PASS" corrompido) — script deve ser só-ASCII |
| Medir "leveza" por espaço em disco | São eixos distintos: o toolchain custa **disco (~6,4 GB)** e **0** de boot/RAM |

## Reverter

Ordem e resíduo medidos: ver `references/visual-studio-check.md` §Reverter. O produto **não**
remove o Windows SDK (dezenas de MSIs independentes) — exige umbrella do SDK, depois
`msiexec /x`, com gate por código de produto da ARP antes de tocar em `ProgramData\Package Cache`.

## Referências

- `references/visual-studio-check.md` — contrato do check (com as linhas do validador),
  instalação cirúrgica, verificação espelhada, prova E2E e o caminho de reversão.
- `references/boot-footprint-gate.md` — os 4 mecanismos de auto-start, como interpretar o
  delta e por que não é preciso reboot.
- Fatos por stack (mais profundos, carregar sob demanda):
  `~/.agents/rules/topics/visual-studio.md` e `~/.agents/rules/topics/flutter.md`
  (doctor multi-versão, PATH dinâmico do Puro, alerta de outras instalações).
