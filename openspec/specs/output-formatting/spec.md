# output-formatting Specification

## Purpose

Covers what generated commands print to stdout: choosing JSON or table output, the auto-built tables, the `--field`, `--fields` and `--id-only` extractors that scripts use, and the `web_url` added to single resources.

## Requirements

### Requirement: Output format selection
Commands that print data SHALL use `--output`/`-o` when given: `table` selects table output and any other value selects JSON. Without `-o`, they SHALL print tables when stdout is a terminal and JSON otherwise. Data SHALL go to stdout; messages, hints, warnings and errors SHALL go to stderr.

#### Scenario: Piped output
- **WHEN** the user runs `plane state list -p FOO | jq .`
- **THEN** stdout is JSON

#### Scenario: Unknown format value
- **WHEN** the user runs `plane state list -p FOO -o yaml`
- **THEN** stdout is JSON

### Requirement: JSON output
JSON output for generated commands SHALL be the API response passed through and re-indented with two spaces, without HTML escaping (`<`, `>` and `&` stay literal). For single-resource responses it SHALL include the injected `web_url` field.

#### Scenario: HTML in a description
- **WHEN** a work item's `description_html` is `<p>x</p>`
- **THEN** the JSON output shows `"<p>x</p>"`, not `<p>`

### Requirement: Dynamic table rows
Table output for generated commands SHALL take rows from the response's `results` array, from a top-level array, or from a single object (one row). The table SHALL have no outer border and title-case headers with `_` replaced by spaces (`created_at` → `Created At`). When there are no rows or no usable columns, the CLI SHALL print `Table format not available for this response; showing JSON:` and then the JSON.

#### Scenario: Empty list
- **WHEN** a list returns `{"results": []}` and output is a table
- **THEN** stdout shows the fallback line followed by the JSON

### Requirement: Dynamic table columns
Columns SHALL be chosen from the first row. First come, in this order, those of `id`, `name`, `identifier`, `sequence_id`, `priority`, `state`, `status`, `display_name`, `email`, `role`, `created_at`, `start_date`, `end_date`, `target_date` and `is_archived` whose value is a string, number, boolean or null, up to 7. When that gives fewer than 3, other simple-valued keys SHALL be added, in no fixed order, up to 7.

#### Scenario: Work item list
- **WHEN** the user runs `plane issue list -p FOO` in a terminal
- **THEN** the table has columns such as `Id`, `Name`, `Sequence Id`, `Priority`, `State` and `Created At`

### Requirement: Table cell values
In dynamic tables, an `id` that looks like a UUID SHALL show its first 8 characters. Columns ending in `_at` or `_date` SHALL show only the part before `T`. Whole numbers SHALL print without decimals. Values in columns ending in `_html` SHALL be converted from HTML to Markdown. A null `state` or `status` SHALL show `state_detail.name` when present.

#### Scenario: Timestamp
- **WHEN** `created_at` is `2026-03-01T09:30:00Z`
- **THEN** the cell shows `2026-03-01`

### Requirement: Table cell width and alignment
A cell longer than its column limit SHALL be cut to the limit minus 3 bytes followed by `...`. The limit SHALL be 10 for `_at` and `_date` columns and 50 for others. Columns `sequence_id`, `sort_order`, `point`, `total_pages` and `total_count` SHALL be right-aligned.

#### Scenario: Long name
- **WHEN** a work item's name is 60 characters long
- **THEN** its table cell shows the first 47 characters followed by `...`

### Requirement: Single field extraction
`--field <path>` SHALL print raw values one per line: strings without quotes, whole numbers without decimals, booleans as `true`/`false`, null as an empty line, and objects or arrays as compact JSON. The path SHALL be dotted and MAY index arrays (`results.0.name`).

#### Scenario: Nested value
- **WHEN** a response is `{"id":"x","state_detail":{"name":"Done"}}` and the user passes `--field state_detail.name`
- **THEN** stdout is `Done` with no quotes

### Requirement: Field path lookup order
The `--field` path SHALL first be resolved against the whole response, so envelope keys like `total_count` work. When that fails and the response is a list, it SHALL be resolved against each item, one line per item. A path found nowhere SHALL fail with `field "<path>" not found in response` and print nothing. A list with zero items SHALL print nothing and succeed.

#### Scenario: Name per item
- **WHEN** the user runs `plane state list -p FOO --field name` and there are 5 states
- **THEN** stdout has 5 lines, one name each

#### Scenario: Envelope key
- **WHEN** the user runs `plane issue list -p FOO --all --field total_count`
- **THEN** stdout is the count on one line

#### Scenario: Typo in the path
- **WHEN** the user runs `plane state list -p FOO --field nmae`
- **THEN** the command fails with `field "nmae" not found in response`, exit code 1, and stdout is empty

### Requirement: Multiple field extraction
`--fields a,b,c` SHALL print tab-separated values: a header line with the paths as given, then one line per item (or one line for a single object). Values SHALL be formatted as for `--field`. Paths SHALL be resolved per item only, and a path missing from an item SHALL give an empty cell rather than an error. Empty entries in the comma list SHALL be ignored.

#### Scenario: TSV export
- **WHEN** the user runs `plane state list -p FOO --fields id,name,group`
- **THEN** stdout starts with `id\tname\tgroup` and has one tab-separated line per state

### Requirement: ID only
`--id-only` SHALL print the `id` field with no trailing newline for a single object, and one `id` per line (no trailing newline after the last) for a list.

#### Scenario: Capture a new ID
- **WHEN** the user runs `ID=$(plane issue create -p FOO --name X --id-only)`
- **THEN** `$ID` holds the new work item's UUID

### Requirement: When web URLs are added
The CLI and MCP server SHALL add a `web_url` field to a response that is a single JSON object with a string `id`, no `results` key and no existing `web_url`, when the path template's last named segment is one of `work-items`, `cycles`, `modules`, `pages`, `labels`, `states`, `projects` or `initiatives`. Project-scoped kinds SHALL need a project. Other responses SHALL be left unchanged.

#### Scenario: List responses untouched
- **WHEN** a list command returns a paginated envelope
- **THEN** no `web_url` is added

### Requirement: Web URL shape
The web base SHALL be the API base URL, except that `api.plane.so` SHALL become `app.plane.so`. The URL SHALL be `<web>/<ws>/projects/<project>/issues/<id>` for work items; `<web>/<ws>/projects/<project>/<cycles|modules|pages>/<id>`; `<web>/<ws>/projects/<project>/settings/labels/<id>` and `…/settings/states/<id>`; `<web>/<ws>/projects/<id>/issues/` for projects; and `<web>/<ws>/initiatives/<id>` for initiatives.

#### Scenario: Created work item on Plane Cloud
- **WHEN** the API URL is `https://api.plane.so`, the workspace is `acme`, and an issue create returns `{"id":"abc…"}`
- **THEN** the printed object has `"web_url":"https://app.plane.so/acme/projects/<project UUID>/issues/abc…"`
