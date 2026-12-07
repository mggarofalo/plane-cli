# name-resolution Specification

## Purpose

Covers turning human-readable values (state, label, cycle, module and member names, project identifiers and sequence IDs such as PROJ-42) into the UUIDs the Plane API needs, the `--strict` and `--no-resolve` controls, the on-disk resource cache with its 1-hour and 7-day limits, and the `plane cache` and `plane resolution` commands.

## Requirements

### Requirement: Which parameters are resolved
The CLI SHALL try to turn a human-readable value into a UUID for work-item references, for `state`, `module`, `cycle` and `label`, and for any other parameter ending in `_id`. The work-item references SHALL be `work_item_id`, `parent`, `issues` and `related_issue` on every topic, and `resource_id` on the `issue` and `epic` topics. `resource_id` on any other topic, and all other parameters, SHALL be sent as given.

#### Scenario: Plain parameter
- **WHEN** the user passes `--name "In Progress"`
- **THEN** no lookup is made and the value is sent as given

#### Scenario: Generic resource_id on another topic
- **WHEN** the user runs `plane cycle get -p FOO --resource-id Sprint-3 --strict`
- **THEN** no lookup is made, stderr carries no resolution warning, and the request path contains `Sprint-3`

### Requirement: UUIDs and arrays
A value that is 36 characters long with `-` at positions 9, 14, 19 and 24 SHALL be treated as a UUID and used as given. For `string[]` parameters, only the work-item reference `issues` SHALL be resolved, element by element; other arrays such as `labels` and `assignees` SHALL be sent as given.

#### Scenario: UUID passes through
- **WHEN** the user passes `--state-id 3f2b8c1e-0000-4000-8000-000000000001`
- **THEN** no lookup request is made

#### Scenario: Label array not resolved
- **WHEN** the user passes `--labels Bug,Docs` on `plane issue create`
- **THEN** the body's `labels` is `["Bug","Docs"]`, unresolved

### Requirement: Sequence IDs for work-item references
For work-item reference parameters, a value matching `^[A-Za-z][A-Za-z0-9]*-\d+$` (for example `PROJ-42`) SHALL be resolved by calling `GET /api/v1/workspaces/<workspace>/work-items/<value>/` and using the `id` field of the response.

#### Scenario: Parent by sequence ID
- **WHEN** the user runs `plane relation create -p FOO --work-item-id FOO-7 --relation-type blocked_by --issues FOO-3`
- **THEN** both `FOO-7` and `FOO-3` are replaced by their UUIDs

#### Scenario: Generic resource_id is not a work-item reference
- **WHEN** the user runs `plane module get -p FOO --resource-id FOO-42`
- **THEN** no sequence-ID lookup is made and the request path contains `FOO-42`

#### Scenario: Work item by sequence ID
- **WHEN** the user runs `plane issue get -p FOO --resource-id FOO-42`, whose path parameter the docs name `resource_id`
- **THEN** the CLI looks up `FOO-42`, the request path contains its UUID, and the work item is printed to stdout with exit code 0

#### Scenario: Sequence ID does not exist
- **WHEN** `FOO-9999` returns 404 from the lookup
- **THEN** the CLI warns and sends `FOO-9999` as given, or fails with exit code 4 under `--strict`

### Requirement: Name lookup by resource kind
For other resolvable parameters, the resource kind SHALL be the parameter name without `_id`. Under `/api/v1/workspaces/<workspace>/`, kinds `state`, `label`, `cycle` and `module` SHALL be looked up in `projects/<project>/states/`, `labels/`, `cycles/` or `modules/`, `member` in `members/`, and `project` in `projects/`. Any other kind (for example `assignee` or `resource`) SHALL have no lookup and SHALL count as a resolution failure, as SHALL a project-scoped kind when no project is set.

#### Scenario: Unsupported kind
- **WHEN** a command has an `assignee_id` parameter and the user passes `"Jane Doe"`
- **THEN** the CLI warns that `"Jane Doe"` could not be resolved and sends it as given

### Requirement: Name matching
A lookup SHALL request one page with the server's default page size, without a `per_page` parameter. The match SHALL be the first item whose `name`, `display_name` or `identifier` equals the value, ignoring case.

#### Scenario: State by name
- **WHEN** the user runs `plane issue update -p FOO --resource-id <uuid> --state "in progress"` and the project has a state named `In Progress`
- **THEN** the body's `state` is that state's UUID

### Requirement: Failed resolution
When resolution fails (no match, no list endpoint, or an API error), the CLI SHALL print `Warning: could not resolve "<value>" for <param>; passing literal value` to stderr, even with `--quiet`, and send the value as given. With `--strict`, it SHALL instead fail with a resolution error and exit code 4. With `--no-resolve`, the CLI SHALL skip all name, sequence-ID and project-identifier resolution and send every value as given.

#### Scenario: Typo without strict
- **WHEN** the user passes `--state "In Progres"` and no state matches
- **THEN** stderr shows the warning, the request is sent with `"In Progres"`, and the API's error decides the exit code

#### Scenario: Typo with strict
- **WHEN** the same command runs with `--strict`
- **THEN** no write request is sent and the exit code is 4

### Requirement: Resource cache location
Name lookups for kinds `states`, `labels`, `cycles`, `modules`, `members` and `projects` SHALL use an on-disk cache at `<cache dir>/resources/<profile>/<workspace>/<project UUID or _>/<kind>.json`, where the cache dir is `$XDG_CACHE_HOME/plane-cli` or `~/.cache/plane-cli`. Each file SHALL hold `fetched_at` and entries with `id`, `name`, `display_name` and `identifier`. A corrupt cache file SHALL be treated as missing.

#### Scenario: Cache file path
- **WHEN** a state is resolved for workspace `acme` and project `<uuid>` under profile `default`
- **THEN** the states are cached in `~/.cache/plane-cli/resources/default/acme/<uuid>/states.json`

### Requirement: Resource cache freshness
A cache younger than 1 hour SHALL be fresh. A cache between 1 hour and 7 days old SHALL be stale: a hit SHALL be returned at once and a background refresh started. A cache older than 7 days SHALL be ignored. A miss in a usable cache SHALL fall through to the API.

#### Scenario: Stale hit
- **WHEN** the state cache is 2 hours old and contains `Done`
- **THEN** `--state Done` resolves without waiting for the API, and the cache is refreshed before the process exits

### Requirement: Resource cache updates
After an API lookup that returns at least one item, the CLI SHALL rewrite the cache file with the fetched items. A refresh that returns no items SHALL leave the existing cache unchanged.

#### Scenario: New state not yet cached
- **WHEN** a fresh cache lacks a state created a minute ago
- **THEN** the CLI queries the API, finds the state, and rewrites the cache

### Requirement: Clearing the cache
`plane cache clear` SHALL delete the active profile's resource cache, or only one workspace's with `--workspace`/`-w`. It SHALL print `Cleared all resource caches.` or `Cleared resource cache for workspace "<ws>".` to stderr unless `--quiet`.

#### Scenario: Clear one workspace
- **WHEN** the user runs `plane cache clear -w acme`
- **THEN** only `<cache dir>/resources/<profile>/acme/` is removed

### Requirement: Showing the cache
`plane cache show` SHALL list every cache file with workspace, project, kind, entry count, fetch time and status (`fresh`, `stale` or `expired`). In table format it SHALL print columns `WORKSPACE PROJECT KIND COUNT FETCHED STATUS`, with `(workspace)` for no project and local time as `YYYY-MM-DD HH:MM:SS`. With no cache files it SHALL print `No cached resources.` to stderr (unless `--quiet`) and exit 0.

#### Scenario: Nothing cached
- **WHEN** the user runs `plane cache show` on a new machine
- **THEN** stderr shows `No cached resources.` and the exit code is 0

### Requirement: Cache listing as JSON
In JSON format, `plane cache show` SHALL print an array of objects with `workspace`, `project_id` (omitted when empty), `kind`, `count`, `fetched_at` (RFC 3339), `stale` and `expired`.

#### Scenario: Show as JSON
- **WHEN** the user runs `plane cache show -o json` with one 3-hour-old states cache
- **THEN** stdout has one object with `"kind": "states"`, `"stale": true` and `"expired": false`

### Requirement: Resolution reference
`plane resolution` SHALL print a fixed reference text to stdout covering the supported kinds and matched fields, sequence IDs, the lookup steps, cache TTLs (soft 1 hour, hard 7 days) and location, `plane cache clear`, `--no-resolve`, `--strict`, and tips for agents.

#### Scenario: Read the reference
- **WHEN** the user runs `plane resolution`
- **THEN** stdout starts with `Name Resolution` and the exit code is 0
