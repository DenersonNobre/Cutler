---
name: opencode-cli-discovery
description: >
  Use when you must introspect the locally installed opencode CLI instead of trusting docs or
  memory: finding the real opencode.exe behind the PATH shim (so Start-Process and binary
  lookups work), listing the agents/subagents actually registered (opencode debug agents, which
  replaced the removed `agent list`), listing models, or locating config/data/cache/state paths.
  Also use when a persona or subagent_type is rejected as "not a valid agent type" and you need to
  know which agents the loader really registered (a duplicated frontmatter key or a missing `mode`
  makes the persona silently disappear or register as `primary`), when a new agent only works after
  a reload, when a health/CI check that shells out to a CLI fails only from certain working
  directories, or when you must prove such a check really fails (negative control).
  Windows/PowerShell specifics included.
---

# opencode CLI — Descoberta e Gate

Descobrir e **provar** a superfície real do CLI do opencode instalado, em vez de confiar na doc.
Os números e defeitos abaixo foram medidos neste ambiente (opencode v2.0.32, Windows).

## When to Use

- Precisar do **caminho real** do executável: `Start-Process`, gate que procura binário, script
  que chama o CLI.
- Confirmar **quais agentes/subagentes existem de fato** antes de invocar `subagent_type`.
- Construir ou consertar **gate de sanidade** sobre o CLI (health check, `pre-commit`, CI).
- "Editei a persona e não mudou nada" ou `Unknown agent type: X is not a valid agent type`.

## Passo 1 — Resolver o executável real (o PATH mente)

`Get-Command opencode` costuma devolver o **shim** do npm (`.ps1`/`.cmd`), não o `.exe` —
`Start-Process -FilePath "opencode"` falha com "não é um app Win32 válido", e gate que procura
binário não encontra nada.

O binário real fica **ao lado do shim** e o **nome do pacote já mudou** com o tempo
(`@opencode-ai/cli` → `@opencode/cli`; `opencode-ai/bin` segue válido como legado). Logo:
**derive do próprio shim, não decore o caminho** — o `.ps1` cita `$basedir`, o `.cmd` cita `%dp0%`.

```powershell
# resolve + versao + agentes + modelos, tudo em JSON (roda de qualquer diretorio)
pwsh -NoProfile -File scripts/show-opencode-surface.ps1
```

## Passo 2 — Enumerar a superfície (JSON, não tabela)

| Comando | Devolve |
|---|---|
| `opencode debug agents` | **JSON puro**: array com `id`, `name`, `mode`, `hidden`, `permissions` |
| `opencode debug config` | fontes de configuração resolvidas |
| `opencode debug paths` | data / config / cache / state |
| `opencode models` | catálogo de modelos (linhas `provider/model`) |
| `opencode --version` | versão — confira **antes** de culpar payload ou config |

Medido: 15 agentes (12 visíveis + 3 internos `compaction`/`summary`/`title`), 92 modelos.
Filtre `hidden` para separar os internos dos seus.

## Passo 3 — Registro vs boot (por que "corrigi e não funcionou")

O registro de agentes é carregado no **boot do servidor**. Corrigir o arquivo de uma persona
**não** faz a sessão corrente reconhecer aquele `subagent_type`. Antes de caçar outro culpado:
verifique num **processo novo** (`opencode debug agents`) e só então reinicie a sessão.

## Gotchas

- **Os dois modos de falha silenciosos que produzem `Unknown agent type`** (ambos medidos por
  mutação controlada na pasta de agentes, com limpeza verificada):
  1. **Chave YAML duplicada no frontmatter** ⇒ o parser estrito descarta o frontmatter inteiro e o
     agente **não existe** no loader — sem erro, sem warning (o arquivo está no disco e ausente da
     listagem). Duplicar uma chave no mapa de permissão (ex.: `"*"` no topo e no fim) basta.
  2. **`mode` ausente** ⇒ a persona é registrada como **`primary`**, e o `task` só enxerga
     subagentes (medido: sem `mode` → `primary`; com `mode: subagent` → `subagent`).
  Pior: pela primeira causa, com registro parcial, o fallback observado foi o **permissivo**, não
  o seguro.
- **O `id` do registro é o nome do ARQUIVO**, não o campo `name:` do frontmatter (medido: arquivo
  com `name` divergente é registrado apenas pelo nome do arquivo). É por esse id que o `task`
  procura.
- **Detecte duplicata contando no TEXTO (linha), nunca no objeto já parseado** — um dict
  normalizado nunca acusa duplicata. Não reimplemente o detector: os dois modos de falha acima já
  têm gate estático versionado (ver Referências).
- **"O arquivo existe" não é "o agente carrega".** Listar os agentes registrados é parte do gate de
  qualquer persona nova.
- **`opencode agent list` foi removido no V2** — responde `Unexpected positional argument: "list"`.
  Um gate que dependia dele morre em silêncio: o sintoma não é "agente quebrado", é ferramenta fora
  de versão.
- **Sonda de sanidade (`-h` → exit 0..2) precisa de CWD fixado.** Binário que resolve o repo pelo
  diretório atual mede o **CWD do chamador**: medido `claims -h` = **5** fora de repo git e **1**
  dentro dele, o que fazia o mesmo script de health acusar "não executa" para um binário perfeito
  (`Erros: 1` → `0` ao fixar). O gate **passa quando o hook roda** (hooks rodam na raiz) e **falha
  quando o humano roda** de outro diretório. Fix: `Push-Location <repo>` em volta da sonda e
  `$LASTEXITCODE` capturado **antes** do `Pop-Location`. **Invariante (2026-11-02)**: `-h` é o
  contrato de **CLI de flags** — servidor stdio (fachada MCP) lê stdin e, com EOF, sai 0 sem
  imprimir nada, então a mesma sonda o reprova como morto com o recurso vivo. A sonda tem de
  exercitar a interface **daquele** binário: família declarada pelo próprio tool (marcador
  `.stdio-server` no diretório do módulo → `initialize` no stdin, exigindo `protocolVersion`).
- **Gate que invoca CLI caro não roda em todo commit.** Medido: ~45s por listagem de agentes +
  `opencode models`. No `pre-commit`, condicione o gate pelos paths que ele governa
  (`git diff --cached --name-only`); a verificação completa fica no health check.
- **Catálogo de modelos ≠ capacidade.** ID listado pode ser recusado em runtime
  (`Model X is not supported`) ou simplesmente não responder (tier free). Prove com um **token não
  adivinhável** (o modelo não pode acertar o valor) antes de fixar `model:` em qualquer persona.
- **stderr de processo nativo no Windows volta como `NativeCommandError`** ao chamador. Script de
  diagnóstico que escreve em stderr polui o transcript com um bloco de erro que parece falha do
  script: mande o rastro para `Write-Verbose` e para um campo `diagnostics` do JSON.

## Provar que o gate falha (controle negativo)

Um check que nunca falhou nunca foi exercitado. O harness:

1. **Mute o artefato REAL** (não um clone) e exija `exit != 0`.
2. **Restaure em `finally`** (`git checkout --`) e revalide o baseline verde.
3. **Cópia fiel**: se você "conserta" o repro enquanto monta o teste, o repro passa e o defeito real
   fica sem prova.
4. **Checks independentes**: se o gate faz `continue` no primeiro erro, os checks seguintes da MESMA
   classe nunca rodam — "existe no disco" e "frontmatter válido" precisam ser checks separados,
   porque é a **combinação** deles que produz o bug silencioso.
5. **Versionado**: harness que roda só em `%TEMP%` não é evidência. Métrica auto-reportada pelo autor
   da mudança não é falsável por terceiro — publique **a lista** de mutações, não a contagem.

## Validation

```powershell
$exe = (pwsh -NoProfile -File scripts/show-opencode-surface.ps1 | ConvertFrom-Json).cli.path

& $exe --version                                     # 1. executavel real responde
& $exe debug agents                                  # 2. JSON dos agentes registrados
& $exe debug agents | ConvertFrom-Json |
    Where-Object { $_.id -eq 'minha-persona' }       # 3. em PROCESSO NOVO, nao na sessao corrente

# 4. o gate do projeto passa da raiz E de outro diretorio (senao ele mede o CWD do chamador)
```

## Referências

- `scripts/show-opencode-surface.ps1` — superfície real em JSON (exe, versão, agentes, modelos).
- `evals/evals.json` — casos de teste desta skill.
- Gate estático das personas (registro no loader, `mode` válido, chave duplicada, modelo pinado
  conhecido) no repo de oraculo: `tools/gate-personas/`. Não reimplemente o detector.
- Prova negativa do gate de frontmatter das skills: `scripts/test-gate-skill-provenance.ps1`.
