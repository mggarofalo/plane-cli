## MODIFIED Requirements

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

## ADDED Requirements

### Requirement: Ensure update endpoint
`ensure` SHALL update with the first PATCH, else PUT, whose path is the create path plus one `{param}/` segment, and fall back to the first PATCH, else the first PUT, when none matches.

#### Scenario: Attachment-style extra PATCH
- **WHEN** a topic caches `complete-upload` (PATCH on a nested path) before `update-thing` (PATCH on the create path plus `{resource_id}/`)
- **THEN** ensure updates with `update-thing`
