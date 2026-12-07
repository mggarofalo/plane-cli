# batch-mode Specification

## Purpose

Covers `--batch`, which sends one create or update request per line of JSON Lines on stdin and reports one JSON result per line, so agents can make many changes in one command.

## Requirements

### Requirement: Batch input
With `--batch`, a generated POST, PATCH or PUT command SHALL read stdin as JSON Lines and send one request per non-blank line, using the line's JSON object as the body. Blank lines SHALL be skipped. Lines up to 1 MB SHALL be accepted. `--batch` on a GET or DELETE command SHALL fail with `--batch is only supported for POST, PATCH, and PUT methods (got <METHOD>)` before reading stdin.

#### Scenario: Create three states
- **WHEN** stdin holds three lines `{"name":"a"}`, `{"name":"b"}` and `{"name":"c"}` and the user runs `plane state create -p FOO --batch` as a Mode B command
- **THEN** the CLI sends three POST requests in input order

#### Scenario: Batch on a list command
- **WHEN** the user runs `plane label list -p FOO --batch`
- **THEN** the command fails with `--batch is only supported for POST, PATCH, and PUT methods (got GET)`

### Requirement: Required flags in Mode A
A Mode A command SHALL fail with `required flag(s) "<a>", "<b>" not set` (names sorted) and exit code 1, before any request, when a required flag is missing, except with `--batch`, where required flags SHALL not be needed. Flag values given alongside `--batch` SHALL be ignored; only the stdin lines are sent.

#### Scenario: Batch create without the required flag
- **WHEN** the cached `Create Label` spec requires `name` and the user pipes `{"name":"a"}` into `plane label create -p FOO --batch`
- **THEN** one label is created from the line, stdout carries `{"result":…}` and stderr ends with `1 succeeded, 0 failed`

#### Scenario: Placeholder flag
- **WHEN** the user runs `plane label create -p FOO --name unused --batch` with two lines on stdin
- **THEN** two labels are created from the lines and `unused` is not sent

#### Scenario: Missing required flag without batch
- **WHEN** the user runs `plane label create -p FOO` without `--name`
- **THEN** stderr shows `required flag(s) "name" not set`, the exit code is 1, and no request is sent

### Requirement: One URL for the whole batch
The request URL SHALL be built once from the workspace and project; per-line path parameters SHALL not be supported. When the path template still has a `{…}` placeholder after `{workspace_slug}` and `{project_id}` are filled, the command SHALL fail with `--batch requires all path parameters to be provided via global flags; unresolved: <path>`.

#### Scenario: Batch update needs an ID per line
- **WHEN** the user runs `plane issue update -p FOO --resource-id <uuid> --batch`
- **THEN** the command fails because `{resource_id}` is unresolved; the `--resource-id` value is not used

### Requirement: Line bodies are sent as given
Each line's body SHALL get the usual `project_id`/`workspace_slug` injection when the spec lists those as body parameters. Values in batch lines SHALL not go through name resolution, Markdown conversion or module/cycle attachment.

#### Scenario: State name in a batch line
- **WHEN** a batch line holds `{"name":"x","state":"Todo"}`
- **THEN** `state` is sent as the literal string `Todo`

### Requirement: Per-line results
For each processed line, the CLI SHALL write one compact JSON line to stdout: `{"result":<response>}` on success (`{"result":{}}` when the response has no body), or `{"error":{"message":"<text>","code":<HTTP status>}}` on failure, with `code` omitted when there is no HTTP status. A line that is not a JSON object SHALL produce `{"error":{"message":"invalid JSON: …"}}`. A failed line SHALL never stop the batch.

#### Scenario: One bad line
- **WHEN** the second of three lines is `not json`
- **THEN** stdout has three lines, the second being an `invalid JSON` error, and the first and third requests are sent

### Requirement: Batch summary and exit code
When every line succeeds, the CLI SHALL print `<n> succeeded, 0 failed` to stderr and exit 0. When any line fails, it SHALL print `<n> succeeded, <m> failed` to stderr as the command's error and exit 1. A stdin read error SHALL fail with `reading stdin: …`.

#### Scenario: Partial failure
- **WHEN** two lines succeed and one returns HTTP 400
- **THEN** stderr ends with `2 succeeded, 1 failed` and the exit code is 1
