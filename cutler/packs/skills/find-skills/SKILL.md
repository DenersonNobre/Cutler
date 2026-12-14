---
name: find-skills
description: >
  Use when the user asks to find, discover, or install agent skills — even if they don't
  say "skill" directly. Trigger on phrases like "how do I do X", "is there a tool for",
  "find something that can", or when extending agent capabilities. Covers npx skills
  search/install, skills.sh browsing, and quality verification before recommending.
license: MIT
metadata:
  publisher: vercel-labs
---

# Find Skills

Discover and install skills from the open agent skills ecosystem.

## Quick Reference

| Command | Purpose |
|---------|---------|
| `npx skills find [query]` | Search for skills |
| `npx skills add <owner/repo@skill> -g -y` | Install globally |
| `npx skills check` | Check for updates |
| `npx skills update` | Update all installed |

Browse: https://skills.sh/

## Procedure

1. **Check leaderboard first** — https://skills.sh/ ranks by installs. Top sources: `vercel-labs/agent-skills`, `anthropics/skills`, `ComposioHQ/awesome-claude-skills`.
2. **Search**: `npx skills find [query]` (e.g., `npx skills find react testing`)
3. **Verify quality** before recommending:
   - Install count > 1K preferred
   - Source from known org (vercel, anthropic, microsoft)
   - Repo has > 100 stars
4. **Present** with: name, what it does, install count, install command
5. **Install** if user approves: `npx skills add <owner/repo@skill> -g -y`

## Gotchas

- **Windows stdin**: `npx skills` via PowerShell shim (`.ps1`) may lose stdin. Use `npx skills.cmd` or run via subprocess with `shell=True`.
- **Global install path**: `-g` puts skills in `~/.agents/skills/`. Verify with `ls` after install.
- **skills.lock conflicts**: multiple projects may write to the same lockfile. If `npx skills add` hangs, delete `skills.lock` and retry.
- **Skill name collisions**: if two skills share a name, the higher-precedence location wins (workspace > user > built-in).
- **Network failures**: `npx skills find` requires internet. If it fails, check proxy settings or try `curl https://skills.sh/` directly.

## Skill Quality Checklist

Before recommending a skill, verify:
- [ ] Has `SKILL.md` with valid frontmatter (name + description)
- [ ] Has code examples (not just prose)
- [ ] Has gotchas section (concrete, not generic)
- [ ] Install count > 100
- [ ] Source repo is active (committed in last 6 months)

## When No Skills Are Found

1. Acknowledge no skill found
2. Offer to help directly with general capabilities
3. Suggest creating custom skill: `npx skills init my-skill`
