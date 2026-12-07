## Context

Resolution is keyed on the parameter name alone (`issueRefParams`, `IsResolvableParam`, `paramResolutionHint`). `resource_id` is a generic primary-key name that Plane uses on many topics, so its meaning depends on the topic.

## Decisions

- **`internal/cmdgen`: `ResolutionParam(topic, param string) string`.** Returns the name resolution should treat the parameter as: `work_item_id` for `resource_id` on a work-item topic (`issue`, `epic`), `""` (never resolve) for `resource_id` elsewhere, and the parameter itself otherwise. Every caller maps the name through it first, then uses the existing name-keyed helpers unchanged. This keeps one authoritative rule and leaves the existing tables alone.
- **Callers:** `buildURL` and `buildURLFromArgs` (CLI path params), `BuildTopicCommand` flag hints and `GenerateHelp` (`internal/cmdgen`), `internal/skillgen` flag tables, and `internal/mcpserver` `buildURLFromMap`. `resolveIfNeeded` returns the value unchanged for `""`.
- **Epic:** epics are work items and share sequence IDs, so `epic` is a work-item topic. Confirmed only by reading Plane's API; the live test covers it.
- **MCP server:** needs the same change because it reimplements path substitution; it calls the new cmdgen function.

## Risks

- If a future Plane docs revision uses `resource_id` for a work-item sub-resource on the `issue` topic (for example a comment id), it would be treated as a work item. Only values matching the sequence-ID pattern are affected, and a failed lookup falls back to the literal as before.
