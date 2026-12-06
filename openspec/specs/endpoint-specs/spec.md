# endpoint-specs Specification

## Purpose

Covers how plane-cli turns a Plane API docs page into an endpoint spec (method, path, parameters, types, enums and status code) and how specs are stored in the per-command spec cache. Commands, the MCP server and the generated skill are all built from these specs.

## Requirements

### Requirement: Method and path
The parser SHALL take the HTTP method and path from the first text matching `GET`, `POST`, `PATCH`, `PUT` or `DELETE` followed by a path starting `/api/v1/` (case-insensitive). The path SHALL lose any query string and end in exactly one `/`.

#### Scenario: Path with a query string
- **WHEN** the page contains `GET /api/v1/workspaces/{workspace_slug}/projects/?per_page=20`
- **THEN** the spec has method `GET` and path template `/api/v1/workspaces/{workspace_slug}/projects/`

### Requirement: Method inferred from the title
When a page has no method and path, the path SHALL be empty and the method SHALL come from the entry title: titles starting `create` or `add` → POST; `list`, `get` or `search` → GET; `update` → PATCH; `delete` or `remove` → DELETE. Otherwise, titles containing `unarchive` → DELETE, titles containing `archive` (and not `list`) or `transfer` → POST, and anything else → GET.

#### Scenario: Method from title
- **WHEN** a page titled `Unarchive Cycle` has no method and path line
- **THEN** the spec's method is `DELETE`

### Requirement: Path parameters
Every `{name}` in the path template other than `{workspace_slug}` and `{project_id}` SHALL become a required string parameter located in `path`. Path parameters listed in the page text SHALL be ignored in favour of the template.

#### Scenario: Detail path
- **WHEN** the template is `/api/v1/workspaces/{workspace_slug}/projects/{project_id}/labels/{label_id}/`
- **THEN** the only path parameter is `label_id`, required

### Requirement: Inline parameter format
The parser SHALL read parameters written as a line `` `name`:required<type> `` or `` `name`:optional<type> ``. When a page has no such lines, the parser SHALL fall back to markdown tables. The next non-blank line after a parameter SHALL be its description unless it is another parameter, a heading or an enum bullet.

#### Scenario: Inline parameter
- **WHEN** a page has `` `name`:requiredstring `` followed by `Name of the label.`
- **THEN** the spec has a required string parameter `name` with that description

### Requirement: Inline parameter location
The location of an inline parameter SHALL follow the most recent heading: one containing `path param` → path, `query param` → query, `body param` → body. Parameters before any such heading SHALL be body parameters. A heading containing `scope` or `response` SHALL end parameter parsing.

#### Scenario: Response section ends parsing
- **WHEN** a parameter-like line appears under a `### Response` heading
- **THEN** it is not added to the spec

### Requirement: Enum bullets
A run of bullets of the form `` - `value` `` after an inline parameter (blank lines between bullets allowed) SHALL become the parameter's enum when it has 2 or more values.

#### Scenario: Priority enum from bullets
- **WHEN** a body parameter `` `priority`:optionalstring `` is followed by bullets `` - `urgent` `` through `` - `none` ``
- **THEN** the spec's `priority` has enum `urgent, high, medium, low, none` and an empty description

### Requirement: Table parameter format
For a table whose header row contains a name-like column (`name`, `parameter`, `field` or `property`) and a type, required or description column, each following row SHALL become a parameter. The name SHALL have backticks and `*` trimmed. Required SHALL be true for `yes`, `true`, `required`, `✓` or `✅`. The location SHALL come from nearby text mentioning query params, request body/body param/payload, or path params, defaulting to body.

#### Scenario: Table row
- **WHEN** a table row reads `| name | string | Yes | The label name |`
- **THEN** the spec has a required body parameter `name` of type `string`

### Requirement: Type normalisation
Types SHALL be normalised to four values: `string` for `string`, `str`, `uuid`, `date` and `datetime`; `number` for `integer`, `int`, `number` and `float`; `boolean` for `boolean` and `bool`; `string[]` for anything containing `array`, `[]` or `list`; and `string` for anything else.

#### Scenario: Array type
- **WHEN** a parameter's type reads `array of uuid`
- **THEN** its type is `string[]`

### Requirement: Enum from descriptions
When a parameter has no bullet enum, the parser SHALL look in its description for a list of 2 or more comma-separated words after `:`, `one of`, `value(s)`, `option(s)` or `enum`. A list containing a purely numeric value SHALL be discarded.

#### Scenario: Limits are not an enum
- **WHEN** a description reads `Number of results per page (default: 20, max: 100)`
- **THEN** the parameter has no enum

### Requirement: Status code
The spec's status code SHALL be the first 3-digit number after `Response` or `Status` in the page; when none is found it SHALL be 201 for POST, 204 for DELETE and 200 otherwise.

#### Scenario: Default for create
- **WHEN** a POST page mentions no status code
- **THEN** the spec's status code is 201

### Requirement: Spec cache files
Each parsed spec SHALL be stored at `<cache dir>/specs/<profile>/<topic>/<file>.json`. `<file>` SHALL be the entry title lower-cased, with spaces, `-` and `_` turned into `-`, other characters removed, repeated `-` collapsed and outer `-` trimmed. The file SHALL hold `fetched_at`, the docs `base_url` and the `spec`, written with mode 0600 in directories with mode 0700.

#### Scenario: File name
- **WHEN** the `issue` spec titled `Get by Sequence ID` is cached for profile `default`
- **THEN** it is written to `~/.cache/plane-cli/specs/default/issue/get-by-sequence-id.json`

### Requirement: Loading cached specs
Loading a topic SHALL read every `.json` file in its directory in file-name order and skip files that cannot be read or parsed. The stored `base_url` SHALL not be checked against the current docs URL. A spec SHALL be stale when its `fetched_at` is more than 24 hours old.

#### Scenario: Corrupt file
- **WHEN** one file in `specs/default/label/` is not valid JSON
- **THEN** the other label specs still load and that subcommand falls back to Mode B
