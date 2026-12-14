# Tópico: DevSecOps (Zero Custo & Zero SaaS Terceiro)

Diretivas de segurança contínua para projetos no ecossistema Oráculo, desenhadas para **dev solo e times enxutos** sem depender de SaaS pago ou ferramentas proprietárias externas.

## 1. Camada Local Determinística (Pre-Commit — R$ 0)

Revisão por LLM (`/security` e `/review`) é **probabilística**; segredos e arquivos sensíveis exigem bloqueio determinístico antes do commit:

- **`scripts/gates/gate-secrets.ps1`**: roda em PowerShell puro + `git` (zero binários externos) no `pre-commit`:
  - Bloqueia `.env` (exceto `.env.example`, `.env.sample`, `.env.template`), `*.pem`, `*.key`, `*.p12`, `*.pfx`, `id_rsa`, `id_ed25519`, `htpasswd`.
  - Bloqueia chaves privadas PEM, tokens (`ghp_`, `github_pat_`, `glpat-`, `AKIA`, `AIza`, `xox*`) e atribuições hardcoded suspeitas nas linhas adicionadas.
  - Nunca imprime o valor do segredo no log; falso positivo em fixture usa `# sec:allow-false-positive`.
- **Anti-loop e integridade de pipeline**: `gate-autopilot-security.ps1` garante que o Gate 2.5 (`/security`) não seja removido dos contratos de `/autopilot`.

## 2. Gates de Pipeline (Shift-Left & Shift-Right)

- **Gate 2.5 (`/security`, pré-Coder)**: obrigatório quando o UC toca auth/sessão, upload, webhook, CORS, shell, PII/LGPD, rede externa ou adiciona dependência/plugin/MCP/imagem. Gera invariantes `INV-SEC-XX` e exige registro `INVOKED` ou `PULADO` no `UC-CURRENT.md`.
- **Gate 3 (`/review`, estático)**: audita `git diff` contra **OWASP Top 10**, secrets e resiliência (timeout + retry/backoff em rede externa).
- **Gate 5 (`/devops`, CI)**: valida build estéril + auditoria nativa da stack.

## 3. Auditoria Nativa por Stack (Zero Terceiros no CI)

Preferir auditores oficiais da própria linguagem antes de adicionar ferramentas externas:

| Stack | Comando Nativo (CI / Local) | O que cobre |
| --- | --- | --- |
| **Go** | `go vet ./...` e `govulncheck ./...` | Análise estática + CVEs conhecidas na árvore de dependências |
| **Dart / Flutter** | `flutter analyze` / `dart analyze`; `dart pub audit` (quando disponível) ou `flutter pub outdated --json` + `osv-scanner scan source -L pubspec.lock` | Lint estrito + CVEs/advisories de dependências; pinar versão do scanner no CI e falhar se scanner obrigatório ausente |
| **Node / TS** | `npm audit --omit=dev --audit-level=high` | CVEs de produção no `package-lock.json` |
| **Python** | `ruff check --select S` (regras Bandit) / `pip-audit` | Padrões inseguros no código + CVEs |
| **Docker** | `.dockerignore` na raiz, `USER` não-root, tag pinada | Evita vazamento de `.git`/`.env` na imagem e drift de `:latest` |

## 4. GitHub Free vs Gitea Self-Hosted (Dev Solo)

- **GitHub Free**: habilitar **Dependabot alerts** e **Secret Scanning / Push Protection** (gratuitos e nativos, sem SaaS externo).
- **Gitea Self-Hosted**: como o Gitea não traz Dependabot nem Secret Scanning nativos, compensar rodando `gate-secrets.ps1` localmente e a auditoria nativa da stack (seção 3) no `ci.yaml` do `act_runner`.

## 5. Binários OSS Opcionais (100% Offline, se o projeto exigir)

Se o projeto precisar de varredura de histórico Git, SBOM ou SAST profundo sem enviar código para fora:

- **Secrets no histórico**: `gitleaks detect --no-git` / `gitleaks git` (binário Go único, MIT).
- **CVEs / SBOM / Container**: `osv-scanner` ou `trivy` (Apache 2.0). No CI, instalar binário por release pinado (ex.: asset `osv-scanner_linux_amd64` da tag versionada), não por URL de script não verificada; tornar ausência fatal quando o gate for obrigatório.
- **SAST multi-linguagem**: `semgrep` CLI OSS (LGPL-2.1).
