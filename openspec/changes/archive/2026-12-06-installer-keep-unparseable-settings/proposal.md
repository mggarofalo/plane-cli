## Why

With `--with-mcp` (`install.sh`) or `PLANE_WITH_MCP=1` (`install.ps1`), an existing `~/.claude/settings.json` that fails to parse — one trailing comma is enough — is replaced by a file holding only `mcpServers.plane`. Every other setting (permissions, hooks, env, other MCP servers) is lost, with no backup. An installer must never destroy a file it could not read.

## What Changes

- When `~/.claude/settings.json` exists but is not a JSON object (unparseable, or valid JSON of another type), both installers leave it byte-for-byte unchanged, print a warning naming the file on stderr (the Host stream for `install.ps1`), print the `mcpServers.plane` snippet to add by hand, and carry on with the rest of the install. This is the same handling the no-python/no-jq path already uses.
- An existing file that is empty or whitespace-only holds no settings, so it is treated as `{}` and gets `mcpServers.plane` as before.
- The `install.sh` jq path checks the file first too, so an unparseable file no longer aborts the whole install under `set -e` with a raw jq error.
- The installer CI workflow gains a corrupt-settings test for each installer.

Compatibility: the installers' exit code is unchanged (0 when the binary installs). Nothing that scripts or agents rely on in the CLI itself changes. A corrupt settings file previously ended up with `mcpServers.plane` registered; it now stays as it was and the user adds the entry by hand after fixing it.

## Out of scope

- Repairing or reformatting the user's settings file.
- Writing backup copies of settings files that do parse.
- Changing where the MCP entry is written (`~/.claude/settings.json`) or its contents.
