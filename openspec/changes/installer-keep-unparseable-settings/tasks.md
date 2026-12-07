## 1. install.sh

- [ ] 1.1 Python path: treat empty/whitespace-only as `{}`; on a parse failure or non-object, exit the helper non-zero without writing, and have `configure_mcp` print the warning and manual snippet
- [ ] 1.2 jq path: check the file parses to an object before writing; same warning and snippet otherwise; treat an empty file as `{}`
- [ ] 1.3 Share one function for the manual-snippet message between the no-tool, python and jq paths

## 2. install.ps1

- [ ] 2.1 On a parse failure or non-object, leave the file unchanged, print the warning and snippet, and skip registration; treat empty/whitespace-only as `{}`

## 3. Tests

- [ ] 3.1 `test-installers.yml`: sh tests for trailing-comma file (python), trailing-comma file (jq only), `[]` file and empty file
- [ ] 3.2 `test-installers.yml`: ps1 test for a trailing-comma file
- [ ] 3.3 shellcheck and PSScriptAnalyzer stay clean
