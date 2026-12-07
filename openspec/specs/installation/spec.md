# installation Specification

## Purpose

Covers how plane-cli reaches users: the release archives and checksums built for each tag, the `install.sh` and `install.ps1` installers, their optional registration of the MCP server in Claude Code settings, and the set-up they run after installing.

## Requirements

### Requirement: Release artifacts
Each release SHALL publish a `plane` binary built with `CGO_ENABLED=0` for linux, darwin and windows on amd64 and arm64, packed as `plane_<version>_<os>_<arch>.tar.gz` (`.zip` for windows), and a `checksums.txt` with SHA-256 sums for every archive. Pushing a tag matching `v*` SHALL trigger the release.

#### Scenario: Apple Silicon archive
- **WHEN** v0.7.0 is released
- **THEN** the release has `plane_0.7.0_darwin_arm64.tar.gz` listed in `checksums.txt`

### Requirement: Unix installer platform and download
`install.sh` SHALL support Linux and macOS on x86_64/amd64 and aarch64/arm64, failing with `Unsupported operating system` or `Unsupported architecture` otherwise. It SHALL need `curl`, `tar`, and `sha256sum` or `shasum`. It SHALL read the latest release from the GitHub API (or `PLANE_RELEASE_API_URL`) and download the matching archive and `checksums.txt` (from `PLANE_DOWNLOAD_BASE_URL` when set).

#### Scenario: Unsupported platform
- **WHEN** the installer runs on FreeBSD
- **THEN** it stops with `Unsupported operating system: FreeBSD`

### Requirement: Unix installer checksum
`install.sh` SHALL stop with an error and install nothing when the archive is missing from `checksums.txt` or its SHA-256 differs.

#### Scenario: Checksum mismatch
- **WHEN** the downloaded archive's SHA-256 differs from `checksums.txt`
- **THEN** the installer stops with an error and installs nothing

### Requirement: Unix install location
`install.sh` SHALL install to `--prefix DIR` when given, else `/usr/local/bin` when run as root, else `~/.local/bin`. It SHALL print an `export PATH=…` hint when that directory is not on `PATH`. Unknown options SHALL fail with `Unknown option: <opt>`.

#### Scenario: Non-root install
- **WHEN** a non-root user runs `curl -fsSL …/install.sh | sh`
- **THEN** the binary is installed to `~/.local/bin/plane`

### Requirement: Windows installer
`install.ps1` SHALL work when piped through `irm … | iex`. It SHALL install to `PLANE_INSTALL_DIR` when set, else `%LOCALAPPDATA%\plane-cli`, verify the archive's SHA-256 against `checksums.txt`, and append the install directory to the user `PATH` (and the current session's) when it is not already there. `PLANE_RELEASE_API_URL` and `PLANE_DOWNLOAD_BASE_URL` SHALL override the release lookup and download base.

#### Scenario: Default Windows install
- **WHEN** a user runs `irm …/install.ps1 | iex`
- **THEN** `plane.exe` is in `%LOCALAPPDATA%\plane-cli` and that directory is on the user `PATH`

### Requirement: Optional MCP registration
With `--with-mcp` (`install.sh`) or `PLANE_WITH_MCP=1` (`install.ps1`), the installer SHALL set `mcpServers.plane` to `{"command":"plane","args":["mcp","--quiet"]}` in `~/.claude/settings.json`. It SHALL create the file when missing and keep other keys when it exists.

#### Scenario: Existing settings kept
- **WHEN** `~/.claude/settings.json` already has a `permissions` key and the user runs the installer with `--with-mcp`
- **THEN** `permissions` is unchanged and `mcpServers.plane` is added

### Requirement: MCP settings merge tools
`install.sh` SHALL merge with python3, python or jq, in that order, and with none available print the `mcpServers.plane` snippet to add by hand and finish the install.

#### Scenario: No JSON tool available
- **WHEN** `~/.claude/settings.json` exists, none of python3, python or jq is on `PATH`, and the user runs `sh install.sh --with-mcp`
- **THEN** the file is unchanged, stderr carries the snippet to add by hand, and the installer exits 0

#### Scenario: Corrupt settings file
- **WHEN** `~/.claude/settings.json` holds a trailing comma and the user runs `sh install.sh --with-mcp` with python3 available
- **THEN** the file is byte-for-byte unchanged, stderr carries a warning naming the file and the `"mcpServers": { "plane": … }` snippet, and the installer exits 0 with the binary installed

### Requirement: Post-install set-up
After installing, both installers SHALL run `plane docs update-specs` and `plane skills generate --output ~/.claude/skills/plane`, and continue with a notice when either fails. They SHALL finish with a message naming the installed version and suggesting `plane auth login`.

#### Scenario: Offline after download
- **WHEN** `plane docs update-specs` fails during install
- **THEN** the installer prints `Spec cache initialization skipped (authentication may be required).` and still completes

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
