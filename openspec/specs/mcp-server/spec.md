# mcp-server Specification

## Purpose

Covers `plane mcp`, a stdio Model Context Protocol server that exposes each cached endpoint spec as a tool: tool names, descriptions, annotations and input schemas, how a tool call is turned into an API request, and how results and errors are returned.

## Requirements

### Requirement: Server start-up
`plane mcp` SHALL run a Model Context Protocol server over stdio with implementation name `plane-cli` and version `dev`. Its instructions SHALL say that each tool maps to a Plane API endpoint and that `workspace` and `project` can be set per call. Credentials SHALL not be checked at start-up. It SHALL serve until the client disconnects.

#### Scenario: Claude Code launch
- **WHEN** Claude Code starts `plane mcp --quiet` with a populated spec cache
- **THEN** stderr stays empty and the tools are listed over stdio

### Requirement: Server defaults and tool registration
The server's default workspace SHALL be `--workspace`, `PLANE_WORKSPACE` or the profile's workspace, and its default project `--project`. It SHALL register one tool per cached endpoint spec of the built-in topics, excluding `introduction` and `user`. With no tools it SHALL exit with `no endpoint specs cached; run 'plane docs update-specs' first to populate the spec cache`. Otherwise it SHALL print `plane MCP server: <n> tools registered, listening on stdio` to stderr unless `--quiet`.

#### Scenario: Empty spec cache
- **WHEN** the user runs `plane mcp` before `plane docs update-specs`
- **THEN** the process exits with code 1 and that error

### Requirement: Tool names and descriptions
Each tool SHALL be named `<topic>_<action>`, where the action is derived from the entry title as for CLI subcommands but joined with `_` (`Create Work Item` → `issue_create`, `Add Work Items` in `module` → `module_add_work_items`). The description SHALL be `<METHOD> <path> -- <entry title>`. For `issue_create` it SHALL add ` -- NOTE: modules are attached via a separate module_add_work_items call after creation; check project conventions for required modules/labels.`

#### Scenario: List tool
- **WHEN** the `List States` spec is cached
- **THEN** a tool `state_list` exists with description `GET /api/v1/workspaces/{workspace_slug}/projects/{project_id}/states/ -- List States`

### Requirement: Tool annotations
Tool annotations SHALL follow the HTTP method: GET is read-only, not destructive and idempotent; POST and PATCH are not destructive and not idempotent; PUT is not destructive and idempotent; DELETE is destructive and idempotent. Every tool SHALL set open-world to false.

#### Scenario: Delete tool
- **WHEN** a client lists `label_delete`
- **THEN** its annotations have `destructiveHint: true` and `idempotentHint: true`

### Requirement: Input schema properties
Each tool's input schema SHALL be a JSON object schema with one property per spec parameter except `workspace_slug`, `slug` and `project_id`. Types SHALL map `number` → `number`, `boolean` → `boolean`, `string[]` → array of strings, and anything else → `string`. A parameter ending in `_html` SHALL be exposed without the `_html` suffix, taking Markdown. Required parameters SHALL be listed in `required`.

#### Scenario: Create work item schema
- **WHEN** a client reads `issue_create`'s schema
- **THEN** it has `name` in `required`, a `description` string property, and no `description_html` or `project_id` property

### Requirement: Input schema descriptions and extras
Property descriptions SHALL fall back to the parameter name, and enum values SHALL be appended as ` (one of: …)` rather than given as a schema `enum`. The schema SHALL add an optional `workspace` property when the path needs a workspace, an optional `project` when it needs a project, and `page_size`, `cursor` and `all` for GET tools.

#### Scenario: Priority stays open
- **WHEN** a client reads `issue_create`'s `priority` property
- **THEN** its description ends with `(one of: urgent, high, medium, low, none)` and it has no `enum` keyword

### Requirement: Tool call context
A tool call SHALL use the `workspace` argument or the server default, and the `project` argument or the server default. A missing required workspace or project SHALL return a tool error saying it is required and how to pass it. A project that is not a hexadecimal UUID SHALL be resolved by listing projects with `per_page=100` and matching `identifier`, ignoring case; no match SHALL return `resolving project "<p>": project identifier "<p>" not found`.

#### Scenario: Per-call project
- **WHEN** a client calls `state_list` with `{"project":"DEMO"}`
- **THEN** the server resolves `DEMO` to its UUID and lists that project's states

### Requirement: Tool call arguments
Path, query and body values SHALL be read from the arguments by parameter name. A missing path value SHALL return `required path parameter "<name>" not provided`. A Markdown value for an `_html` parameter SHALL be converted to HTML, and the raw `<name>_html` argument SHALL also be accepted. POST, PATCH and PUT SHALL send `{}` when there is no body.

#### Scenario: Missing path argument
- **WHEN** a client calls `label_get` without `label_id`
- **THEN** the result is a tool error `required path parameter "label_id" not provided`

### Requirement: Tool call resolution and attachment
Name resolution in tool calls SHALL follow the CLI rules, except that failures SHALL always fall back to the literal value; there is no strict mode. A POST with `module` or `cycle` SHALL attach the created item afterwards, as the CLI does, and ignore attachment failures silently.

#### Scenario: Unknown state name
- **WHEN** a client calls `issue_create` with `{"name":"x","state":"Nope"}` and no state matches
- **THEN** the request is sent with `"state":"Nope"` and the API's answer is returned

### Requirement: Tool results
A successful call SHALL return the response JSON as one text content item, with `web_url` injected for single resources, `{}` for an empty response, and `{"status":"deleted"}` for a DELETE. Every failure (bad arguments, HTTP error, resolution of the project) SHALL return a result with `isError: true` and the error text, never a protocol error.

#### Scenario: API error
- **WHEN** a tool call gets HTTP 404 from Plane
- **THEN** the client receives `isError: true` with text `API error 404 (<url>): <body>`

### Requirement: Pagination in tools
GET tools SHALL send `per_page` from `page_size` (default 100, capped at 100) and `cursor` when given. With `all: true`, the server SHALL follow cursors and return `{"results":[…],"total_count":<n>}`, or the first response unchanged when it has no `results`.

#### Scenario: All pages
- **WHEN** a client calls `issue_list` with `{"all":true}` on a project with 150 items
- **THEN** the result's `total_count` is 150
