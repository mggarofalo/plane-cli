## Why

`ensure` takes the first cached POST spec as its create endpoint and the first GET without a resource path parameter as its list endpoint, in cache file-name (alphabetical) order. For `cycle` that is `Add Work Items` and `List Archived Cycles`, so `plane cycle ensure` has `--cycle-id` and `--issues` but no `--name`, and `plane cycle ensure --name S1` fails with `unknown flag: --name`. `module` has the same problem. Both are documented as ensure-capable in the generated skill.

## What Changes

- Endpoints are picked by path shape instead of file order:
  - **create:** the first POST whose path has no path parameter other than `workspace_slug`/`slug`/`project_id` (the collection POST); the first POST when none qualifies.
  - **list:** the first such parameter-free GET whose path equals the create path; otherwise the first parameter-free GET; otherwise the first GET.
  - **update:** the first PATCH (else PUT) whose path is the create path plus one `{param}/` segment; otherwise the first PATCH, else the first PUT.
- For cycle this picks `Create Cycle`, `List Cycles` and `Update Cycle`; for module `Create Module`, `List Modules` and `Update Module`. Topics that already worked (label, state, issue, project, …) pick the same endpoints as before.

Compatibility: `plane cycle ensure` and `plane module ensure` change their flags from the add-work-items parameters (`--cycle-id`/`--module-id`, `--issues`) to the create parameters (`--name`, …). The old flags never produced a working upsert, so nothing could rely on them. Other topics' ensure flags are unchanged. The MCP server has no ensure tool, so it is unaffected.

## Out of scope

- Changing which topics get `ensure`.
- How ensure matches, updates or reports a resource.
