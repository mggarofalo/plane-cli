# request-execution Specification

## Purpose

Covers what a generated resource command does when run: requiring a workspace and project, turning a project identifier into a UUID, building the URL and body, merging a JSON body from stdin, dry runs, pagination, attaching a new work item to a module or cycle, and quiet mode.

## Requirements

### Requirement: Workspace and project requirements
A generated command whose path contains `{workspace_slug}` SHALL fail with `workspace is required. Use --workspace flag, set PLANE_WORKSPACE, or configure via 'plane auth login'` when no workspace resolves. A command whose path contains `{project_id}` SHALL fail with `project is required. Use --project flag` when `--project`/`-p` is not given.

#### Scenario: Project omitted
- **WHEN** the user runs `plane issue list` without `-p`
- **THEN** the command fails with `project is required. Use --project flag` and exit code 1, and no request is sent

### Requirement: Project identifier resolution
A `--project` value that is 36 characters long with four `-` SHALL be used as a project UUID. Any other value SHALL be treated as a project identifier: the CLI SHALL list the workspace's projects in one request with `per_page=100` and match `identifier` case-insensitively. Matches SHALL be remembered for the rest of the process. With `--no-resolve`, the value SHALL be used as given.

#### Scenario: Identifier
- **WHEN** the user runs `plane issue list -p demo` and the workspace has a project with identifier `DEMO`
- **THEN** the request path contains that project's UUID

### Requirement: Unknown project identifier
When no project matches, the CLI SHALL print `Warning: could not resolve project identifier "<id>"; passing literal value` to stderr, even with `--quiet`, and use the value as given. With `--strict` it SHALL instead fail with `could not resolve project identifier "<id>": no matching project found` and exit code 4.

#### Scenario: Unknown identifier under strict
- **WHEN** the user runs `plane issue list -p NOPE --strict`
- **THEN** the command fails with exit code 4 and no list request is sent

### Requirement: URL building
The CLI SHALL build the request URL from the spec's path template: `{workspace_slug}` and `{slug}` become the workspace, `{project_id}` becomes the project UUID, and every other `{param}` becomes the value of `--<param>` after name resolution. A missing path value SHALL fail with `required path parameter --<flag> not provided`. Query parameters with a non-empty flag value SHALL be added to the query string.

#### Scenario: Path parameter
- **WHEN** the user runs `plane relation list -p FOO --work-item-id FOO-42`
- **THEN** `FOO-42` is resolved to a UUID and placed in the `{work_item_id}` segment

### Requirement: Body building
For POST, PATCH and PUT, the CLI SHALL put into the body only the body parameters whose flags the user set. A string flag set to an empty string SHALL be left out. For body parameters named `project_id` or `project`, the CLI SHALL add the project UUID, and for `workspace_slug` or `workspace` the workspace slug, when the spec lists them as body parameters and the body does not already have them.

#### Scenario: Unset flags omitted
- **WHEN** the user runs `plane issue update -p FOO --resource-id <uuid> --priority high`
- **THEN** the PATCH body is `{"priority":"high"}`

#### Scenario: Project injected
- **WHEN** the cycle create spec lists `project_id` as a body parameter
- **THEN** `plane cycle create -p FOO --name S1` sends a body with `project_id` set to FOO's UUID

### Requirement: Body from stdin
With `--stdin`, POST, PATCH and PUT commands SHALL read a JSON object from stdin and merge it with the flag values, flag values winning on the same key. Stdin keys not overridden by flags SHALL go through the same name resolution as flags. Empty stdin SHALL fail with `--stdin specified but stdin is empty`, and input that is not a JSON object SHALL fail with `invalid JSON on stdin: …`. For GET and DELETE, `--stdin` SHALL be ignored.

#### Scenario: Flags override stdin
- **WHEN** stdin is `{"name":"A","priority":"low"}` and the user passes `--name B --stdin`
- **THEN** the body is `{"name":"B","priority":"low"}`

#### Scenario: State name from stdin
- **WHEN** stdin is `{"state":"In Progress"}`
- **THEN** `state` is resolved to the matching state's UUID before sending

### Requirement: Dry run
With `--dry-run`/`-n`, POST, PATCH, PUT and DELETE commands SHALL send nothing and print to stderr `DRY RUN: <METHOD> <URL>`, then `Body: <indented JSON>` when there is a body and the method is not DELETE. Name and project resolution SHALL still run. GET commands SHALL ignore `--dry-run` and send the request. Dry-run output SHALL be suppressed by `--quiet`.

#### Scenario: Preview a create
- **WHEN** the user runs `plane issue create -p FOO --name X --dry-run`
- **THEN** stderr shows `DRY RUN: POST https://…/work-items/` and then `Body:` with `{"name": "X"}` as indented JSON, stdout is empty, and the exit code is 0

#### Scenario: Dry run on a GET
- **WHEN** the user runs `plane label list -p FOO --dry-run`
- **THEN** the list request is sent and its result printed

### Requirement: Dry run shows follow-up calls
For a dry-run POST whose body has `module` or `cycle`, the CLI SHALL also print `(would also call: POST /api/v1/workspaces/<ws>/projects/<project>/modules/<id>/module-issues/ with {"issues":["<new-issue-id>"]})`, or the `cycles/<id>/cycle-issues/` form for a cycle.

#### Scenario: Preview a create into a cycle
- **WHEN** the user runs `plane issue create -p FOO --name X --cycle "Sprint 3" --dry-run`
- **THEN** stderr includes a `(would also call: POST …/cycles/<cycle UUID>/cycle-issues/ …)` line

### Requirement: Pagination
GET commands SHALL send `per_page` set to `--per-page` clamped to 1 to 100 (default 100) and `cursor` when `--cursor` is given. With `--all`, a Mode A command SHALL follow `next_cursor` while `next_page_results` is true and print one envelope `{"results":[…],"total_count":<number of results>}`. When the first response has no `results` key or is not JSON, `--all` SHALL print that response unchanged.

#### Scenario: Fetch everything
- **WHEN** the user runs `plane issue list -p FOO --all -o json` and the project has 250 work items
- **THEN** the CLI makes 3 requests and prints one envelope with 250 results and `"total_count": 250`

#### Scenario: Non-list response with --all
- **WHEN** the user runs `plane relation list -p FOO --work-item-id FOO-1 --all` and the API returns an object keyed by relation type
- **THEN** that object is printed unchanged

### Requirement: Module and cycle attachment after create
For a POST, the CLI SHALL remove non-empty string `module` and `cycle` values from the body before sending. After the create succeeds and its response is printed, it SHALL read the new resource's `id` and call `POST …/modules/<module>/module-issues/` and/or `POST …/cycles/<cycle>/cycle-issues/` with `{"issues":["<id>"]}`. PATCH and PUT SHALL send `module` and `cycle` in the body unchanged.

#### Scenario: Create into a module
- **WHEN** the user runs `plane issue create -p FOO --name X --module "Backend"`
- **THEN** the module name is resolved, the work item is created without `module` in its body, and a second request adds it to the module

### Requirement: Attachment outcome
The CLI SHALL print `Added to module.` or `Added to cycle.` to stderr when an attachment succeeds, and `Warning: issue created but failed to add to module: <err>` (or `cycle`) when it fails. All of these messages SHALL be suppressed by `--quiet`. A failed attachment SHALL not fail the command or undo the create.

#### Scenario: Attachment fails
- **WHEN** the module-issues call returns 400
- **THEN** stdout still shows the created item, stderr shows the warning, and the exit code is 0

### Requirement: Delete output
A DELETE command SHALL print `Deleted.` to stderr on success, unless `--quiet` is set, and print nothing to stdout.

#### Scenario: Delete a label
- **WHEN** the user runs `plane label delete -p FOO --label-id <uuid>` and the API returns 204
- **THEN** stderr shows `Deleted.` and the exit code is 0

### Requirement: Quiet mode
`--quiet`/`-q` SHALL suppress informational stderr messages (hints, `Deleted.`, `Created.`, `Updated.`, dry-run output, attachment messages). Name-resolution warnings SHALL still print.

#### Scenario: Quiet with a resolution miss
- **WHEN** the user runs a command with `--quiet` and `--state "Nope"` cannot be resolved
- **THEN** stderr still shows `Warning: could not resolve "Nope" for state; passing literal value`

### Requirement: Global flag conflicts
For commands whose flags Cobra parses (every command except Mode B lazy commands), the CLI SHALL reject these flag pairs as mutually exclusive: `--field`/`--fields`, `--id-only` with `--output`, `--field` or `--fields`, and `--batch` with `--dry-run`, `--field`, `--fields`, `--id-only` or `--stdin`.

#### Scenario: Batch with dry run
- **WHEN** the user runs `plane label create -p FOO --batch --dry-run`
- **THEN** Cobra rejects the command before reading stdin
