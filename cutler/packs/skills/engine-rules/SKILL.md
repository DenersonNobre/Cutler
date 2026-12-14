---
name: engine-rules
description: >
  Use when working on projects governed by the Workflow Engine RULES.md — apply severity
  rules (BLOCKER/REQUIRED/ADVISORY), run pre/during/post checklists, validate state
  transitions, or enforce quality gates. Also use when creating POCs, running pipelines,
  or making structural changes in engine-governed projects.
---

# Engine Rules Skill

## Purpose
Ensures all agents consistently apply the governance rules defined in `engine/RULES.md`. This skill loads the full rule matrix, classifies actions by severity (`BLOCKER`, `REQUIRED`, `ADVISORY`), and guides the agent through the pre/during/post execution checklists.

## Bootstrap Checklist

Before any task in an engine-governed project:
- [ ] Confirm `engine/RULES.md` exists in project root
- [ ] Check `CHECKPOINT.md` for active projects and their current phase
- [ ] Identify applicable severity level for planned actions
- [ ] Load the three-phase checklist (Antes/Durante/Depois)

## When to Use
- At the **start** of any session working within a project under the engine's governance
- When creating, modifying, or validating projects (POCs or production)
- Before running pipelines, quality gates, or making structural changes
- After completing any execution to run the POST_RUN checklist

## Instructions

### 1. Load the Rules
Read `engine/RULES.md` relative to the current project root.

### 2. Check Active Projects
Read `CHECKPOINT.md` relative to the current project root to identify in-progress projects.

### 3. Apply Rules by Moment
- **BOOTSTRAP**: Validate MODE-001/002, STATE-001
- **PRE_RUN**: Validate STATE-004/005, PIPE-001/002, CFG-001/002
- **RUNTIME**: Apply STATE-002, PIPE-005/006, MODE-005, CFG-005, QG-003
- **POST_RUN**: Apply STATE-006, MODE-006, TEST-001/004, VCS-001/006, QG-006

### 4. Run the Checklist
Execute the three-phase checklist at the bottom of `RULES.md` (Antes de agir / Durante a execução / Depois da execução).

### 5. Record Learnings
If a reusable insight emerges, record it in `engine/knowledge/stacks/<stack>/learnings.md` (per LRN-001/002).

## Critical Rules (inline reference)

| Rule | Severity | Description |
|------|----------|-------------|
| MODE-003 | BLOCKER | Never commit `pocs/**` |
| VCS-006 | BLOCKER | Never commit `pocs/**` |
| MODE-006 | REQUIRED | Completed POCs must have `output/` removed |
| STATE-004 | REQUIRED | Validate state before run |
| QG-006 | REQUIRED | Run quality gates after execution |

## Gotchas

- **BLOCKER aborts execution immediately** — no partial work, no recovery. Fix the violation before proceeding.
- **REQUIRED rules must be corrected before proceeding** — can be fixed in-place, but cannot be skipped.
- **ADVISORY rules should be logged** — address when convenient, not blocking.
- **`pocs/` is never committed** — even for "temporary" testing. Use `.gitignore` or separate branch.
- **Post-run cleanup is mandatory** — `output/` directories in POCs accumulate stale data.

## Troubleshooting

| Symptom | Cause | Fix |
|---------|-------|-----|
| `BLOCKER` violation | Rule MODE-003 or VCS-006 triggered | Undo the commit, add `pocs/` to `.gitignore` |
| `REQUIRED` violation | State or config not validated | Run the PRE_RUN checklist before proceeding |
| Rules not loading | `engine/RULES.md` missing | Confirm project is under engine governance |
