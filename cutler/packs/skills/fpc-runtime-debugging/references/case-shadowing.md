# Caso real: "Variant stack overflow" era shadowing de built-in (2026-09-10)

> Este arquivo é o material de profundidade da skill `fpc-runtime-debugging`
> (progressive disclosure: carregar só quando o contexto do caso real for útil).

## Contexto

Uma biblioteca modular de utilitários em Lazarus/FPC expunha filtros estáticos de
string (`TBreezeFilters.Upper/Lower/Capitalize/Trim/Length/Reverse/...`) com
assinaturas `Variant → Variant`. Os filtros foram removidos da suíte de testes
por causa de um `EStackOverflow` intermitente que "mudava de função".

## Linha do tempo da investigação

1. **Teoria inicial (errada)**: `String(Variant)`, `Variant + Variant`,
   `Variant > Variant` disparam "operator overloads recursivos de Variant" no FPC
   com `{$mode objfpc}`. Essa teoria ficou registrada em LEARNINGS e `topics/lazarus.md`.

2. **Sondas isoladas (refutam a teoria)**: loops de 100 chamadas de
   `String(Variant)`, `Variant + Variant`, `Variant > Variant`, `Variant = String`
   **não estouram** no FPC 3.2.2 objfpc. O `Variant = String` compara valores
   corretamente. Portanto, operadores de Variant não eram a causa.

3. **Diferencial (armadilha)**: o MESMO código inline num `program` (probe)
   **não** reproduzia o crash; só crashava quando `Breeze.Filters` era compilada
   como unit separada (lazbuild ou fpc manual). Isso parecia indicar um problema
   de unit, mas era consequência de a classe ser compilada, não do mecanismo de
   compilação em si.

4. **Layout-dependent**: remover a linha `S[1] := UpCase(S[1])` do `Capitalize`
   "moveu" o overflow para `Length`. `-O2` não resolveu. O overflow era
   determinístico no MESMO endereço repetido (`$000000010005FE85`) — assinatura
   de auto-recursão, não de corrupção.

5. **Assembly `-al` (causa raiz)**: compilar a unit de filtros com `-al` e
   inspecionar o `.s` gerado revelou:

   ```
   CAPITALIZE:
     ...
     call BREEZE.FILTERS$_$TBREEZEFILTERS_$__$$_LENGTH$VARIANT$$VARIANT
   ```

   Ou seja: o `Length(S)` dentro do método de classe `TBreezeFilters.Capitalize`
   resolveu para **`TBreezeFilters.Length`** (que aceita `Variant`), não para o
   built-in `System.Length`. Como `Length` internamente chamava `Length(...)`
   (de novo o método), a cadeia era `Capitalize → Length → Length → ...` —
   recursão infinita → stack overflow.

## Causa raiz

Método de classe com nome de built-in **oculta o built-in dentro do escopo da
classe** no FPC objfpc. `Length` como método da classe de filtros sombreia o
`Length` de `System` para qualquer código dentro da classe (e para chamadores
que usem o método via instância/classe). A auto-recursão era silenciosa: compilava
perfeitamente.

## Fix aplicado

Qualificar o built-in explicitamente nos 4 métodos afetados:

- `TBreezeFilters.Length`: `Result := System.Length(VarToStr(AValue));`
- `TBreezeFilters.Capitalize`: `if System.Length(S) > 0 then`
- `TBreezeFilters.Reverse`: `for I := System.Length(S) downto 1 do`
- `TBreezeFilters.Truncate`: `if System.Length(S) > ALength then`

Resultado: filtros reativados na suíte; 179/179 testes verdes.

## Lições (mapeadas para a skill)

1. **Não fixar teoria antes de isolar a chamada recursiva no assembly** — a teoria
   "Variant recursivo" custou várias sessões de debug errado.
2. **Diferencial unit vs program é armadilha** — não conclui nada sobre o mecanismo;
   a unit compilada contém o que o program inline não tem (a classe).
3. **`-al` + `call <próprio label>` é a prova** — script
   `scripts/fpc-find-selfrecursion.ps1` automatiza.
4. **Corrigir o registro**: LEARNINGS §Variant e `topics/lazarus.md` §9 foram
   corrigidos no mesmo commit do fix — uma causa raiz documentada que se prova
   errada deve ser reescrita, nunca deixada em pé (agentes futuros confiam no arquivo).

## Evidências de apoio

- `fpc -al` na unit de filtros → `.s` com os procs `.globl`/`.seh_proc` e as
  chamadas `call`.
- Probes em `%TEMP%\opencode\` (caprobes*, testu.pas, uprobeb.pas, varstrprobe.pas).
- Commits do caso original: fix, test re-enable, e correção de tópico + disciplina
  de trust calibration.