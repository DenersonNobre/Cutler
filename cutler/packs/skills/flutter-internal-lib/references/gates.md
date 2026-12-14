# Gates de higiene (consumidor) e prova negativa

Profundidade para a seção "Gates" do SKILL.md. Enforcement mínimo sem CI —
cada gate é barato (leitura de string + um `git ls-remote`) e **cada um tem
prova negativa versionada**: uma fixture corrompida que faz o gate falhar,
commitada, para que "0 erros" signifique "o gate consegue falhar".

## 1. Identidade da tag (`scripts/check-tag-identity.ps1`)

O `resolved-ref` do lock grava o SHA do **objeto-tag anotado**; o
`git ls-remote --tags` devolve duas linhas por tag — a linha da tag
(`refs/tags/vX`) e a linha peelada (`refs/tags/vX^{}`, que aponta para o
commit). Comparar contra a linha peelada compara o valor errado e o gate
"falha" mesmo com tudo certo (ou pior, passa na comparação errada).

```powershell
# Checagem real (lock no CWD):
pwsh -File scripts/check-tag-identity.ps1 -LibName <lib>

# Prova negativa sem rede (fixtures embutidas):
pwsh -File scripts/check-tag-identity.ps1 -SelfTest

# Saída estruturada:
pwsh -File scripts/check-tag-identity.ps1 -LibName <lib> -Json
```

Exit codes: `0` = confere; `1` = divergente/tag ausente; `2` = uso/IO (lock
inexistente, lib fora do lock, `git` indisponível).

## 2. Higiene do lock

Procurar no `pubspec.lock` **por campo, não por substring**:

- `source: path` em qualquer dep = fail (dep local vazou para o lock).
- `url:` com `file:` ou drive local (`[A-Za-z]:`) em dep `source: git` = fail
  (lock gravado com o transporte do override local).

Armadilha: o descritor do git **contém `path: "."`** (campo legítimo da
descrição) — um `grep 'path:'` acusa falso positivo em todo lock com dep git.
Por isso a checagem é por `source: path` (linha de 4 espaços sob o pacote) e
não por substring `path:`.

O CI faz a mesma leitura sobre `git show HEAD:pubspec.lock` (template
`ci-app.yml`), porque o workspace pode carregar override local legítimo.

## 3. Env pinado

`puro flutter --version` x o conteúdo do `.puro.json` (`env: vX-Y-Z` →
`X.Y.Z`). O `flutter` do PATH ignora o pin do projeto (shim fixa outro env) —
rodar gate com `flutter` nu mede o env errado.

## 4. Override ausente no CI

`test ! -f pubspec_overrides.yaml` — o arquivo é gitignored por design; se
aparece num checkout de CI, alguém o commitou (ou o workspace o gerou) e a
resolução não foi contra o remoto canônico.

## Ciclo do override local (upgrade/release)

```
remover pubspec_overrides.yaml
  → puro flutter pub get          # lock volta à URL canônica do remoto
  → gates (identidade, higiene, env)
  → commit pubspec.yaml + pubspec.lock
  → recriar override (gitignored) para trabalho offline
```

Enquanto o override está ativo, `pub get` regrava o lock com a URL local —
**nunca commitar nesse estado**: clone/CI sem aquele caminho quebra longe da
causa, e na mesma rede pode seguir verde e mascarar o problema. Em clone novo
o arquivo não existe (gitignored) — recriar do zero quando precisar.

## Prova negativa do conjunto

Para cada gate, manter fixture que o derrube (ex.: lock com
`resolved-ref` apontando para o commit peelado; lock com `url: "file:///..."`)
e um modo `--SelfTest`/`-SelfTest` que:
1. aplica a fixture,
2. exige exit != 0,
3. restaura o baseline.

Sem isso, "gate verde" e "gate nunca executado" são indistinguíveis.
