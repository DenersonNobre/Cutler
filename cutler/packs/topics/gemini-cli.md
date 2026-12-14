# Topico: Gemini CLI (ferramentas, integracoes, validacao e skills)

Escopo: runtime do Gemini CLI, enum de tools em agents/*.md, precedencia de diretorios de skills e encoding sem BOM.

## Gemini CLI: validação de ferramentas de agentes e descoberta de skills

- **Tools válidas em agentes (`~/.gemini/agents/*.md`)**: O Gemini CLI valida a lista `tools` através de Zod contra o enum interno `ALL_BUILTIN_TOOL_NAMES`. Nomes como `edit_file` e `bash` (comuns em Claude Code / Aider) são inválidos e impedem o carregamento do agente.
  - Equivalente para edição de arquivos: `replace` e `write_file` (ou wildcard `*`).
  - Equivalente para execução de terminal: `run_shell_command`.
  - Subagentes: `invoke_agent`.
- **Frontmatter e codificação UTF-8 sem BOM**: O parser de agentes do Gemini CLI usa `/^---\r?\n/`. Se o arquivo Markdown for salvo com UTF-8 BOM (`\uFEFF`), o regex falha acusando ausência de YAML frontmatter obrigatório. Sempre salvar em UTF-8 sem BOM (`UTF8Encoding(false)`).
- **Descoberta de skills e precedência**: O Gemini CLI busca skills em `Storage.getUserSkillsDir()` (`~/.gemini/skills`) e `Storage.getUserAgentSkillsDir()` (`~/.agents/skills`). Se o mesmo diretório ou arquivo de skill existir em ambos, é emitido `Skill conflict detected`. Centralizar skills exclusivamente em `~/.agents/skills` (junction para o repositório canônico) elimina duplicações e conflitos.


