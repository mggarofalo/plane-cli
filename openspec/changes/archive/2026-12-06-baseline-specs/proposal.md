## Why

plane-cli has no specifications. Agents changing it have to reverse-engineer behaviour from code, and nothing records which outputs, flags and exit codes scripts depend on. This change writes down what the CLI does today, so future changes can start from a spec.

## What Changes

- Add baseline specs for 15 capabilities, describing current behaviour as verified by reading the code and tests and by running the built binary against a copied spec cache.
- No application code changes. Where behaviour looks like a bug, the spec records what the code does; the suspected bugs are listed in the PR description for separate fixes.
- Out of scope: Plane's own endpoints, fields and responses (the CLI generates those from Plane's docs at runtime), the release skill, CI configuration and test_live.sh.

## Capabilities

### New Capabilities

- `authentication`: config file, keyring secrets, credential resolution order, `auth login/logout/status/session/switch`, `plane me`.
- `api-requests`: HTTP headers, timeouts, error messages, exit codes, JSON error envelope, 429 retry, verbose logging.
- `dynamic-commands`: generating topic and subcommands from the built-in topic list and cached specs (Mode A and Mode B).
- `request-execution`: running a generated command: workspace and project, URL and body building, `--stdin`, `--dry-run`, pagination, module/cycle attachment.
- `name-resolution`: names and sequence IDs to UUIDs, `--strict`/`--no-resolve`, the resource cache and `plane cache`, `plane resolution`.
- `batch-mode`: `--batch` JSON Lines input and per-line results.
- `ensure-upsert`: the generated `ensure` subcommand.
- `output-formatting`: JSON and table output, `--field`, `--fields`, `--id-only`, `web_url` injection.
- `api-docs`: `plane docs` browsing, the docs index and its cache, `update`, `update-specs`, `list-specs`.
- `endpoint-specs`: parsing docs pages into endpoint specs and the per-command spec cache.
- `mcp-server`: `plane mcp` tools, schemas, annotations and execution.
- `skill-generation`: `plane skills generate`.
- `self-update`: `--version`, `plane update`, background update notice.
- `value-completion`: `plane complete`.
- `installation`: release artifacts and the `install.sh`/`install.ps1` installers.

### Modified Capabilities

None.

## Impact

Adds `openspec/specs/` only. No change to code, flags, output or the generated skill.
