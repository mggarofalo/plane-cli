# value-completion Specification

## Purpose

Covers `plane complete`, which lists the valid values for priority, state and label parameters as a JSON array so agents can discover them without guessing.

## Requirements

### Requirement: Listing valid values
`plane complete --param <name>` SHALL print a compact JSON array of valid values on one line of stdout. `--param` SHALL be required. The name SHALL be trimmed and matched case-insensitively: `priority` SHALL print `["urgent","high","medium","low","none"]` with no API call; `state` SHALL print the names of the project's states; `label` or `labels` SHALL print the names of the project's labels. Any other name SHALL fail with `unsupported parameter "<name>"; supported: state, priority, label(s)`.

#### Scenario: Priority
- **WHEN** the user runs `plane complete --param priority`
- **THEN** stdout is `["urgent","high","medium","low","none"]` and the exit code is 0

#### Scenario: Unsupported
- **WHEN** the user runs `plane complete --param assignee`
- **THEN** the command fails with `unsupported parameter "assignee"; supported: state, priority, label(s)`

### Requirement: Values from the API
For `state` and `label(s)`, the command SHALL require a workspace and `--project`, resolve the project as other commands do, and fetch one page with `per_page=100` from `/api/v1/workspaces/<ws>/projects/<project>/states/` or `labels/`. It SHALL accept a paginated envelope or a plain array, and collect each item's non-empty string `name`. An empty result SHALL print `[]`. A response in neither shape SHALL fail with `parsing <resource> response: unexpected response format`.

#### Scenario: State names
- **WHEN** the user runs `plane complete --param state -p FOO` and the project has states Backlog, Todo and Done
- **THEN** stdout is `["Backlog","Todo","Done"]` in API order

#### Scenario: No project
- **WHEN** the user runs `plane complete --param labels` without `-p`
- **THEN** the command fails with `project is required. Use --project flag`
