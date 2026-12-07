## 1. Refactor (behaviour unchanged)

- [x] 1.1 Thread the topic name to every resolution call site for path parameters (CLI Mode A and Mode B, MCP) and to the help/skill annotation helpers

## 2. Behaviour

- [x] 2.1 Add `cmdgen.ResolutionParam(topic, param)` and route resolution, help hints, the long-help note and skill flag tables through it, with unit tests for issue/epic `resource_id` (sequence ID resolved), other-topic `resource_id` (no lookup, no warning, no strict failure) and unchanged behaviour for other params
- [x] 2.2 Use it in `internal/mcpserver` path substitution, with a unit test

## 3. Live

- [x] 3.1 Extend `test_live.sh`: `plane issue get --resource-id <SEQ>` returns the created issue
- [x] 3.2 Live check against a real Plane instance: `plane issue get -p PLANECLI --resource-id PLANECLI-100 --strict` returns the work item (read-only, run by the agent). The full `bash test_live.sh` creates and deletes data, so it is left to the owner.
