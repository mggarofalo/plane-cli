# dynamic-commands Specification

## Purpose

Covers how plane-cli builds its resource commands at startup from the built-in topic list and the cached endpoint specs: topic and subcommand names, typed flags in Mode A, lazy Mode B commands that fetch their spec on first use, help text, and background spec refresh. What a command does when run is in `request-execution`.

## Requirements

### Requirement: Topics come from the built-in topic list
At startup the CLI SHALL register one top-level command per topic in the built-in topic list: `project`, `state`, `label`, `issue`, `relation`, `link`, `activity`, `comment`, `attachment`, `cycle`, `module`, `page`, `intake`, `worklog`, `epic`, `initiative`, `customer`, `teamspace`, `sticky` and `member`. Each topic command's short help SHALL be `Manage <topic> resources`. The remote docs index (`llms.txt`) SHALL NOT change which commands exist.

#### Scenario: Built-in topics available offline
- **WHEN** the user runs `plane --help` with no network access
- **THEN** the help lists `issue`, `cycle`, `module` and the other topics above

### Requirement: Topics that never become commands
The topics `introduction` and `user` SHALL never become generated commands. A topic SHALL be registered only when at least one of its entries has a URL containing `/api-reference/` and a title that yields a subcommand name.

#### Scenario: User topic
- **WHEN** the user runs `plane --help`
- **THEN** there is no `user` or `introduction` command, and `plane me` serves the current-user endpoint

### Requirement: No commands without a readable config
When the config file exists but cannot be read or parsed, the CLI SHALL register no topic commands.

#### Scenario: Corrupt config
- **WHEN** `config.json` contains invalid JSON and the user runs `plane issue list`
- **THEN** Cobra reports `issue` as an unknown command

### Requirement: Subcommand names derive from entry titles
A subcommand's name SHALL be derived from its docs entry title: lower-case the title, take the first word as the action, drop following words that name the topic (the topic, its plural, and its aliases), drop a trailing `detail` or `details`, and join what remains to the action with `-`. Titles `Overview` and `API Introduction` SHALL produce no subcommand.

#### Scenario: Work item titles
- **WHEN** the `issue` topic has entries `Create Work Item`, `Get by Sequence ID` and `Search Work Items`
- **THEN** the subcommands are `create`, `get-by-sequence-id` and `search`

#### Scenario: Topic words kept when not aliases
- **WHEN** the `cycle` topic has entries `Add Work Items` and `List Archived Cycles`
- **THEN** the subcommands are `add-work-items` and `list-archived`

### Requirement: Topic aliases
Besides the topic name and the name plus `s`, the words dropped from subcommand names SHALL include: for `issue` and `relation`, `work`, `item`, `items` and the plural; for `intake`, `intakes`, `issue` and `issues`; for `sticky`, `stickies`; for `activity`, `activities` and `issue-activity`; for `comment`, `comments` and `issue-comment`; for `user`, `users` and `current`.

#### Scenario: Intake titles
- **WHEN** the `intake` topic has the entry `List Intake Issues`
- **THEN** the subcommand is `list`

### Requirement: Mode A commands from cached specs
When an endpoint spec for an entry is in the spec cache (matched by entry title), the subcommand SHALL be built with typed flags from the spec's parameters. Its short help SHALL be the entry title and its long help SHALL include `API: <METHOD> <path>` and `Docs: <source URL>`.

#### Scenario: Long help
- **WHEN** the user runs `plane label create --help` with a cached spec
- **THEN** the help shows `API: POST /api/v1/workspaces/{workspace_slug}/projects/{project_id}/labels/` and the docs URL

### Requirement: Flags from parameters
Each spec parameter SHALL become a flag named by replacing `_` with `-`: a string slice for `string[]`, an integer for `number`, a boolean for `boolean`, and a string otherwise. Required parameters SHALL be marked required. A second parameter with the same flag name SHALL be skipped rather than cause a panic.

#### Scenario: Typed flags
- **WHEN** the cached `Create Work Item` spec has body params `name` (required string), `priority` (string) and `labels` (array)
- **THEN** `plane issue create` has a required `--name`, a `--priority` string flag and a `--labels` string-slice flag

#### Scenario: Missing required flag
- **WHEN** the user runs `plane issue create -p FOO` without `--name`
- **THEN** Cobra fails with `required flag(s) "name" not set` before any request

### Requirement: Parameters without their own flag
Parameters `workspace_slug`, `slug` and `project_id` SHALL get no flag; they come from `--workspace` and `--project`. A parameter whose flag name equals one of `workspace`, `project`, `output`, `api-url`, `api-key`, `verbose`, `quiet`, `strict`, `no-resolve`, `stdin`, `per-page`, `cursor`, `all`, `dry-run`, `help`, `field`, `fields`, `id-only` or `batch` SHALL get no flag either; the global flag of that name applies.

#### Scenario: Cursor query parameter
- **WHEN** the `List Labels` spec has a query parameter `cursor`
- **THEN** `plane label list` has no flag of its own for it and `--cursor` is the global pagination flag

### Requirement: Markdown flags for HTML parameters
For a parameter ending in `_html`, the command SHALL register two mutually exclusive string flags: `--<base>` taking Markdown and `--<base>-html` taking raw HTML (for `description_html`: `--description` and `--description-html`). When a plain parameter has the same name as the Markdown flag, it SHALL get no flag of its own. An `_html` parameter SHALL never be marked required.

#### Scenario: Both forms given
- **WHEN** the user passes both `--description` and `--description-html`
- **THEN** Cobra rejects the command because the flags are mutually exclusive

### Requirement: Markdown conversion
A Markdown flag value SHALL be converted to HTML with CommonMark before sending. A raw HTML flag value SHALL be sent unchanged. When both are absent the parameter SHALL be left out of the body.

#### Scenario: Markdown description
- **WHEN** the user runs `plane issue create -p FOO --name Bug --description "**bold**"`
- **THEN** the request body contains `"description_html":"<p><strong>bold</strong></p>\n"`

### Requirement: Help annotations
In a Mode A command's flag help, a work-item reference parameter (as defined by name resolution for the command's topic) SHALL end with ` (accepts UUID or sequence ID, e.g. PROJ-42)`, and any other name-resolvable parameter with ` (accepts name or UUID)`. A parameter with known enum values SHALL end with ` (one of: <v1>, <v2>, …)`. A parameter with no description SHALL use its name.

#### Scenario: Priority help
- **WHEN** the cached spec gives `priority` the enum `urgent, high, medium, low, none`
- **THEN** `plane issue create --help` shows `--priority` with `(one of: urgent, high, medium, low, none)`

#### Scenario: Work-item resource id help
- **WHEN** the user runs `plane issue get --help` and the cached spec's path parameter is `resource_id`
- **THEN** stdout shows `--resource-id` with `(accepts UUID or sequence ID, e.g. PROJ-42)`, while `plane cycle get --help` shows `--resource-id` with no resolution annotation

### Requirement: Resolution note in long help
When a Mode A command has resolvable or work-item reference flags, its long help SHALL end with a sentence saying which kinds of values the flags accept and pointing to `plane resolution`.

#### Scenario: Relation create
- **WHEN** the user runs `plane relation create --help`
- **THEN** the long help includes `Some flags accept sequence IDs (e.g. PROJ-42) in addition to UUIDs. Run 'plane resolution' for details.`

### Requirement: Mode B lazy commands
When no cached spec exists for an entry, the subcommand SHALL be registered with flag parsing turned off. On run it SHALL fetch and parse the entry's docs page, write the spec to the cache, and then execute the request. A fetch or parse failure SHALL fail with `fetching spec: …`.

#### Scenario: First use without a cache
- **WHEN** the spec cache is empty and the user runs `plane state list -p FOO`
- **THEN** the states are printed and the next run uses Mode A

### Requirement: Mode B progress messages
A Mode B command SHALL print `Fetching API spec for '<topic> <cmd>'...` to stderr before fetching, and after success `hint: spec cached for 'plane <topic> <cmd>'. Run again for full flag support and --help.` The hint SHALL be suppressed by `--quiet`/`-q`. The fetching message SHALL be printed even with `-q` on the command line, because Mode B applies global flags only after the spec is fetched.

#### Scenario: Quiet first use
- **WHEN** the user runs `plane sticky list -q` with no cached spec
- **THEN** stderr shows `Fetching API spec for 'sticky list'...` but not the hint

### Requirement: Mode B help
`--help` or `-h` on a Mode B command SHALL fetch and cache the spec and print generated help to stdout: `Usage: plane <topic> <cmd> [flags]`, `<METHOD> <path>`, `Source: <url>`, the flags with their hints, a name-resolution summary when relevant, and the global flags.

#### Scenario: Help in Mode B
- **WHEN** the user runs `plane state create --help` with no cached spec
- **THEN** stdout starts with `Usage: plane state create [flags]` and the spec is cached

### Requirement: Mode B argument parsing
Mode B SHALL accept `--name=value`, `--name value` and `-n value` forms. A flag followed by nothing, or by an argument starting with `-`, SHALL be read as `true`. For a `string[]` parameter, values SHALL be split on commas and repeated flags SHALL add to the list. Unknown flags SHALL be accepted and ignored. A missing required parameter SHALL fail with `required flag --<name> not provided`.

#### Scenario: Comma list
- **WHEN** a Mode B create command is run with `--labels a,b --labels c`
- **THEN** the body's `labels` is `["a","b","c"]`

#### Scenario: Value starting with a dash
- **WHEN** a Mode B command is run with `--name -draft`
- **THEN** `name` is read as `true` and `-draft` as a separate flag

### Requirement: Mode B value types and global flags
In Mode B, a boolean parameter SHALL be true only for `true`, `1` or `yes`, and a number that does not parse SHALL be sent as 0. Global flags (long and short forms) SHALL be applied as on any other command. Mode B SHALL ignore `--all` and fetch a single page.

#### Scenario: All pages not supported
- **WHEN** the user runs a Mode B list command with `--all`
- **THEN** only the first page is fetched and printed

### Requirement: Background spec refresh
When a Mode A command's cached spec is older than 24 hours, the CLI SHALL re-fetch and re-cache it in the background at startup. Before exiting, the CLI SHALL wait up to 5 seconds for background spec and resource-cache refreshes to finish. A failed refresh SHALL leave the old spec in place silently.

#### Scenario: Stale spec
- **WHEN** a cached spec is 30 hours old and the user runs any command
- **THEN** the command runs with the old spec and the cache file is rewritten with a fresh `fetched_at` before exit

### Requirement: A bad topic does not break the CLI
If building one topic's commands panics, the CLI SHALL skip that topic, print `warning: skipped topic "<name>" due to internal error: <detail>` to stderr, and register the other topics.

#### Scenario: One corrupt spec
- **WHEN** a cached spec makes building the `cycle` topic panic
- **THEN** `plane issue list` still works and stderr carries the warning for `cycle`
