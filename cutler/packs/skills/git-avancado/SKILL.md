---
name: git-avancado
description: >
  Use when working with complex Git workflows: multi-remote sync (Gitea + GitHub),
  skip-worktree vs assume-unchanged, lockfile management, restore scripts, filter-repo,
  conventional commits enforcement, or diagnosing branch divergence after PR merges.
  Covers Windows-specific gotchas (CRLF, junction paths, PowerShell quoting).
---

# Git Avançado — Patterns & Gotchas

## When to Use

- Sincronizando entre dois remotes (Gitea + GitHub) combranches protegidas.
- Gerenciando arquivos de lock que mudam entre máquinas (`.skill-lock.json`).
- Limpando histórico com `git filter-repo` ( remover secrets, blobs grandes).
- Diagnosticando branch órfã após merge de PR.
- Enforcing conventional commits em pipelines.

## Multi-Remote Sync

### Setup

```bash
# Dois remotes (ex: repositório corporativo/privado + mirror externo)
git remote add origin https://git.exemplo.com/<usuario>/<repositorio>.git
git remote add mirror https://github.com/<usuario>/<repositorio>.git

# Push para ambos
git push origin main
git push mirror main
```

### Fluxo de Trabalho

```
local → commit → push origin → push github
                ↓
         Gitea Actions (CI)
```

**Regra:** sempre push para AMBOS os remotes no mesmo commit. Nunca deixar um remote desatualizado.

### Fetch de Todos os Remotes

```bash
# Buscar de todos os remotes
git fetch --all

# Verificar divergência
git log --oneline origin/main..github/main
git log --oneline github/main..origin/main
```

## skip-worktree vs assume-unchanged

### skip-worktree (recomendado)

```bash
# Ativar skip-worktree
git update-index --skip-worktree arquivo.json

# Desativar
git update-index --no-skip-worktree arquivo.json

# Verificar estado
git ls-files -v | grep "^S"
```

**Usar para:** arquivos que mudam entre máquinas mas devem ser ignorados (`.skill-lock.json`, `lastSelectedAgents`).

### assume-unchanged

```bash
# Ativar
git update-index --assume-unchanged arquivo.json

# Desativar
git update-index --no-assume-unchanged arquivo.json

# Verificar estado
git ls-files -v | grep "^h"
```

**Diferença:** `skip-worktree` prioriza o arquivo local (ignora mudanças do repo). `assume-unchanged` assume que o arquivo não mudou (pode causar conflitos).

### Regra de Ouro

**Usar `skip-worktree` para arquivos de config local.** Nunca `assume-unchanged` para arquivos que podem mudar no repo.

## Lockfile Management

### Padrão

```json
// agents/.skill-lock.json
{
  "lastUpdated": "2026-08-29T12:00:00Z",
  "skills": {
    "exemplo-skill": { "version": "1.0.0", "lastUsed": "2026-08-29" }
  }
}
```

### skip-worktree para Lockfiles

```bash
# Este arquivo muda entre máquinas — usar skip-worktree
git update-index --skip-worktree agents/.skill-lock.json
```

## filter-repo (limpeza de histórico)

### Remover Secrets

```bash
# Remover arquivo do histórico inteiro
git filter-repo --invert-paths --path .env --path credentials.json

# ADICIONAR remote após filter-repo (remove remote automaticamente)
git remote add origin https://git.exemplo.com/<usuario>/<repositorio>.git
git push origin main --all
```

### Remover Blobs Grandes

```bash
# Encontrar arquivos grandes
git rev-list --objects --all | \
  git cat-file --batch-check='%(objecttype) %(objectsize) %(rest)' | \
  awk '/^blob/ {print $2, $3}' | sort -rn | head -20

# Remover arquivo específico
git filter-repo --invert-paths --path bin/large-file.exe
```

### Precauções

1. **Backup ANTES de filter-repo:** `git branch backup-pre-cleanup`
2. **filter-repo remove remote** — re-adicionar após o filtro
3. **Force push necessário:** `git push origin main --all --force`
4. **Colaboradores devem re-clone** após filter-repo

## Branch Divergence (pós-merge de PR)

### Sintoma

`git status` mostra commits que deveriam estar na branch errada, ou `git log` mostra commits duplicados.

### Diagnóstico

```bash
# Verificar branch atual
git branch --show-current

# Verificar se há commits órfãos
git log --oneline --graph --all | head -20

# Verificar divergência
git log --oneline origin/main..HEAD
git log --oneline HEAD..origin/main
```

### Fix

```bash
# Mover commits para branch correta
git checkout develop
git reset --hard origin/develop
git cherry-pick <sha-commit>
```

## Conventional Commits

### Padrão

```
<type>(<scope>): <description>

[optional body]

[optional footer]
```

### Types

| Type | Uso |
|------|-----|
| `feat` | Nova feature |
| `fix` | Bug fix |
| `refactor` | Refatoração sem mudança de comportamento |
| `docs` | Documentação |
| `test` | Testes |
| `chore` | Manutenção, deps, CI |
| `perf` | Melhoria de performance |
| `ci` | Mudanças em CI/CD |

### Exemplos

```
feat(auth): add JWT refresh token rotation
fix(db): resolve foreign key constraint on session creation
refactor(api): extract validation middleware
docs(readme): update installation steps
test(gemini): add eval test cases for API validation
chore(deps): update vitest to 4.1.10
```

## Windows-Specific Gotchas

### CRLF vs LF

```bash
# Forçar LF (recomendado para cross-platform)
git config --global core.autocrlf input

# Verificar arquivos CRLF
git ls-files --eol | grep "wrlf"
```

### Junction Paths

```bash
# Git ignora junctions por padrão
# Se precisar versionar conteúdo de junction:
git -C /path/to/target add .

# Nunca usar git add na junction em si
```

### PowerShell Quoting

```bash
# ERRADO — PowerShell expande $()
git commit -m "feat: add $(Platform) support"

# CORRETO — usar arquivo de mensagem
git commit -F message.txt

# OU — sem $()
git commit -m "feat: add Platform support"
```

## Diagnóstico Rápido

```bash
pwsh -NoProfile -File ./scripts/test-git-advanced.ps1
pwsh -NoProfile -File ./scripts/test-git-advanced.ps1 -RepoPath "./MeuProjeto"
```

Ou manualmente:

## Troubleshooting

| Erro | Causa | Fix |
|------|-------|-----|
| ` Permission denied (publickey)` | SSH key não configurada | Usar HTTPS com token ou configurar SSH |
| `fatal: refusing to merge unrelated histories` | Branches sem ancestral comum | `git merge --allow-unrelated-histories` |
| `error: pathspec '...' did not match` | Arquivo não existe ou branch errada | Verificar `git status`, checkout branch correta |
| `hint: Could not resolver HEAD` | Reference dangling | `git symbolic-ref HEAD refs/heads/main` |
| `fatal: destination path already exists` | Diretório não vazio | `git clone` em diretório vazio ou `--force` |
