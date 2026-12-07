# self-update Specification

## Purpose

Covers version reporting, the `plane update` command that replaces the binary with the latest GitHub release, and the once-a-day background check that tells the user a new version exists.

## Requirements

### Requirement: Version reporting
`plane --version` SHALL print `plane <version>`. The deprecated `plane version` subcommand SHALL print `plane <version> (commit: <commit>, built: <date>)` along with Cobra's deprecation notice `use --version instead`. Release builds SHALL set version, commit and date at build time; other builds SHALL report `dev`, `unknown` and `unknown`.

#### Scenario: Release build
- **WHEN** the user runs `plane --version` on release v0.7.0
- **THEN** stdout is `plane 0.7.0`

### Requirement: Manual update
`plane update` SHALL query GitHub releases of `mggarofalo/plane-cli` with a 60-second limit and compare the latest version with the running one. When it is newer, the command SHALL download the release asset for the current platform, verify it against `checksums.txt`, and replace the running executable, printing `New version available: v<x>` and `Updated to v<x>.` to stderr. When the running version is current, it SHALL print `Already up to date (v<version>).`

#### Scenario: Update installed
- **WHEN** v0.7.0 is running, v0.8.0 is released, and the user runs `plane update`
- **THEN** the executable is replaced and stderr ends with `Updated to v0.8.0.`

### Requirement: Update check only and failures
With `--check`, `plane update` SHALL report a newer version and `Run "plane update" to install.` without installing. On a `dev` build it SHALL print `Skipping update: development build (version "dev").` and exit 0 without a network request. A lookup failure SHALL fail with `checking for updates: …` and an install failure with `updating: …`.

#### Scenario: Check only
- **WHEN** v0.7.0 is running, v0.8.0 is released, and the user runs `plane update --check`
- **THEN** stderr shows `New version available: v0.8.0` and `Run "plane update" to install.`, and the binary is unchanged

#### Scenario: Development build
- **WHEN** a locally built binary runs `plane update`
- **THEN** stderr shows the skipping message and the exit code is 0

### Requirement: When the background check runs
On each run, the CLI SHALL check for a newer release in the background unless `--no-update-check` is given, `PLANE_NO_UPDATE_CHECK=1` is set, stderr is not a terminal, the version is `dev`, or the last check was less than 24 hours ago. The check SHALL time out after 2 seconds, and its failures SHALL be silent.

#### Scenario: Scripted use
- **WHEN** stderr is redirected to a file
- **THEN** no update check runs

### Requirement: Update check record and notice
Each completed check SHALL record the check time and latest version in `<cache dir>/update-check.json`, whether or not a newer version exists. After the command finishes, the CLI SHALL wait up to 500 ms for the check and, when a newer version was found, print `A new version of plane is available (v<x>). Run "plane update" to upgrade.` to stderr.

#### Scenario: Daily notice
- **WHEN** the last check was 25 hours ago and a newer release exists
- **THEN** the command's normal output is followed by the notice on stderr
