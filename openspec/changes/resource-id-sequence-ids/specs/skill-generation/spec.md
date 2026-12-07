## MODIFIED Requirements

### Requirement: Flag tables
Flag tables SHALL omit `workspace_slug`, `slug` and `project_id`, name `_html` parameters by their Markdown flag, drop duplicate flag names, and sort required flags first and then alphabetically. Notes (joined by `; `) SHALL list: for `pk`, a note to find the UUID with `list`; `accepts name or UUID` for resolvable parameters, `accepts UUID or sequence ID (e.g. PROJ-42)` for the topic's work-item references, and `enum: <values>` when the spec has an enum.

#### Scenario: Create work item table
- **WHEN** the `Create Work Item` spec is cached with `name` required and `priority` with an enum
- **THEN** `--name` is the first row with Required `yes`, and the `--priority` row's notes read `enum: urgent, high, medium, low, none`

#### Scenario: Get work item table
- **WHEN** the `Get Work Item` spec is cached with path parameter `resource_id`
- **THEN** the `--resource-id` row's notes read `accepts UUID or sequence ID (e.g. PROJ-42)`
