---
name: windows-junction-oraculo
description: Use when creating, extending, or repairing a oraculo repository on Windows that relocates app folders (config, state, share/data, agents/skills) into a git repo via directory junctions. Covers junction creation/removal, safe migration of heavy folders, multi-LLM skill sharing through junctions, post-format restore, and PowerShell gotchas.
---

# Windows Junction Oraculo

## Purpose

Keep app folders (config, state, data/DB, skills) safe across OS reinstalls on Windows by
**relocating** them into a git repository instead of copying them. The real folders live in
the repo; the paths the apps read in the home directory are **junctions** (`mklink /J`) that
point back to the repo. On reinstall, recreate the junctions and everything returns.

Key mental model: **junction is a relocation, NOT a backup.** If the destination (repo)
dies, the data is lost. Real backup comes from a git remote. Junctions only protect against
formatting/reinstall.

## When to Use

- Setting up a oraculo repo for an app that stores heavy config/data in the home dir.
- Migrating an existing folder (e.g. `~/.config/app`, `~/.local/share/app`) into the repo.
- Sharing one set of agent skills across multiple AI tools (Claude, Codex, Cursor, Gemini).
- Repairing or recreating junctions after a reinstall or a broken junction.
- Writing restore/setup scripts that must be idempotent and safe.

## Core Workflow

### 1. Inspect before touching

Check whether a home path is already a junction and where it points:

```powershell
Get-Item "$env:USERPROFILE\.config\app" | Select-Object LinkType, Target
```

- `LinkType=Junction` + a `Target` means it is migrated.
- `LinkType=None` = real folder.
- Junction works for **directories only**, and only on the same local disk — loose files
  (like oraculo `.md`) cannot be junctioned; manage them as copies via a restore script.

### 2. Migrate a folder (safe order)

1. **Close the app completely.** Running apps hold handles and write to DBs; moving a live
   SQLite (e.g. `opencode.db`) corrupts it.
2. Copy the real folder to the repo preserving metadata:
   `robocopy <home> <repo> /E /COPY:DAT`.
   - robocopy exit codes: `1` = success with copies; `>= 8` = failure. Check
     `$LASTEXITCODE`.
3. Delete the original top-level **entries**, then the folder itself:
   ```powershell
   Remove-Item <home>\* -Recurse -Force   # remove top-level entries only
   cmd /c rmdir <home>                     # now the dir is empty
   ```
   Never `Remove-Item -Recurse` on a path that is itself a junction or that contains one —
   it follows the junction and deletes the repo data.
4. Create the junction:
   ```
   cmd /c mklink /J <home> <repo-destination>
   ```
5. Validate:
   ```powershell
   Get-Item <home> | Select-Object LinkType, Target   # expect Junction + Target
   ```
6. Launch the app and confirm it reads the canonical path (Windows redirects).

### 3. Heavy data vs git

- **Version** only small config (`opencode.json`, skills, docs) in git.
- **Never version** heavy/runtime data (e.g. `node_modules`, app DBs, share caches). Keep
  them gitignored; the junction still relocates them, giving passive protection against
  formatting at zero repo cost.
- Decide explicitly whether heavy data gets a real backup. If not, document that decision
  and accept the disk-failure risk.

### 4. Restore script (post-clone / post-format)

Provide an idempotent setup script that, for each mapping (home → repo), creates the
junction if the home path is missing. Rules to bake in:

- **Never delete anything**: if the home path already exists as a real folder, skip with a
  warning (a real folder means the app already created it after reinstall).
- Accept a `-HomeDir` parameter instead of hardcoding the user; `$Home` is a reserved
  read-only automatic variable in PowerShell and **must not** be used.
- Accept `-WhatIf` for dry runs.
- If a relocated folder is disposable (e.g. empty cache/DB on a fresh clone), still create
  the junction — the app recreates its DB from scratch.

### 5. Sharing skills across AI tools (multi-LLM)

A single `agents/skills/<name>/SKILL.md` set can feed many tools via junctions to each
tool's global skills directory:

- Claude Code: `~/.claude/skills` → repo `agents/skills` (same SKILL.md format).
- Cursor: `~/.cursor/skills` → repo skills.
- Antigravity: `~/.gemini/config/skills` is its global skills root, but it can also hold an
  app-installed bundle (a DataCloud extension install ships its own manifest there) — use
  **per-skill junctions only**, never junction over the real folder (same rule as Codex's
  `.system`).
- OpenAI Codex: `~/.codex/skills` often contains a real built-in `.system` file — do NOT
  junction over it. Create **per-skill junctions** `~/.codex/skills/<name>` → repo
  `agents/skills/<name>`, preserving `.system`.

Validation criteria before junctioning a tool's skills dir: confirm the real path the tool
scans (empirically), confirm the target does not already exist as a real folder with
content, keep the app closed during the change, and confirm the SKILL.md frontmatter format
is accepted.

### 6. Delivering global knowledge (not just skills)

Skills travel via junctions; *instructions/learnings* travel via each tool's native **global
file** — a junction cannot back a single loose file, so use the **pointer pattern**: the
tool's global file instructs the agent to read the canonical knowledge files in the home,
instead of duplicating their content (one source, zero drift):

| Tool | Global file (all projects) |
|------|----------------------------|
| opencode | `instructions` array in `opencode.json` |
| Codex | `~/.codex/AGENTS.md` (loaded every session) |
| Antigravity | `~/.gemini/config/GEMINI.md` (global rules; CLI Gemini aposentado em 2026-10, Antigravity o substituiu) |
| Cursor | `~/.cursor/rules/*.mdc` (use `alwaysApply: true`) |

Deploy these as managed copies via the restore script (creating parent dirs if missing);
prefer tool-agnostic content in the pointed-to canonical files. Reinstalling/upgrading a
tool does **not** break junctions — installers replace binaries and never delete existing
user config dirs, and a junction is transparent to the app. Junctions only break under
destructive actions (clean-uninstall/reset that wipes the home folder, or manual
`Remove-Item -Recurse` on the home path); repo data survives and `setup-machine.ps1`
recreates the links.

## PowerShell Gotchas

- `$Home` is reserved read-only — use `$HomeDir`.
- `robocopy` exit `1` = success; always check `$LASTEXITCODE`, not `$?`.
- Interpolating `"$var:..."` throws "Variable reference is not valid" — use `"${var}..."`.
- Passing multi-line strings as native process arguments corrupts them (truncates at first
  newline). Write prompts/text to a file and read it in-process instead of quoting
  multi-line args.

## Checklist

- [ ] App closed before migrating its folder or junction.
- [ ] Top-level entries removed before `cmd /c rmdir` (never recursive delete following a junction).
- [ ] Junction validated: `LinkType=Junction` + correct `Target`.
- [ ] Heavy data gitignored; only config/knowledge versioned.
- [ ] Restore script idempotent, parameterized (`-HomeDir`, `-WhatIf`), never deletes.
- [ ] Backup decision (real backup vs disposable) explicitly documented and risks accepted.
- [ ] Global knowledge delivered per tool (pointer files → canonical docs), not duplicated.
