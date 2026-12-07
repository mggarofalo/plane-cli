## 1. Behaviour

- [x] 1.1 Select create/list/update endpoints by path shape in `findEnsureSpecs`, with unit tests for cycle and module spec sets in alphabetical order, the label set (unchanged result), and the fallbacks
- [x] 1.2 Check the real cached specs: `plane cycle ensure --help` and `plane module ensure --help` list `--name`; other topics' ensure flags are unchanged

## 2. Live

- [x] 2.1 Extend `test_live.sh`: `plane module ensure --name <unique>` creates a module and a second run updates the same one, then clean up (module rather than cycle: cycle create needs `--owned-by` and cycles can be disabled per project)

Owner follow-up (not a task on this branch): run `bash test_live.sh` against a live Plane instance. It creates and deletes data in the real project, so the agent did not run it.
