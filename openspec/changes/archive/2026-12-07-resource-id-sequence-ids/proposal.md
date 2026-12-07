## Why

Plane's docs now name the work-item path parameter `resource_id`, so `plane issue get|update|delete` take `--resource-id`. That name is not on the work-item reference list, so `--resource-id FOO-42` goes through the generic `_id` lookup (kind `resource`, which has no list endpoint), warns, and is sent literally into the URL. Getting an issue by `PROJ-42` — the headline workflow in the generated skill and in `plane resolution` — does not work. On other topics the same generic parameter makes a lookup that can never succeed and prints a misleading warning.

## What Changes

- Whether a parameter is a work-item reference now depends on the topic as well as the name. `resource_id` on the `issue` and `epic` topics (whose resource is a work item) is a work-item reference, so `FOO-42` resolves through the sequence-ID lookup.
- `resource_id` on any other topic is sent as given: no name lookup and no warning (including under `--strict`).
- Help annotations, the long-help resolution note and the generated skill's flag tables follow the same rule, so `--resource-id` on `issue get` advertises sequence IDs.
- The MCP server applies the same rule to tool-call path parameters.
- One function in `internal/cmdgen` owns the rule; the CLI executor, help, skill generator and MCP server all call it.

Compatibility: `--resource-id` values on `issue`/`epic` that look like `PROJ-42` now reach the API as UUIDs instead of literals (previously always a 404). On other topics, `--strict` no longer fails for a non-UUID `--resource-id`; the API's own error (usually 404) is returned instead. Flag names, stdout format and MCP tool schemas are unchanged; the generated skill gains a note on `--resource-id` for issue and epic commands.

## Out of scope

- Name lookup for `resource_id` on other topics (for example cycle or module names on `cycle get`).
- Renaming the flag back to `--work-item-id`.
