---
name: remote-artifacts-sync
description: "Sincroniza de forma determinística e idempotente artefatos de governança (Wikis, Issues, Milestones e Projetos) com os remotos Gitea e GitHub. Use quando solicitado para 'sincronizar remotos', 'publicar wiki', 'criar issues no github/gitea' ou 'configurar quadros de projeto'."
---

# Remote Artifacts Sync — Governança Multi-Remoto

Esta skill estabelece o procedimento canônico para que os agentes de IA (especialmente a persona `/devops`) façam a projeção determinística dos artefatos locais do repositório para as plataformas remotas **Gitea** e **GitHub**.

---

## 1. Responsabilidade na Fábrica de Agentes

- **Gate 0 (Fundação & Shift-Left — `/devops`)**:
  - Criação do **Milestone** de release no remoto (ex: `v0.1.0`).
  - Publicação da **Wiki inicial** (mapeada a partir de `README.md`, `AGENTS.md`, etc.).
  - **Estratégia de Projeto (Modalidade Dupla)**:
    - *Modo Dedicado (Major / Marco Estrutural)*: Provisiona um novo Projeto remoto com título correspondente ao Épico/Versão e 5 colunas padronizadas.
    - *Modo Contínuo (Rolling Board / Evolução Contínua)*: Reutiliza o quadro perene ativo do repositório, associando as novas issues ao Milestone recém-criado.
  - Extração dos Casos de Uso (`UC-XX.YY`) de `docs/plan/EPIC-XX.md` e criação das **Issues** no remoto vinculadas ao Projeto e ao Milestone.
    - **O estado da issue vem do ÉPICO, nunca do histórico git**: use o status da *feature* que contém o
      UC (tabela "Matriz de Features"). Derivar "concluído" de commits com tag subconta em dois casos
      medidos: (a) a tag aparece em formatos diferentes (`(UC-02.02)` e `UC-02.02:`) e o regex perde a
      segunda; (b) existe UC **implementado e não fechado** (aguardando Gate 3). Commit é **evidência**
      citada no corpo da issue, não critério de fechamento.
- **Gate 3 (Aprovação Estática — `/review` e Git)**:
  - Transição de estado dos cards via commits rastreados (`Closes #ID` / `Refs #ID`), movendo o item para *Concluído* sem chamadas extras de API.
- **Gate 5 (Release & Entrega — `/devops`)**:
  - Fechamento formal do Milestone (100% concluído).
  - *No Modo Dedicado*: Arquivamento (*Close/Archive*) do Projeto remoto daquele ciclo.
  - *No Modo Contínuo*: Poda/arquivamento dos itens concluídos do quadro perene.
  - Sincronização do `CHANGELOG.md` e `LEARNINGS.md` na Wiki remota.
  - Publicação da tag e release oficial (`vX.Y.Z`).


---

## 2. Invariantes de Plataforma

### Gitea
1. **Wiki exige branch `main`**: Ao subir documentação para `<repo>.wiki.git`, a branch DEVE ser `main`. A branch `master` é ignorada pela interface web e pela API.
   - **Não use a API de página para publicar**: `POST /api/v1/repos/{owner}/{repo}/wiki/new` cria a
     primeira página e inicializa o repo em `main`, mas a chamada seguinte falha com
     `object does not exist [id: refs/heads/master, rel_path: ]` (Gitea 1.22.6), porque a API passa a
     procurar `master`. Publicar **só** por `git push origin main`; se um push em `master` criou branch
     órfã, `git push origin --delete master` (a UI ignora a órfã e mostra a wiki vazia).
   - `GET /wiki/pages` responde **404** e `git ls-remote <repo>.wiki.git` responde
     `Repository not found` enquanto a wiki nunca foi inicializada — **não é token inválido**.
2. **Issues & Milestones via REST**:
   - `POST /api/v1/repos/{owner}/{repo}/milestones`
   - `POST /api/v1/repos/{owner}/{repo}/issues`
3. **Autenticação**: Sempre ler a variável `GITEA_TOKEN` de ambiente (`token $GITEA_TOKEN`).

### GitHub
1. **GitHub Free + Repositório Privado não suporta Wiki**: Se o repositório for privado em conta individual gratuita, suprimir a tentativa de push para a Wiki remota para evitar erro HTTP 403 / push rejected.
   - **Repositório público também exige a PRIMEIRA página pela UI**: enquanto nenhuma página existe, o
     repositório `<repo>.wiki.git` não é criado e `git push` falha com
     `remote: Repository not found` / `repository '<url>.wiki.git' not found` — que **parece** erro de
     credencial mas não é (o push no repo principal com o mesmo token funciona). Passo manual
     incontornável: abrir `https://github.com/<owner>/<repo>/wiki` → *Create the first page* → salvar;
     depois o push de todas as páginas funciona e sobrescreve a página inicial.
2. **Nunca publique laudo de segurança em wiki de repositório público**: relatório de auditoria descreve
   bypasses exploráveis; em repo público o wiki é indexável. Excluir explicitamente esse artefato da
   projeção e registrar a decisão.
2. **GitHub Projects v2 exige GraphQL**:
   - Criar via `createProjectV2(input: { ownerId: $userId, title: $title })`.
   - Vincular ao repositório via `linkProjectV2ToRepository(input: { projectId: $projId, repositoryId: $repoId })`.
   - Adicionar issues ao quadro via `addProjectV2ItemById(input: { projectId: $projId, contentId: $issueId })`.
3. **Autenticação**: Sempre ler `GH_TOKEN` de ambiente (`Bearer $GH_TOKEN`).

---

## 3. Templates de Projeção

Os templates de formatação vivem em `agents/templates/remotes/`:
- `github_issue_template.md`: Formato com checkboxes de aceitação e links de invariantes.
- `gitea_issue_template.md`: Formato nativo Gitea.
- `wiki_nav_template.md`: Mapeamento de `README.md` → `Home.md`, `AGENTS.md` → `Agents.md`, etc.
- `project_board_schema.json`: Colunas padrão (`Backlog`, `A Fazer`, `Em Andamento`, `Review & QA`, `Concluído`).
