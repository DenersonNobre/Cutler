# Gate de boot/RAM: delta de auto-start antes/depois

> Responde à pergunta real de quem diz "quero o sistema leve". Não é sobre disco.

## Por que enumerar vale como prova (sem reboot)

No Windows, uma coisa só passa a carregar no boot por **quatro** mecanismos:

1. serviço com `StartMode = Auto` (`Win32_Service`);
2. tarefa agendada (`Get-ScheduledTask` — inclui triggers de logon/boot);
3. item na pasta `Startup` (usuário e `ProgramData`);
4. chave `Run` em `HKCU` / `HKLM` (e `Wow6432Node`).

São conjuntos **finitos e enumeráveis**. Logo o delta antes/depois prova que nada passou a
carregar no boot — **sem precisar reiniciar** a máquina. Reiniciar mediria o mesmo conjunto
com ruído de terceiros.

Nota: `Get-ScheduledTask` lista também tarefas **desabilitadas**; elas não carregam. O gate
é conservador de propósito (acusa tarefa nova de qualquer estado) e cabe ao humano decidir
se uma tarefa nova e desabilitada importa.

## Como rodar

```powershell
pwsh -NoProfile -File scripts/boot-footprint.ps1 -Snapshot -Path before.json
#   ... instale/desinstale o toolchain ...
pwsh -NoProfile -File scripts/boot-footprint.ps1 -Snapshot -Path after.json
pwsh -NoProfile -File scripts/boot-footprint.ps1 -Compare -Before before.json -After after.json -FailOnDelta
```

O snapshot guarda os 4 mecanismos + RAM livre/total, espaço em C:, entradas de
produtos VS/SDK na ARP, os produtos que o `vswhere` enxerga e processos do toolchain.

## Como interpretar

- **PASS**: 0 serviços que viraram `Automatic`, 0 tarefas novas, 0 itens em `Startup`,
  0 chaves `Run` novas. Esses 4 (e só eles) são os mecanismos de auto-start.
- **Serviço novo em `Manual`/`Stopped` NÃO é falha** — ele não inicia no boot. Reporte,
  porque um "serviço novo" assusta no `services.msc`, mas não bloqueie. Medido no Build
  Tools: `VSStandardCollectorService150` nessa condição.
- **Processo do toolchain em memória é INFORMATIVO, não falha** — processo não é mecanismo
  de auto-start. Medido: `vctip` (telemetria do MSVC) sobrevive a um build e reprovaria o
  gate sem que nada carregasse no boot. Se o objetivo for RAM, olhe o número, não o gate.
- **FAIL** = qualquer dos 4 mecanismos com delta > 0. Ação: desinstalar (ver
  `references/visual-studio-check.md` §Reverter) e reportar.
- **RAM livre**: variação de alguns MB entre dois snapshots é **ruído** de terceiros, não
  atribua isso ao toolchain. Com 0 processos residentes, o footprint de RAM do toolchain é
  zero — `cl.exe`/`link.exe` entram na memória só durante a compilação (on-demand).
- **Disco**: use o delta do próprio snapshot para reportar (medido: −6,42 GB). É o eixo em
  que "verde" e "leve" de fato se opõem.

## Por que não confundir os eixos

"Leve" tem duas leituras que apontam para decisões opostas: *disco* (o toolchain custa GB)
e *RAM/boot* (o toolchain custa zero). Pergunte qual é a restrição antes de concluir —
na dúvida, **meça os dois e mostre os dois números**.
