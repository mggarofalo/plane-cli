## MODIFIED Requirements

### Requirement: Which parameters are resolved
The CLI SHALL try to turn a human-readable value into a UUID for work-item references, for `state`, `module`, `cycle` and `label`, and for any other parameter ending in `_id`. The work-item references SHALL be `work_item_id`, `parent`, `issues` and `related_issue` on every topic, and `resource_id` on the `issue` and `epic` topics. `resource_id` on any other topic, and all other parameters, SHALL be sent as given.

#### Scenario: Plain parameter
- **WHEN** the user passes `--name "In Progress"`
- **THEN** no lookup is made and the value is sent as given

#### Scenario: Generic resource_id on another topic
- **WHEN** the user runs `plane cycle get -p FOO --resource-id Sprint-3 --strict`
- **THEN** no lookup is made, stderr carries no resolution warning, and the request path contains `Sprint-3`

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
