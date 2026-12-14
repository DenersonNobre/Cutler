---
name: fpc-runtime-debugging
description: >
  Diagnosticar crashes de runtime em aplicações Free Pascal / Lazarus — stack
  overflow (EStackOverflow), recursão infinita, access violations e crashes que
  só aparecem quando a unit é compilada separadamente. Use quando um programa
  FPC compila mas falha em execução e a causa não é erro de compilação:
  identifique a função auto-recursiva via listing assembly -al (scripts/
  fpc-find-selfrecursion.ps1), aplique o fix de método de classe que oculta o
  built-in (System.Length/Copy/Str), evite a armadilha do probe diferencial e
  registre/corrija a causa raiz no LEARNINGS do projeto.
---

# Debug de Crashes de Runtime em Free Pascal / Lazarus

Guia para diagnosticar falhas de **execução** (não de compilação) em programas
FPC/Lazarus: `EStackOverflow`, recursão infinita, `EAccessViolation`, e crashes
intermitentes que "só aparecem quando a unit é compilada separada".

O gatilho típico desta skill: o código compila, mas explode em runtime de forma
não-óbvia — e o stack trace não aponta a causa real.

---

## 1. Quando usar

- Programa FPC/Lazarus compila, mas `EStackOverflow` ou recursão infinita em runtime.
- Crash que **muda de função** quando se mexe em código não relacionado (sintoma de
  layout/otimização, não de lógica).
- Comportamento diferente ao compilar a mesma função como unit separada vs. inline num program.
- Suspeita de "operator overloads recursivos" de `Variant` (na maioria das vezes **não** é isso — ver §2.4).

Não usar para: erros de compilação (isso é `lazarus-ide`), vazamentos de memória
(Heaptrc — ver `lazarus-ide`), ou lógica de negócio sem crash.

## 2. Fluxo de diagnóstico

### 2.1 Reproduzir de forma mínima

1. Isole a chamada que crasha num program mínimo (probe) que invoque o código real
   (a unit compilada, via `-Fu` para o diretório de `.ppu`).
2. Reduza a entrada até o mínimo (ex.: `Capitalize('hello')`).
3. Se o crash **migra** de função ao comentar linhas, é sinal forte de recursão
   oculta, não de um operador mal-comportado.

### 2.2 Sondas diferenciais — e a armadilha

- Compilar o MESMO código inline num `program` e ver que NÃO crasha **não prova**
  que "unit separada quebra o operador". Prova apenas que a classe/método não
  foi compilado naquele program.
- Use o diferencial só para confirmar que a unit compilada é o gatilho, e **siga
  para o assembly** (§2.3). Não pare no diferencial.

### 2.3 Achar a auto-recursão via listing assembly (-al)

O FPC gera o listing assembler com `-al`. Uma função que **se chama a si mesma**
é a assinatura de recursão infinita → stack overflow.

1. Compile a unit isolada com `-al`:

   ```powershell
   fpc -al -FU<dir-de-saida> -FE<dir-de-saida> <Unit.pas>
   ```

2. No `<Unit>.s` gerado, para cada função global (`.globl <LABEL>`), procure
   `call <LABEL>` dentro do próprio corpo:

   ```powershell
   # ex.: procurar uma auto-chamada
   rg "call\s+BREEZE\.FILTERS\$_...LENGTH" Breeze.Filters.s
   ```

3. Alternativa automatizada — o script desta skill:

   ```powershell
   scripts/fpc-find-selfrecursion.ps1 -UnitPath <Unit.pas> [-UnitPaths <ppu-dirs>] [-FpcPath <fpc.exe>]
   ```

   Saída JSON em stdout com `self_recursive_functions` (função + nº de call sites).

### 2.4 Causas raiz comuns

- **Método de classe oculta o built-in (mais comum)**: um método de classe com
  nome de built-in (`Length`, `Copy`, `Str`, `Value`, `UpCase`, ...) sombreia o
  built-in **dentro do escopo da própria classe**. `Length(S)` dentro de
  `TBreezeFilters.Length` resolve para o MÉTODO, não para `System.Length` →
  auto-recursão. Fix: qualificar `System.Length(S)` (e em todos os pontos que
  usavam o built-in desqualificado dentro da classe).
- **Conversões de `Variant`**: sondas em FPC 3.2.2 objfpc mostram que
  `String(Variant)`, `Variant + Variant`, `Variant > Variant`, `Variant = String`
  **NÃO estouram**. Não culpe os operadores antes de checar sombreamento de
  built-in (a teoria errada custa sessões de debug).
- **Ainda assim, boa prática**: para extrair string de Variant use `VarToStr`/
  `VarType`/conversões tipadas, não casts `String(Variant)` — mais claro, sem
  conversões implícitas.

### 2.5 Aplicar o fix e verificar

1. Qualifique o built-in com `System.` onde a intenção for o built-in.
2. Recompile a unit e **rode o probe** (não só o `build` — compilar ≠ passar).
3. Se a suíte do projeto existir, rode-a (ex.: `build.cmd` + `build.tests.cmd`).

### 2.6 Registrar / corrigir o registro

- Se a causa real **contradiz** um registro anterior (LEARNINGS/topics/global),
  **corrija o registro no mesmo commit** — nunca deixe teoria errada em pé.
- Destinos (regra de ouro): específico do repo → `LEARNINGS.md` do projeto;
  transversal FPC → `topics/lazarus.md`; disciplina universal de confiança em
  documentação → `global_learnings.md`.

## 3. Script disponível

- **`scripts/fpc-find-selfrecursion.ps1`** — compila uma unit com `-al` e lista as
  funções auto-recursivas. Uso: `-UnitPath <unit>` (obrigatório), `-UnitPaths`
  (paths de `.ppu` de packages), `-FpcPath`, `-OutputDir`, `-KeepListing`, `-Help`.
  JSON em stdout, diagnóstico em stderr. Exit codes: 0 ok, 1 compile falhou,
  2 sem listing, 3 fpc não achado, 4 unit não achada, 5 argumento ausente.

## 4. Gotchas

- O listing `.s` só é gerado quando a unit **compila com sucesso** com `-al` —
  se a unit depende de `.ppu` de packages, passe `-Fu` para cada `lib` dir.
- O nome do listing é `<basename>.s` (ex.: `Breeze.Filters.pas` → `Breeze.Filters.s`).
- `.globl` marca as funções exportadas; os helpers `_fin`/`_sel` internos podem
  chamar o mesmo label — o alvo da auto-recursão é sempre um `.globl`.
- Testes que "somem" ao mudar o layout de código = recursão por sombreamento;
  `-O2` não "conserta" (a chamada recursiva permanece no código gerado).

## 5. Caso real (2026-09-10)

- Sintoma: métodos de classe de uma unit de filtros (`Length/Capitalize/Reverse/Truncate`) lançavam
  `EStackOverflow`; teoria inicial era "operator overloads recursivos de Variant".
- Sondas isoladas refutaram a teoria. O assembly `-al` mostrou `CAPITALIZE` fazendo
  `call BREEZE.FILTERS$_$..._LENGTH$VARIANT$$VARIANT` - o `Length(S)` interno
  resolvia para o método da classe, não para o built-in.
- Fix: `System.Length(...)` nos 4 métodos. Filtros reativados, suíte 179/179.
- Detalhe completo: `references/case-shadowing.md`.

## 6. Checklist

- [ ] Reproduziu com chamada mínima contra a unit compilada?
- [ ] Verificou no listing `-al` qual função faz `call <próprio label>` (script ou manual)?
- [ ] Causa é sombreamento de built-in por método de classe? Qualificou com `System.`?
- [ ] Descartou a teoria de "Variant recursivo" só após evidência de assembly?
- [ ] Recompilou a unit E rodou o probe/suíte (não só `build`)?
- [ ] Corrigiu registros de conhecimento (LEARNINGS/topics) se a causa real divergia?