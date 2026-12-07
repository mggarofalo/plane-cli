## MODIFIED Requirements

### Requirement: Help annotations
In a Mode A command's flag help, a work-item reference parameter (as defined by name resolution for the command's topic) SHALL end with ` (accepts UUID or sequence ID, e.g. PROJ-42)`, and any other name-resolvable parameter with ` (accepts name or UUID)`. A parameter with known enum values SHALL end with ` (one of: <v1>, <v2>, …)`. A parameter with no description SHALL use its name.

#### Scenario: Priority help
- **WHEN** the cached spec gives `priority` the enum `urgent, high, medium, low, none`
- **THEN** `plane issue create --help` shows `--priority` with `(one of: urgent, high, medium, low, none)`

#### Scenario: Work-item resource id help
- **WHEN** the user runs `plane issue get --help` and the cached spec's path parameter is `resource_id`
- **THEN** stdout shows `--resource-id` with `(accepts UUID or sequence ID, e.g. PROJ-42)`, while `plane cycle get --help` shows `--resource-id` with no resolution annotation
