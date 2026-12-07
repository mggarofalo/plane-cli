# skill-generation Specification

## Purpose

Covers `plane skills generate`, which writes a Claude Code skill (SKILL.md plus reference files) documenting every plane-cli command and MCP tool from the cached endpoint specs.

## Requirements

### Requirement: Generated files
`plane skills generate` SHALL write `SKILL.md`, `references/resources.md` and `references/gotchas.md` into the directory given by its own `--output` flag, or `~/.claude/skills/plane` when the flag is not given, creating directories as needed and overwriting existing files. On success it SHALL print `Generated skill in <dir>` to stderr unless `--quiet`. When a template fails to render, the partly written file SHALL be removed and the command SHALL fail with `generating skill: …`.

#### Scenario: Default location
- **WHEN** the user runs `plane skills generate`
- **THEN** `~/.claude/skills/plane/SKILL.md`, `references/resources.md` and `references/gotchas.md` exist and the exit code is 0

#### Scenario: Custom location
- **WHEN** the user runs `plane skills generate --output ./skill`
- **THEN** the files are written under `./skill/`

### Requirement: Skill front matter and summary
`SKILL.md` SHALL start with YAML front matter: `name: plane`, a description that states `<total actions> actions across <topics> resource types` and when to trigger, `allowed-tools: Bash, Read` and `user_invocable: false`. Its body SHALL include the generation date (UTC, `YYYY-MM-DD`), a quick start, gotchas, name resolution, output extraction, ensure, pagination, global flags and the list of resource topics.

#### Scenario: Counts reflect the topic list
- **WHEN** the built-in topic list yields 108 actions across 20 topics
- **THEN** the description reads `Plane project management CLI and MCP server — 108 actions across 20 resource types.`

### Requirement: Resource reference
`references/resources.md` SHALL have one section per topic that gets commands, using the same filtering as the CLI and titled with the topic name capitalised. Each subcommand SHALL get an entry with the CLI form `plane <topic> <cmd>` and the MCP tool name `<topic>_<cmd with - replaced by _>`.

#### Scenario: Tool name
- **WHEN** the cycle topic has the subcommand `add-work-items`
- **THEN** its entry names MCP tool `cycle_add_work_items`

### Requirement: Resource entry detail
When a subcommand's spec is cached, its entry SHALL show the method, path template and a flag table with columns `Flag`, `Type`, `Required` and `Notes`. Otherwise it SHALL say `No cached spec available. Run 'plane docs update-specs' to populate.` A topic not excluded from ensure SHALL get an `ensure` entry whether or not its specs are cached.

#### Scenario: Missing spec
- **WHEN** no spec is cached for `sticky add`
- **THEN** its entry carries the "No cached spec available" line

### Requirement: Flag tables
Flag tables SHALL omit `workspace_slug`, `slug` and `project_id`, name `_html` parameters by their Markdown flag, drop duplicate flag names, and sort required flags first and then alphabetically. Notes (joined by `; `) SHALL list: for `pk`, a note to find the UUID with `list`; `accepts name or UUID` for resolvable parameters, `accepts UUID or sequence ID (e.g. PROJ-42)` for the topic's work-item references, and `enum: <values>` when the spec has an enum.

#### Scenario: Create work item table
- **WHEN** the `Create Work Item` spec is cached with `name` required and `priority` with an enum
- **THEN** `--name` is the first row with Required `yes`, and the `--priority` row's notes read `enum: urgent, high, medium, low, none`

#### Scenario: Get work item table
- **WHEN** the `Get Work Item` spec is cached with path parameter `resource_id`
- **THEN** the `--resource-id` row's notes read `accepts UUID or sequence ID (e.g. PROJ-42)`
