# Tópico: Gitea API + Gitea Actions

## Clone de repos privados

- Clone manual sem credenciais (`git clone http://gitea:3000/<owner>/<repo>`) falha EM repo privado com `could not read Username ... terminal prompts disabled`. Preferir o clone automático do runner (`actions/checkout@v4`), que injeta o token da Gitea no job.
- **`actions/checkout@v4` exige node + git NO CONTAINER do job** (`Cannot find: node in PATH` / `exec node not found`). Container de teste/lint Python (`python:3.13-slim`) não tem node nem git → ou instalar antes (`apt-get install -y git ca-certificates` + nodejs), ou usar **clone manual com o token do job**: `git config --global --add safe.directory '*'` + `git clone --depth 1 --branch ${{ github.ref_name }} http://oauth2:${{ secrets.GITHUB_TOKEN }}@gitea:3000/<owner>/<repo>.git .` — o `GITHUB_TOKEN` injetado autentica com o usuário reservado `oauth2`.
- **Dentro de containers de job, usar o NOME DO SERVIÇO** (`gitea`, `registry`), NUNCA `gitea.lan`/`registry.lan` — os `.lan` resolvem para 127.0.0.1 (hosts do Windows), não para os serviços.

## Ruff no CI

- Instalar `ruff` solto num container novo pega a última (ex. 0.16.x) com regras novas (I001, DTZ...), que não existem na versão local (0.15.22). Quem roda local fica verde, mas o CI reprova.
- Fix: pinar igual ao local: `pip install --quiet ruff==0.15.22`.

## API do Gitea (contents)

- A URL exige o **owner**: `/api/v1/repos/{owner}/{repo}/contents/...` — sem o `owner` dá 404 (traefik). Recomenda-se `?ref=<branch>` explícito.
- Auth: HTTP Basic (usuário: senha).
- **sha em cache é STALE**: para `PUT`, evitar usar o sha do GET — fazer o dance: enviar PUT com `"sha": "0"*40`; o erro 422 devolve o campo `expected: <sha real>`; refazer o PUT com esse sha.

## API do Gitea (criação de repo via API)

- **Org não permite auto-create no push**: `git push origin develop` em repo inexistente numa org dá `403 "Push to create is not enabled for organizations"` — a opção auto-create só vale para user repos. Criar o repo ANTES via API: `POST /api/v1/orgs/{org}/repos` com body `{"name":"<repo>","description":"...","private":true,"auto_init":false,"default_branch":"develop"}` (Basic auth) → 201 + `clone_url`. Verificar existência: `GET /api/v1/orgs/{org}/repos` (lista) ou `GET /repos/search?q=<repo>`.
- **Push de repo com histórico grande estoura o timeout default da tool (120s)**: repo com blobs binários antigos (ex.: `.exe` de 26MB, DLLs de debug) sobe lentamente. Diagnóstico: repo antigo tem `loose` objects grandes (centenas de MB). Fix: retry com timeout explícito (600s+) — o push em si continua após o timeout da primeira tentativa.

## API do Gitea (rename de repo e PAT)

- **Rename**: `PATCH /api/v1/repos/{owner}/{repo}` com body `{"name":"<novo>"}` (Basic auth com
  usuário:senha da conta funciona, não exige token) → devolve `full_name`/`clone_url` novos.
  O Gitea mantém **redirect** da URL antiga, mas é preciso `git remote set-url` em TODOS os
  clones (inclui clones espelho em outro SO) e atualizar as URLs citadas em docs versionados —
  grep por `owner/old-name` nos `.md` antes de considerar pronto. GitHub equivalente:
  `gh repo rename <novo> --repo <owner>/<antigo> --yes` (exit 0 **silencioso** — confirmar com
  `gh repo view <owner>/<novo>`; o rename mantém redirect e o ID/visibilidade).
- **PAT via API**: `POST /api/v1/users/{user}/tokens` com `{"name":"<rotulo>","scopes":["write:repository"]}`
  → resposta traz o token no campo `sha1` (ou `token`). **Nunca imprimir a resposta** — gravar
  direto em arquivo temporário, consumir e apagar (`git credential approve` no Linux).
- **Repo privado responde 404 (não 401) sem credencial**: o git então NUNCA chega a consultar o
  credential helper (ele só acorda quando já existe credencial prévia). Para clone/push sem
  credencial configurada: clone pontual com `-c http.extraHeader="Authorization: Basic <b64>"`
  (não persiste) ou aprovar a credencial ANTES (`printf 'protocol=http\nhost=...\nusername=...\npassword=<PAT>\n' | git credential approve`).

## API do Gitea (releases como backup de binários)

- **Deletar uma release NÃO deleta a tag**: a tag fica órfã, e recriar release com a MESMA tag falha (colisão). Para backups recorrentes (ex.: release com o RAR do share), usar **tag única por execução** (`share-backup-<yyyyMMddHHmm>`) — reusar "mesma tag do dia" quebra quando a release do dia já foi podada e sobra a tag órfã.
- Upload de asset: `POST /releases/{id}/assets?name=<arquivo>` com multipart (`curl.exe -u user:pass -F "attachment=@arquivo"`) + Basic auth → 201 + `browser_download_url`.
- Prune: listar por prefixo de tag, `Sort-Object tag_name -Descending | Select-Object -Skip N`, deletar via `DELETE /releases/{id}` (HTTP 204). Tags órfãs limpar com `DELETE /repos/{o}/{r}/tags/{tag}`.

## Gitea Actions: status de runs e labels do runner

- **Não há endpoint REST para listar runs/tasks do Gitea Actions** (1.22 só expõe registration-token, secrets, variables). Status autoritativo vem do SQLite `gitea.db`: `action_run.status`/`action_task.status` — enum `StatusSuccess=1`, `StatusFailure=2`. Ler sem derrubar o servidor: `docker cp devops-gitea:/data/gitea/gitea.db <tmp>` e inspecionar a cópia (não editar o container ativo).
- **Labels do runner** (`GITEA_RUNNER_LABELS`, ex.: `ubuntu-latest:docker://node:20-bullseye`): o `runs-on:` do job precisa casar com um label declarado. Se não casar, o job fica `waiting`/nunca agenda — sem erro visível. Conferir os labels reais: `docker exec devops-act_runner cat /data/.runner`. O mapeamento label→imagem é feito pelo env, não é automático.

## Gitea Actions + act_runner (gitea/act_runner)

- **Containers de job não veem os serviços internos da stack por padrão.** O runner cria uma rede efêmera própria; `actions/checkout@v4` falha com `Could not resolve host: gitea`. Correção: `docker/act-runner/config.yaml` com `container.network: <nome_da_rede_compose>` (ex.: `devops_devops` — confirmar o nome real com `docker network ls`), montar esse arquivo em `/data/config.yaml` e ativar via env `CONFIG_FILE` (o entrypoint `run.sh` do `gitea/act_runner` respeita `--config $CONFIG_FILE`).
- **`gitea/upload-artifact@v1` não existe** em `github.com/gitea` ("Repository not found"). Os upload-artifacts do Gitea Actions não são drop-in dos do GitHub; evite depender deles no adaptador local.
- **`gitea actions generate-runner-token` exige `-u 1000`** no container (rodando como root dá "not supposed to be run as root"); o token é salvo apenas em `.env` (gitignored).
- **`GITHUB_TOKEN` do job NÃO acessa outros repos privados**: o token injetado é escopado ao repo onde o workflow roda. Clone cross-repo (ex.: o CI do concierge clona o repo `forja` para subir o `engine`) falha com `403 User permission denied` no clone via `http://oauth2:${{ secrets.GITHUB_TOKEN }}@gitea:3000/...`. Fix: criar PAT `POST /api/v1/users/{user}/tokens {"name":"...","scopes":["read:repository"]}` e registrá-lo como secret do repo (`PUT /api/v1/repos/{owner}/{repo}/actions/secrets/{NAME} {"data":"<sha1>"}`), clonando com `${{ secrets.<NAME> }}`. Em workflow com clone manual de 2 repos, usar o GITHUB_TOKEN só no repo próprio e o PAT no repo dependente.
- **yamllint nas runners**: Debian 1.26 e pip 1.35.1 tratam `line-length>80`, `new-line-at-end-of-file` e `new-lines`(CRLF) como **erro** (exit 1); warnings dão exit 2. Para tolerar, use `.yamllint.yaml` (`line-length`, `trailing-spaces`, `document-start` desabilitados) e trate exit 2 como pass.
- **YAML de bind-mount Windows vs blob LF no repo**: o mesmo arquivo aparece CRLF no bind-mount do trabalho, mas o blob no repo é LF — logo um YAML com `new-lines` "errado" localmente passa no CI Linux. Diagnostique o blob (`git show :arquivo | ...`) antes de culpar o YAML.
- **Job `build` de imagem (sem plugin externo)**: `container.image: docker:24-cli` + volume `/var/run/docker.sock:/var/run/docker.sock` (precisa estar no `valid_volumes` do runner) + `apk add git` → clone manual → `echo "${{ secrets.<pass> }}" | docker login registry.lan --username "${{ secrets.<user> }}" --password-stdin` → `docker build` + `docker push`. O daemon host (Docker Desktop) resolve `registry.lan`→127.0.0.1 e o trata como **insecure por padrão** (mesmo motivo do antigo plugin drone com `insecure: true`) — não precisa de configuração extra. Secrets do repo criados via UI (Settings → Actions → Secrets), não via API (não existiam no repo).

## Gitea 1.22: deleção de runner e revoke de token NÃO existem na API/CLI

- **`swagger.v1.json` do 1.22 só expõe `registration-token`** para runners (`/admin/runners/registration-token`, `/orgs/{org}/actions/runners/...`, `/user/actions/runners/...`). Não há `GET/DELETE /admin/runners/{id}` — 404. Deleção de runner suportada é **UI web** (Admin → Actions → Runners) ou **SQL direto no `gitea.db`**.
- SQL seguro para remover registros stale (parar o Gitea primeiro — sem WAL pendente, o DB fecha limpo):
  1. `docker compose stop gitea`
  2. cópia do DB (`docker cp .../gitea.db <tmp>`) antes de qualquer edição
  3. `sqlite3 gitea.db "PRAGMA integrity_check;"` → deve retornar `ok`
  4. `DELETE FROM action_runner WHERE id IN (...);`
  5. religar; conferir que só restam os runners ativos.
- **`gitea admin user` do 1.22 não lista nem revoga access tokens** (só `generate-access-token`). O token gerado é `scopes: all` e não há comando para apagá-lo. Depois de usar um token admin de operação única, apagar a linha no DB: `DELETE FROM access_token WHERE name='<nome-do-token>';` (mesmo workflow stop/cópia/PRAGMA/religa).
- **CLI dentro do container exige `-u 1000`**: `gitea admin user generate-access-token ...` rodando como root aborta com `Gitea is not supposed to be run as root`.
- `sqlite3` não vem na imagem base nem no `redis:7-alpine`; instalar sob demanda no vetor: `apk add --no-cache sqlite` (efêmero, sem poluir host) e executar `sqlite3 <db> < sql.sql`.

## Paridade CI local: reexecutar o bloco `run:` do `ci.yaml` antes do push

- **Problema**: CI de FPC/Lazarus com `-Fu` explícito por diretório quebra quando a árvore muda (renomeação/remoção de módulos, novos features) — o erro só aparece depois do push, no runner Gitea.
- **Fix/técnica**: antes do push, **replay local** do comando `fpc -Mobjfpc -Scghi -Fu"...fonte..." ...` exatamente como está no `run:` (paths de **fonte**, não de build), apontando para um `-o` temporário. Compila o `.lpr` do app E do runner de testes e executa o binário — valida a paridade sem esperar o runner.
- **Gotchas**:
  - `fpc -o"<não>.exe sem extensão"` no Windows produz um binário **sem extensão**; `pwsh` recusa executá-lo em pipeline ("Cannot run a document...") — rodar via `cmd /c "<path>"`.
  - O compilador/máquina local pode diferir da runner (versão FPC, pacotes apt) — a paridade valida **paths/unit-resolution**, não o runtime distro-final.
  - Manter o `run:` yaml em sintonia com o `-Fu` do build script local (fonte de verdade) para que o replay não "passe" num arquivo divergente. (workflow Gitea Actions com FPC, 2026-09-11)

## Debug de runs de Actions sem REST (Gitea 1.22)

- **Gitea 1.22 não expõe REST de actions runs** (404) — fonte de verdade é o SQLite:
  copiar `/data/gitea/gitea.db` do container e ler `action_run`, `action_task`, `action_task_step`.
- **Enum de status** (runs/tasks/steps): `1` success, `2` failure, `4` skipped, `5` waiting,
  `6` running.
- **Log de task só existe depois que ela fecha**, em
  `/data/gitea/actions_log/<org>/<repo>/<índice>/<task_id>.log`; enquanto a task roda, a única
  evidência é o status do step no DB — poll no DB, não no arquivo. (CI Flutter, 2026-10-07)

## Gitea Wiki: branch padrão de renderização

- **Branch da Wiki é `main`, não `master`**: Ao subir documentação para o repositório da wiki (`<repo>.wiki.git`), o Git frequentemente inicializa como `master`. Se subir em `master`, a interface web do Gitea exibe a wiki vazia e a API `/wiki/pages` falha com `exit status 128 - fatal: your current branch 'main' does not have any commits yet`.
- **Prevenção**: Sempre forçar o nome da branch para `main` antes do push inicial:
  `git -C <wiki_dir> branch -M main && git -C <wiki_dir> push origin main`. (Wiki Gitea, 2026-10-18)
- **A API de wiki e o push git divergem — misturar os dois cria branch órfã**: `POST
  /api/v1/repos/{o}/{r}/wiki/new` cria a página e inicializa o repositório em **`main`**, mas a chamada
  seguinte falha com `object does not exist [id: refs/heads/master, rel_path: ]` (1.22.6) — a API passa
  a procurar `master` enquanto a UI renderiza `main`. Se você então fizer o push para `master`, nasce uma
  branch **órfã** que a UI ignora (as páginas simplesmente não aparecem, e `git clone` mostra só a página
  criada pela API). **Regra**: publicar a wiki por **git push em `main`** e não usar a API de página; se a
  órfã existir, `git push origin --delete master`. (medido: 19 páginas empurradas em `master`, UI
  mostrando 1 página, 2026-10-24)
- **`GET /wiki/pages` devolve 404 quando a wiki nunca foi inicializada** — não é token inválido nem
  permissão: o repositório `<repo>.wiki.git` ainda não existe. E `git ls-remote <repo>.wiki.git` responde
  `Could not read from remote repository` / `Repository not found` **mesmo com token válido** (o controle
  é o repo principal, que funciona) — o erro engana quem está depurando credencial.

## Gitea Projects: gerenciamento via UI web vs API / SQLite

- **Gitea 1.22 não disponibiliza rotas REST para Projects**: endpoints de criação como `/api/v1/repos/{owner}/{repo}/projects` retornam 404 e o utilitário `tea` CLI (0.16) não possui subcomando para gerenciamento de projetos.
- **Workflow recomendado**: Use a API do Gitea para criar Milestones e Issues programaticamente. Para automações sem interface web, o provisionamento determinístico de boards é viável diretamente nas tabelas `project`, `project_board` e `project_issue` do SQLite (`gitea.db`), vinculando as colunas e as issues existentes de forma transacional. (Projetos Gitea, 2026-10-18)

## Gitea Actions com Flutter: custo de `git clone` do SDK sem cache (2026-11-22)

- **Sintoma medido**: no mesmo pacote Flutter (format, analyze e test na raiz, `example/` e `poc/`), o CI no GitHub Actions (`subosito/flutter-action@v2` com cache) levou **`1m58s`**, enquanto no runner self-hosted do Gitea (`gitlan-runner` fazendo `git clone --depth 1` de `flutter.git` a cada job) levou **`14m23s`**.
- **Prevenção**: para pipelines Flutter frequentes no Gitea Actions, usar imagem Docker de runner com o Flutter SDK já embutido (ou volume de cache montado para o SDK) em vez de clonar o SDK do zero em todo push.




