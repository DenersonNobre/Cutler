---
name: spec-architect
description: >
  Use when architecting a new project or major feature from user briefing/PRD: eliciting
  business requirements, designing domain invariants, ubiquitous language, Ports & Adapters,
  and generating the canonical docs/ (SPEC.md, DESIGN.md) and docs/plan/ (EPIC-00-FUNDACAO.md,
  EPIC-XX.md, README.md) structured for 100% autonomous agent execution.
---

# Spec Architect Skill

## Purpose
Atua como o **Arquiteto de Software & Engenheiro de Requisitos Upstream**. Transforma briefings, ideias ou PRDs brutos do usuário no ecossistema canônico de documentação e planejamento do repositório (`docs/` permanente e `docs/plan/` dinâmico), projetado para execução 100% autônoma por subagentes coders sem alucinação de domínio ou arquitetural.

### Fronteira e Não-Redundância
- **`spec-architect` (esta skill)**: Elicita, modela e **gera** as especificações canônicas (`docs/architecture/SPEC.md`, `DESIGN.md`) e os épicos de planejamento (`docs/plan/`).
- **`spec-reader` (cold path — `agents/skills-datacloud/spec-reader`)**: Downstream parser sob demanda. Lê tabelas markdown já consolidadas e extrai para `interpreted_requirements.json` em esteiras automatizadas.
- **`engine-rules`**: Governança de execução de pipelines e POCs sob `engine/RULES.md`.

---

## Estrutura Alvo nos Projetos

```text
Projeto/
├── docs/                                 # [DOCUMENTAÇÃO E GOVERNANÇA]
│   ├── architecture/
│   │   ├── SPEC.md
│   │   └── DESIGN.md
│   ├── PRD.md
│   ├── api/
│   ├── guides/
│   ├── reference/                        # Manuais e referências de terceiros
│   └── plan/                             # [DINÂMICO — O QUE E COMO FAZER]
│       ├── README.md                     # Índice mestre, DAG e matriz de precedência
│       └── epics/                        # Caixinha dedicada aos épicos
│           ├── epic-00-fundacao.md
│           └── epic-01-login-home.md
│
├── docker/                               # [AMBIENTE & OCI — Pilar F0.5]
│   ├── Dockerfile                        # Multi-stage builder & runtime
│   └── docker-compose.yml                # Composição com nomenclatura anti-colisão e binding LAN 0.0.0.0
│
└── solution/ (Pascal) ou src/            # [CÓDIGO FONTE — Implementação tática]
```

> **GATE ZERO: GREENFIELD LOCK (Regra Absoluta)**:
> Ao ser acionado para criar um novo sistema, módulo ou Bounded Context, o agente assume **obrigatoriamente** o papel de Arquiteto/PO. É **TERMINANTEMENTE PROIBIDO** criar qualquer arquivo de código de produção (`src/` ou `solution/source/`) antes de ter o quarteto canônico (`SPEC.md`, `DESIGN.md`, `docs/plan/README.md` e `epic-00-fundacao.md`) aprovado explicitamente pelo usuário.

---

## Workflow do Arquiteto (Passo a Passo)

### 1. Elicitação & Desambiguação de Requisitos
1. **Entrevista / Análise do Briefing**:
   - Questione pressupostos não examinados (Mandato Cognitivo).
   - Identifique os limites do Bounded Context e atores principais.
   - Extraia as regras de negócio invariantes (regras que **nunca** podem ser violadas sob qualquer hipótese).
2. **Linguagem Ubíqua (Glossary)**:
   - Defina os termos exatos de negócio para evitar sinônimos ambíguos no código.

### 2. Modelagem Canônica de Domínio (`docs/architecture/SPEC.md`)
Consulte e aplique `~/.agents/templates/spec_template.md`:
- **Entidades e Value Objects**: Tipos primitivos encapsulados, validação na construção, imutabilidade em VOs.
- **Invariantes de Domínio**: Regras estritas expressas matematicamente ou logicamente.
- **Portas & Adaptadores (DIP)**: Definição das interfaces necessárias para os casos de uso (ISP — apenas os métodos que a feature consome).
- **Taxonomia de Erros & Result Pattern**: Falhas de domínio mapeadas como tipos/estruturas Result, nunca exceptions.

### 3. Contratos Visuais & UI (`docs/architecture/DESIGN.md`)
*Apenas para projetos com interface gráfica (Web, Mobile, Desktop)*.  
Consulte e aplique `~/.agents/templates/design_template.md`:
- Tokens de cor semânticos (Primary, Secondary, Surface, Error, etc.).
- Tipografia, espaçamentos e densidade.
- Estados canônicos obrigatórios de todo componente: *Loading*, *Empty*, *Error*, *Success/Data*.

### 4. Construção do Backlog Fatiado (`docs/plan/`)
Consulte `~/.agents/templates/backlog_template.md` e `~/.agents/templates/epic_template.md`:
1. **`docs/plan/README.md`**:
   - Tabela consolidada de épicos, dependências em DAG, prioridade e status.
   - Ordem topológica de execução (mínima dependência primeiro; desempate por maior risco/núcleo).
2. **`docs/plan/epics/EPIC-00-FUNDACAO.md`**:
   - **Obrigatória em 100% dos projetos**. Configura topologia, toolchain, build 1-comando, runner de testes não-bloqueante, VCS hygiene, paridade de ambiente, CI local e shared kernel.
3. **`docs/plan/epics/EPIC-XX-[SLUG].md`**:
   - Cada épico funcional em seu próprio arquivo isolado.
   - Fatiado em Casos de Uso atômicos (`UC-XX.YY`).
   - Cada UC deve conter:
     - User Story (Como / Quero / Para).
     - Cenários Gherkin (Caminho feliz + Validações/Falhas esperadas).
     - Lista de Tasks técnicas com a sugestão exata da mensagem de commit Conventional.
     - Arquivos impactados (`[NEW]`, `[MODIFY]`).

---

## Protocolo de Handoff para Agentes Coders

Ao delegar a execução de um Caso de Uso (`UC-XX.YY`) para um subagente Coder:
1. **Prompt Limpo e Focado**:
   - Informar o arquivo de épico (`docs/plan/epics/EPIC-XX.md`) e o ID exato do UC (`UC-XX.YY`).
   - Referenciar `docs/architecture/SPEC.md` como a verdade do domínio.
2. **Instruções Inegociáveis ao Coder**:
   - Implementar código com TDD (teste unitário antes ou junto ao código).
   - Executar o comando de build e suíte de testes do projeto antes de finalizar.
   - Gerar commit atômico no formato Conventional Commits previsto no UC.
   - Atualizar o status do UC no arquivo do épico no **mesmo commit**.

---

## Critérios de Aceitação do Arquiteto (DoD da Especificação)

- [ ] Toda entidade do domínio tem seus invariantes expressos formalmente.
- [ ] O `docs/plan/README.md` reflete uma DAG sem ciclos.
- [ ] **Paridade 1:1 da DAG**: 100% dos nós do README possuem arquivo físico individual em `docs/plan/epics/` (zero placeholders de "a fatiar").
- [ ] A `EPIC-00-FUNDACAO` precede todos os épicos funcionais.
- [ ] **User Story Obrigatória**: 100% dos Casos de Uso contêm a narrativa de User Story explícita (Como / Quero / Para que).
- [ ] Todo Caso de Uso possui ao menos 1 cenário Gherkin de sucesso e 1 de erro esperado.
- [ ] Nenhuma regra de negócio requer adivinhação por parte do Coder.
