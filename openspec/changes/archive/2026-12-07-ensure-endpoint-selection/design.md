## Decisions

- **Package:** `internal/cmdgen` (`ensure.go`), replacing `findSpecByMethod`-based selection in `findEnsureSpecs` with path-shape helpers. `hasResourcePathParam` also treats `slug` as a workspace parameter, since some Plane paths name it `{slug}`.
- **Why path shape, not titles:** entry titles come from Plane's docs and vary ("Create Cycle", "Add Customer"), while REST collection paths are stable: the create POST and the list GET share the collection path, and the detail PATCH extends it by one id segment.
- **Fallbacks** keep today's behaviour for any topic whose paths don't fit the pattern, so no topic loses `ensure`.
- **MCP server:** has no ensure path; no change.
