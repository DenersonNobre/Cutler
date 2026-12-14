---
name: devops-ci-cd
description: Use when setting up, operating, or troubleshooting a self-hosted CI/CD and Docker devops stack based on Gitea (Gitea Actions + act_runner), Traefik reverse proxy, a private container registry, and Portainer. Covers compose setup, runner networking, private repo clones, secrets/tokens, status querying via the SQLite DB, and pipeline YAML conventions. Supplements agents/rules/global_learnings.md (which holds the transversal facts).
---

# Devops CI/CD Stack (Gitea Actions + Traefik + Registry)

## Purpose

Define and operate a self-hosted devops stack built around **Gitea** as the code host, its
built-in **Gitea Actions** (via `act_runner`) as the CI runner, **Traefik** as reverse proxy,
**registry** as a private container registry, and **Portainer** for Docker management. The
stack is defined in a `docker-compose.yml` at the repo's `docker/` layout — the compose file
is the canonical, machine-executed policy.

## Stack Bring-Up Checklist

- [ ] `.env` configured with `GITEA_RUNNER_REGISTRATION_TOKEN`, DB passwords, registry auth
- [ ] `docker network ls` confirms network name matches `container.network` in runner config
- [ ] Runner labels match job `runs-on:` values (verify with `docker exec devops-act_runner cat /data/.runner`)
- [ ] `docker compose ps` shows all services healthy
- [ ] Traefik can reach Gitea: `curl -H "Host: gitea.lan" http://localhost:8000/` returns HTML

## Core Workflow

### 1. Stack shape (docker-compose services & ports)

The running stack (see `config/` snippets in this skill and the `docker/docker-compose.yml`):

- `traefik` (traefik:v3.1.0) — reverse proxy on host port 80, own network `devops`.
- `gitea` (gitea/gitea:1.22) — SQLite3 backend, DOMAIN `gitea.lan`, ROOT_URL `http://gitea.lan`, Actions `ENABLED=true`. Ports: internal 3000; published via Traefik rule.
- `act-runner` (gitea/act_runner:0.6.1) — registers to Gitea at internal `http://gitea:3000`; needs `GITEA_RUNNER_REGISTRATION_TOKEN`. Mounts `/data/config.yaml` (read-only) + `/var/run/docker.sock`. Labels env e.g. `ubuntu-latest:docker://node:20-bullseye`.
- `registry` (registry:2) — private registry with HTTP basic auth via `/auth/htpasswd`; `REGISTRY_STORAGE_DELETE_ENABLED=true`.
- `portainer` (portainer/portainer-ce:latest) — UI bound to the docker socket.
- Network `devops` (bridge). Runner containers attach to it so they can `docker network dev` resolve services by name.

## Catches (critical operational knowledge)

- **Job containers don't see stack internals by default.** The runner uses an ephemeral
  network. `actions/checkout@v4` fails with `Could not resolve host: gitea`. Fix: runner
  config.yml with `container.network: <compose_network>` (e.g. `devops_devops`, confirm with
  `docker network ls`), mount to `/data/config.yml`, and force the entrypoint to use it via
  env `CONFIG_FILE` (the `gitea/act_runner` `run.sh` respects `$CONFIG_FILE`).
- **Labels drive scheduling**: `GITEA_RUNNER_LABELS` declares label→image mappings (e.g.
  `ubuntu-latest:docker://node:20-bullseye`). A job whose `runs-on:` doesn't match any
  declared label stays pending/never schedules with no visible error. Check real labels with
  `docker exec devops-act_runner cat /data/.runner`.
- **Registration token**: run as non-root — `gitea actions generate-runner-token` (runner
  container) requires `-u 1000`; as root you get "not supposed to be run as root". Store the
  token in `.env` (gitignored), never in source.
- **Private repo clone inside a step**: a manual `git clone http://gitea:3000/Org/<repo>`
  fails in private repos without credentials (`could not read Username ... terminal prompts
  disabled`). Use the runner's automatic clone (`actions/checkout@v4`), which injects the
  Gitea token into the job.
- **Status of runs/tasks**: Gitea 1.22 has NO REST endpoint to list Actions runs/tasks (only
  registration-token, secrets, variables). Authoritative status lives in SQLite `gitea.db`:
  `action_run.status` / `action_task.status` — enum `StatusSuccess=1`, `StatusFailure=2`. Read
  safely: `docker cp devops-gitea:/data/gitea/gitea.db <tmp>` then inspect the copy (never
  edit the live DB).
- **`gitea/upload-artifact@v1` doesn't exist** in `github.com/gitea` ("Repository not found");
  Gitea Actions upload-artifacts are not drop-in GitHub ones — avoid depending on them.

## Code Snippets

### Register runner

```bash
# Generate token (non-root!)
docker exec -u 1000 devops-act_runner gitea actions generate-runner-token

# Verify labels
docker exec devops-act_runner cat /data/.runner
```

### Query run status from SQLite

```bash
# Copy DB out safely
docker cp devops-gitea:/data/gitea/gitea.db /tmp/gitea.db

# Check runs (SQLite)
sqlite3 /tmp/gitea.db "SELECT id, name, status, created FROM action_run ORDER BY created DESC LIMIT 5;"
```

### Create PAT for cross-repo operations

```bash
curl -u <user>:<pass> -X POST http://gitea.lan/api/v1/users/<username>/tokens \
  -H "Content-Type: application/json" \
  -d '{"name":"cross-repo","scopes":["read:repository","write:repository"]}'
```

### Set repo secret for Actions

```bash
curl -u <user>:<pass> -X PUT http://gitea.lan/api/v1/repos/<username>/<repo>/actions/secrets/MY_SECRET \
  -H "Content-Type: application/json" \
  -d '{"encrypted_value":"<sha1_of_secret>"}'
```

## Troubleshooting Flowchart

| Symptom | Diagnose | Fix |
|---------|----------|-----|
| Job stuck pending | Check `runs-on:` matches runner labels | Update labels in `.runner` or `runs-on:` in YAML |
| `Could not resolve host: gitea` | Container not on correct network | Set `container.network` in runner config |
| `could not read Username` | Manual git clone without auth | Use `actions/checkout@v4` instead |
| 403 on org repo creation | `auto_init` missing | Add `"auto_init": true` to API call |
| DB query returns no runs | Wrong DB or stale copy | Re-copy: `docker cp devops-gitea:/data/gitea/gitea.db /tmp/` |

### Diagnostic Script

```bash
pwsh -NoProfile -File ./scripts/diagnose-gitea-runner.ps1
pwsh -NoProfile -File ./scripts/diagnose-gitea-runner.ps1 -GiteaUrl "http://gitea:3000"
```

## Docker Compose conventions & Windows traps

- **Compose V2 prefixes volumes/networks/containers with the compose-folder name** (compose
  in `docker/` → `docker_pgdata`). Fix: `name: "<projeto>"` at the top of `compose.yml`, or
  `COMPOSE_PROJECT_NAME=<app>` in `.env`.
- **Naming**: containers/volumes carry an app prefix (`app-postgres`, `app-pgdata`); never
  generic names (`postgres`, `pgdata`) — they collide across projects on the same host.
- **`internal: true` on a network BLOCKS port publishing on Docker Desktop (Windows)** —
  containers unreachable via `localhost:PORT`; remove it or use the default bridge.
- **Init scripts `/docker-entrypoint-initdb.d/`**: run alphabetically and ONLY on the first
  init of the volume; editing a script doesn't re-run it — reset with
  `docker compose down -v && up`.

## Traefik on Windows Desktop

- **The Docker provider (labels) fails on Windows** — always use the file-based provider
  (`traefik.yml` + `dynamic.yml` with manual routers/services).
- **Occupied ports**: Docker Desktop holds 80, 443, 8080-8082 — map alternatives
  (`8000:80`, `8001:443`, `8002:8080` for the Traefik dashboard).
- **Internal-vs-external DNS**: the internal IP (`gitea:3000`) breaks the OAuth redirect in
  the browser; the external hostname (`gitea.lan`) doesn't resolve inside containers. Fix:
  network aliases on the Traefik container — `aliases: [gitea.lan, drone.lan]` — the hostname
  resolves to Traefik's internal IP and Traefik routes by the `Host:` header.
- `watch: true` on a Windows bind mount fails to detect changes in `dynamic.yml` — a
  `docker restart traefik` reloads it.

## Gitea REST API (for orchestration / scripting)

- Contents URL requires the **owner**: `/api/v1/repos/{owner}/{repo}/contents/<path>` —
  without the `owner` a 404 comes back (via Traefik). Prefer `?ref=<branch>`.
- Auth: HTTP Basic (user:password).
- **Create a token**: `POST /api/v1/users/{username}/tokens` with body
  `{ "name": "...", "scopes": ["write:repository", "write:user"] }`. Scopes needed to create a
  repo inside an org: `write:admin, read:admin, read:organization, write:organization,
  read:repository, write:repository`.
- **Create a repo in an org**: `auto_init: true` is REQUIRED or the Gitea API returns 403;
  use `auto_init: false` when pushing an existing repo. Wrong owner created:
  `DELETE /api/v1/repos/{owner}/{repo}`.
- **Webhook HMAC**: `X-Gitea-Signature` is the HMAC-SHA256 hex digest of the body WITHOUT a
  `sha256=` prefix; the webhook `secret` must match the consumer's `repo_secret`.
- **cache sha is STALE**: for `PUT`, don't reuse the sha from a GET. Send the PUT with
  `"sha": "0"*40`; the 422 response returns the `expected: <real_sha>`; redo PUT with that.
- **Releases as backup of binaries**: deleting a release does NOT delete its tag → orphaned
  tag; re-creating a release with the same tag fails (collision). For periodic backups use a
  **unique tag per run** (`share-backup-<yyyyMMddHHmm>`). Upload asset:
  `POST /releases/{id}/assets?name=<file>` with multipart (`curl.exe -u user:pass -F
  "attachment=@file"`) → 201 + `browser_download_url`. Prune: list by tag prefix, sort desc,
  delete via `DELETE /releases/{id}` (HTTP 204); clean orphan tags via
  `DELETE /repos/{owner}/{repo}/tags/{tag}`.

## Toolchain pinning (avoid CI/agent drift)

- Installing a tool unpinned in a fresh container grabs the latest (e.g. `ruff` 0.16.x) with
  new rules (I001, DTZ...) absent from the local version (0.15.22); local stays green but CI
  fails. Pin exactly as local: `pip install --quiet ruff==0.15.22`.
- **yamllint** (Debian 1.26 / pip 1.35.1) treats `line-length>80`, `new-line-at-end-of-file`,
  and `new-lines`(CRLF) as errors (exit 1); warnings exit 2. Disable these in a
  `.yamllint.yaml` and treat exit 2 as pass. A Windows bind-mounted YAML is CRLF on the job
  host but LF in the git blob — so a locally "wrong" YAML may still pass Linux CI.

## References

- Transversal facts live in `agents/rules/global_learnings.md` (opencode reads it); this skill is the
  procedural layer and points back to it (no duplication).
- The canonical compose lives in `docker/docker-compose.yml` of the project being operated.
