## Decisions

- **Package:** `internal/cmdgen` (`factory.go`). `BuildEndpointCommand` collects the required flag names while registering flags, and its `RunE` calls `checkRequiredFlags` unless `isBatch(deps)`. The error text copies Cobra's, so scripts that match it keep working.
- **Why not unmark in `PreRunE`:** Cobra validates required flags before `PreRunE` runs, so it can't help.
- **MCP server:** has no batch mode and its own required-argument handling; no change.
