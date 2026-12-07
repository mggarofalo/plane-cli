## MODIFIED Requirements

### Requirement: MCP settings merge tools
`install.sh` SHALL merge with python3, python or jq, in that order, and with none available print the `mcpServers.plane` snippet to add by hand and finish the install.

#### Scenario: No JSON tool available
- **WHEN** `~/.claude/settings.json` exists, none of python3, python or jq is on `PATH`, and the user runs `sh install.sh --with-mcp`
- **THEN** the file is unchanged, stderr carries the snippet to add by hand, and the installer exits 0

#### Scenario: Corrupt settings file
- **WHEN** `~/.claude/settings.json` holds a trailing comma and the user runs `sh install.sh --with-mcp` with python3 available
- **THEN** the file is byte-for-byte unchanged, stderr carries a warning naming the file and the `"mcpServers": { "plane": … }` snippet, and the installer exits 0 with the binary installed

## ADDED Requirements

### Requirement: Unreadable settings file kept
When `~/.claude/settings.json` exists but is not a JSON object, both installers SHALL leave it unchanged, warn naming the file, print the snippet to add by hand, and finish the install with exit code 0. An empty or whitespace-only file SHALL be treated as `{}`.

#### Scenario: Unparseable settings file with jq only
- **WHEN** `~/.claude/settings.json` cannot be parsed, neither python3 nor python is on `PATH`, jq is, and the user runs `sh install.sh --with-mcp`
- **THEN** the file is unchanged, stderr carries the same warning and snippet, and the installer exits 0

#### Scenario: Unparseable settings file on Windows
- **WHEN** `~/.claude/settings.json` cannot be parsed and the user runs `install.ps1` with `PLANE_WITH_MCP=1`
- **THEN** the file is unchanged, the console shows a warning naming the file and the snippet, and the installer exits 0

#### Scenario: Settings file is not an object
- **WHEN** `~/.claude/settings.json` holds `[]` and the user runs `sh install.sh --with-mcp`
- **THEN** the file is unchanged and stderr carries the warning and snippet

#### Scenario: Empty settings file
- **WHEN** `~/.claude/settings.json` exists but is empty and the user runs `sh install.sh --with-mcp`
- **THEN** the file afterwards holds `mcpServers.plane` and stderr reports the merge
