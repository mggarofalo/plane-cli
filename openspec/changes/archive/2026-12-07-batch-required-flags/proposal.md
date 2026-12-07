## Why

Cobra checks required flags before a command's `RunE`, and `--batch` is only seen inside `RunE`. So a cached (Mode A) create command with a required parameter rejects `--batch` unless the required flag is also passed, and then ignores that value: `echo '{"name":"a"}' | plane label create -p FOO --batch` fails with `required flag(s) "name" not set`. Batch mode is unusable on the main create commands without an undocumented placeholder flag.

## What Changes

- Mode A commands check their required flags themselves, inside the command, instead of through Cobra's `MarkFlagRequired`. The check is skipped with `--batch`, where each JSON line supplies the fields.
- Without `--batch`, a missing required flag fails exactly as before: `required flag(s) "<a>", "<b>" not set` (flag names sorted), exit code 1, before any request is made.
- A placeholder required flag passed with `--batch` is still accepted and still ignored.

Compatibility: no flag, output or exit-code change outside `--batch`. With `--batch`, commands that used to fail now run. Shell completion no longer lists required flags first for generated commands, since Cobra's required annotation is no longer set.

## Out of scope

- `--stdin` (single request with a JSON body), which still requires the flags.
- Per-line path parameters in batch mode.
