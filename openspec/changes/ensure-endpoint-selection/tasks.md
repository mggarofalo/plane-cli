## 1. Behaviour

- [ ] 1.1 Select create/list/update endpoints by path shape in `findEnsureSpecs`, with unit tests for cycle and module spec sets in alphabetical order, the label set (unchanged result), and the fallbacks
- [ ] 1.2 Check the real cached specs: `plane cycle ensure --help` and `plane module ensure --help` list `--name`; other topics' ensure flags are unchanged

## 2. Live

- [ ] 2.1 Extend `test_live.sh`: `plane cycle ensure --name <unique>` creates a cycle and a second run updates it, then clean up
- [ ] 2.2 Owner runs `bash test_live.sh` against a live Plane instance
