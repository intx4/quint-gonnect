# Agent skills for gonnect

These skills teach a coding agent to test Go code against a Quint spec with gonnect.

| Skill | What it does |
|---|---|
| [`gonnect`](gonnect/SKILL.md) | The normal path: get a spec, generate, write the driver, run, and read a failure |
| [`gonnect-spec`](gonnect-spec/SKILL.md) | The spec only: write one that gonnect can drive, or review and patch an existing one |
| [`gonnect-handwrite`](gonnect-handwrite/SKILL.md) | The fallback without generated code, for a spec that the generator refuses and that no documented cure fits |

Install all three. Each one sends the agent to the others when needed.

They follow the open [Agent Skills format](https://agentskills.io/specification): a directory with a `SKILL.md`. They hold the workflow only. For rules and messages, they send the agent to the guide of the gonnect version that your module uses.

## Install

Copy the three directories into the directory where your tool looks for skills. From a clone of this repository, with your project in `$PROJECT`:

```sh
mkdir -p "$PROJECT/.claude/skills"
cp -R skills/gonnect skills/gonnect-spec skills/gonnect-handwrite "$PROJECT/.claude/skills/"
```

Replace `.claude/skills` with the directory for your tool:

| Tool | In a project | For all your projects | Checked |
|---|---|---|---|
| Claude Code | `.claude/skills/` | `~/.claude/skills/` | In the [Claude Code documentation](https://code.claude.com/docs/en/skills), 2026-12-29 |
| Codex | `.agents/skills/` | `~/.agents/skills/` | In the [Codex documentation](https://learn.chatgpt.com/docs/build-skills), 2026-12-29 |
| Cursor | `.cursor/skills/` or `.agents/skills/` | Not verified | Not verified. See below |

**Cursor.** On 2026-12-29, the [address of Cursor's page about skills](https://cursor.com/docs/skills) led to the documentation of another product, Grok Build. The project directories in the table come from search results that quoted the Cursor page. Check them in your version of Cursor.

To follow updates of this repository, link the directories instead of copying them. The documentation of Claude Code and of Codex says that both follow symbolic links. We did not find a statement about links for Cursor.

```sh
ln -s "$PWD/skills/gonnect" "$PWD/skills/gonnect-spec" "$PWD/skills/gonnect-handwrite" ~/.claude/skills/
```

Both tools say that they notice a new skill without a restart. If the skill does not appear, run `/reload-skills` in Claude Code, or restart Codex.
