## 1. Refactor (behaviour unchanged)

- [ ] 1.1 Thread the topic name to every resolution call site for path parameters (CLI Mode A and Mode B, MCP) and to the help/skill annotation helpers

## 2. Behaviour

- [ ] 2.1 Add `cmdgen.ResolutionParam(topic, param)` and route resolution, help hints, the long-help note and skill flag tables through it, with unit tests for issue/epic `resource_id` (sequence ID resolved), other-topic `resource_id` (no lookup, no warning, no strict failure) and unchanged behaviour for other params
- [ ] 2.2 Use it in `internal/mcpserver` path substitution, with a unit test

## 3. Live

- [ ] 3.1 Extend `test_live.sh`: `plane issue get --resource-id <SEQ>` returns the created issue
- [ ] 3.2 Owner runs `bash test_live.sh` against a live Plane instance
