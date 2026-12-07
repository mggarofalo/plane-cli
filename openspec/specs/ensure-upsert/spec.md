# ensure-upsert Specification

## Purpose

Covers the generated `ensure` subcommand: an idempotent create-or-update that looks for an existing resource by a match field and either updates it or creates a new one. Includes which endpoints it picks, which currently goes wrong for topics such as `cycle`.

## Requirements

### Requirement: Which topics get ensure
A topic SHALL get an `ensure` subcommand when it is not one of `activity`, `comment`, `attachment`, `link`, `worklog`, `epic`, `relation`, `page` or `member`, and its cached specs include at least one POST and at least one GET. Topics without cached specs SHALL get no `ensure`.

#### Scenario: Label ensure
- **WHEN** the label specs are cached
- **THEN** `plane label ensure` exists with short help `Create or update a label (idempotent upsert)`

#### Scenario: Excluded topic
- **WHEN** the comment specs are cached
- **THEN** `plane comment ensure` does not exist

### Requirement: Endpoint selection
`ensure` SHALL pick endpoints by path shape; a collection path is one whose only path parameters are `workspace_slug`, `slug` or `project_id`. Create SHALL be the first POST on a collection path (else the first POST). List SHALL be the first GET on the create path (else the first GET on any collection path, else the first GET). "First" SHALL mean cache file-name order.

#### Scenario: Label endpoints
- **WHEN** the label specs `create-label`, `list-labels`, `get-label`, `update-label` and `delete-label` are cached
- **THEN** ensure creates with `Create Label`, lists with `List Labels` and updates with `Update Label`

#### Scenario: Cycle picks the wrong endpoints
- **WHEN** the cycle specs are cached, including `add-work-items`, `archive-cycle`, `create-cycle`, `list-archived-cycles` and `list-cycles`
- **THEN** ensure creates with `Create Cycle`, lists with `List Cycles` and updates with `Update Cycle`, so `plane cycle ensure --help` prints `--name` to stdout and no `--issues` flag

#### Scenario: Module endpoints
- **WHEN** the module specs are cached, including `add-work-items`, `archive-module`, `create-module`, `list-archived-modules` and `list-modules`
- **THEN** ensure creates with `Create Module` and lists with `List Modules`, and `plane module ensure -p FOO --name M1 --dry-run` exits 0

### Requirement: Ensure flags
`ensure` SHALL register `--match-field` (default `name`) and one flag per parameter of the create spec, with the same naming, typing, Markdown/HTML pairing and global-flag skipping as other generated commands. It SHALL not mark any flag required and SHALL not add resolution or enum hints.

#### Scenario: Flags mirror create
- **WHEN** the user runs `plane label ensure --help`
- **THEN** the flags include `--match-field`, `--name` and `--color`

### Requirement: Ensure body
`ensure` SHALL build the body like a create command: flag values first, then the `--stdin` merge, then `project_id`/`workspace_slug` injection. Resolution failures in ensure flags SHALL not stop the command; with `--strict`, a flag whose value cannot be resolved SHALL be sent as an empty string.

#### Scenario: Strict with an unknown parent
- **WHEN** the user runs `plane label ensure -p FOO --name x --parent FOO-999 --strict` and `FOO-999` does not exist
- **THEN** the command does not fail on resolution and sends `"parent":""`

### Requirement: Match value
The match value SHALL be the body's `<match-field>` value, or its `<match-field>_id` value when the first is absent. A missing match value SHALL fail with `match field "<field>" not provided; set --<flag> or use --match-field to specify a different field`. A non-string match value SHALL fail with `match field "<field>" value must be a string, got <type>`.

#### Scenario: No name given
- **WHEN** the user runs `plane label ensure -p FOO --color "#fff"`
- **THEN** the command fails with `match field "name" not provided; set --name or use --match-field to specify a different field`

### Requirement: Finding an existing resource
`ensure` SHALL page through the list endpoint with `per_page=100`, following `next_cursor` while `next_page_results` is true, and take the first item whose match field equals the match value, ignoring case. When the list request fails, it SHALL print `Warning: could not list existing <topic> resources: <err>; attempting create` to stderr and create.

#### Scenario: Match on another field
- **WHEN** the user runs `plane state ensure -p FOO --match-field group --group backlog --name Icebox`
- **THEN** the first state whose `group` is `backlog` is the match

### Requirement: Updating a match
When an item matches and there is an update endpoint, `ensure` SHALL send the body with PATCH (or PUT) to the update path, with every path parameter other than `workspace_slug` and `project_id` set to the matched ID. It SHALL print `Updated.` to stderr and then the response. With no update endpoint, it SHALL print `Found existing <topic> (<id>) but no update endpoint available; returning as-is.` and the result of `GET <list URL><id>/`.

#### Scenario: Label already exists
- **WHEN** the project has a label `Backend` and the user runs `plane label ensure -p FOO --name backend --color "#00FF00"`
- **THEN** the CLI PATCHes that label with `{"name":"backend","color":"#00FF00"}` and stderr shows `Updated.`

### Requirement: Creating when nothing matches
When no item matches, `ensure` SHALL POST the body to the create path, print `Created.` to stderr, print the response, and attach `module`/`cycle` as a create command does. The `Created.`, `Updated.` and warning messages SHALL be suppressed by `--quiet`.

#### Scenario: Label missing
- **WHEN** no label matches `frontend`
- **THEN** the CLI POSTs a new label and stderr shows `Created.`

### Requirement: Ensure dry run
With `--dry-run`, `ensure` SHALL send no request and print to stderr `DRY RUN: ensure <topic> (match-field=<f>, match-value=<v>)`, `Would list: GET <list URL>`, `If match found: PATCH existing resource`, `If no match: POST new resource`, and the indented body.

#### Scenario: Preview ensure
- **WHEN** the user runs `plane label ensure -p FOO --name x --dry-run`
- **THEN** no request is sent and stderr shows the four lines and the body

### Requirement: Ensure ignores batch mode
`ensure` SHALL ignore `--batch` and process only its own flags and `--stdin`.

#### Scenario: Batch flag on ensure
- **WHEN** the user runs `plane label ensure -p FOO --name x --batch`
- **THEN** stdin is not read as JSON Lines and a single ensure runs

### Requirement: Ensure update endpoint
`ensure` SHALL update with the first PATCH, else PUT, whose path is the create path plus one `{param}/` segment, and fall back to the first PATCH, else the first PUT, when none matches.

#### Scenario: Attachment-style extra PATCH
- **WHEN** a topic caches `complete-upload` (PATCH on a nested path) before `update-thing` (PATCH on the create path plus `{resource_id}/`)
- **THEN** ensure updates with `update-thing`
