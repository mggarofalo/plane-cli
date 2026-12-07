# authentication Specification

## Purpose

Covers how plane-cli finds and stores its settings and credentials: the config file and profiles, API keys and session cookies in the OS keyring, the order in which a key, API URL and workspace are resolved, the `plane auth` commands, and `plane me`.

## Requirements

### Requirement: Config file location
The CLI SHALL keep non-secret settings in `config.json` under `$XDG_CONFIG_HOME/plane-cli/`, or `~/.config/plane-cli/` when `XDG_CONFIG_HOME` is unset. It SHALL write the file with mode 0600 inside a directory created with mode 0700.

#### Scenario: XDG override
- **WHEN** `XDG_CONFIG_HOME=/tmp/cfg` is set
- **THEN** the CLI reads and writes `/tmp/cfg/plane-cli/config.json`

### Requirement: Config file contents and defaults
The config file SHALL hold `active_profile` and a `profiles` map; each profile SHALL hold `api_url`, and optionally `workspace` and `docs_url`. A missing file SHALL behave as active profile `default` with no profiles. An empty `active_profile` SHALL also mean `default`. A file that is not valid JSON SHALL make commands that load config fail with `failed to parse config: …`.

#### Scenario: No config file yet
- **WHEN** no config file exists and the user runs any command
- **THEN** the active profile is `default` and no API URL or workspace comes from the file

#### Scenario: Unreadable config
- **WHEN** the config file exists but is not valid JSON
- **THEN** commands that load config fail with an error starting `failed to parse config:` and exit code 1

### Requirement: Secrets live in the OS keyring
The CLI SHALL store secrets only in the OS keyring (macOS Keychain, Windows Credential Manager or the freedesktop Secret Service) under service `plane-cli`. The API key SHALL use the key `<profile>/api-key` and the session cookie `<profile>/session-token`. Secrets SHALL never be written to the config file. When storing fails, the error SHALL suggest setting `PLANE_API_KEY` instead.

#### Scenario: Keyring unavailable on store
- **WHEN** `plane auth login` validates a key but the OS keyring rejects the write
- **THEN** the command fails with `storing credential: failed to store credential: …; if this machine has no OS keyring, set PLANE_API_KEY instead` and exit code 1, and the config file is not updated

### Requirement: Credential resolution order
For an API key, the CLI SHALL use the first source that yields one, in this order: the `--api-key` flag, the `PLANE_API_KEY` environment variable, then the keyring entry `<active profile>/api-key`. A flag or environment value SHALL be rejected when it is empty after trimming or shorter than 10 characters. When no source yields a key, the error SHALL be `no credentials found. Run 'plane auth login' or set PLANE_API_KEY`.

#### Scenario: Flag beats environment
- **WHEN** both `--api-key abcdefghijk` and `PLANE_API_KEY=zyxwvutsrqp` are set
- **THEN** requests use `abcdefghijk` and `plane auth status` reports source `flag`

#### Scenario: Short key in environment
- **WHEN** `PLANE_API_KEY=short` is set
- **THEN** commands fail with `invalid PLANE_API_KEY: token is too short (minimum 10 characters)` and exit code 1

#### Scenario: Nothing configured
- **WHEN** no flag, environment variable or keyring entry provides a key
- **THEN** API commands fail with `no credentials found. Run 'plane auth login' or set PLANE_API_KEY` and exit code 1

### Requirement: Environment key warning on a terminal
When the key comes from `PLANE_API_KEY`, stdin is a terminal and `--quiet` is not set, the CLI SHALL print `Warning: using PLANE_API_KEY environment variable. Consider 'plane auth login' for secure storage.` to stderr.

#### Scenario: Scripted use stays silent
- **WHEN** `PLANE_API_KEY` is set and stdin is a pipe
- **THEN** no warning is printed

### Requirement: API URL and workspace resolution
The API URL SHALL come from `--api-url`, then `PLANE_URL`, then the active profile's `api_url`. The workspace SHALL come from `--workspace`/`-w`, then `PLANE_WORKSPACE`, then the active profile's `workspace`. Without an API URL, commands that call the API SHALL fail with `no API URL configured. Run 'plane auth login' or set PLANE_URL`.

#### Scenario: Environment URL beats profile
- **WHEN** the profile has `api_url` `https://a.example.com` and `PLANE_URL=https://b.example.com`
- **THEN** requests go to `https://b.example.com`

### Requirement: Login prompts
`plane auth login` SHALL take the API URL, workspace slug and API key from `--api-url`, `--workspace` and `--api-key`, and prompt on stderr for any that are missing. URL and workspace prompts SHALL show the profile's current value in brackets and keep it when the answer is empty. The key prompt SHALL not echo input. Trailing `/` SHALL be stripped from the URL. A missing URL SHALL fail with `API URL is required`.

#### Scenario: Missing URL
- **WHEN** no URL is given by flag or prompt and the profile has none
- **THEN** the command fails with `API URL is required`

### Requirement: Login validates before storing
`plane auth login` SHALL check the key format and call `GET /api/v1/users/me/` with it. Only when that call succeeds SHALL it store the key in the keyring, make the profile active, and save the URL and workspace to the profile. A failed call SHALL fail with `authentication failed: <err>` and store nothing.

#### Scenario: Successful login
- **WHEN** the user runs `plane auth login --api-url https://plane.example.com/ --workspace acme` and enters a valid key
- **THEN** the profile stores `api_url` `https://plane.example.com` and `workspace` `acme`, the key is in the keyring, and the command exits 0

#### Scenario: Rejected key
- **WHEN** the API answers `GET /api/v1/users/me/` with 401
- **THEN** the command fails with `authentication failed: API error 401 …`, nothing is stored, and the exit code is 1

### Requirement: Login profile and confirmation
`plane auth login` SHALL write to the profile named by `PLANE_PROFILE` when set, otherwise the active profile. On success it SHALL print `Authenticated as <display name> (<email>)`, `Profile: <name>` and `Credentials stored in OS keyring.` to stderr unless `--quiet` is set. Other commands SHALL ignore `PLANE_PROFILE` and use the config's active profile.

#### Scenario: Named profile
- **WHEN** `PLANE_PROFILE=work plane auth login` succeeds
- **THEN** the key is stored as `work/api-key` and `work` becomes the active profile

### Requirement: Logout
`plane auth logout` SHALL delete `<active profile>/api-key` and `<active profile>/session-token` from the keyring, ignoring entries that do not exist, and print `Credentials removed for profile "<name>".` to stderr unless `--quiet` is set. It SHALL leave the config file unchanged.

#### Scenario: Logout with nothing stored
- **WHEN** the user runs `plane auth logout` and the keyring has no entries for the profile
- **THEN** the command exits 0

### Requirement: Status report
`plane auth status` SHALL resolve credentials in the usual order and print a record with `profile`, `source` (`flag`, `env` or `keyring`), `api_url` and `workspace` (both from the active profile only), and the masked `token`, plus `session: stored` when a session cookie exists. When no credential resolves, it SHALL print `Not authenticated: <reason>` to stderr (unless `--quiet`) and still exit 0.

#### Scenario: Table output on a terminal
- **WHEN** a user with a keyring key runs `plane auth status` in a terminal
- **THEN** stdout shows a two-column `Field`/`Value` table with keys sorted alphabetically

#### Scenario: Not logged in
- **WHEN** no credential is available
- **THEN** stderr reads `Not authenticated: no credentials found. …`, stdout is empty, and the exit code is 0

### Requirement: Token masking
A displayed token SHALL be masked. A token of 4 characters or fewer SHALL show as `***`. Otherwise the last 4 characters SHALL be kept; when the last `_` before them sits within the first 10 characters, the text up to that `_` SHALL be kept too, giving `<prefix>_***<last 4>`; otherwise the result SHALL be `***<last 4>`.

#### Scenario: Plane-style key
- **WHEN** the token is `plane_api_abc123def456`
- **THEN** it shows as `plane_api_***f456`

#### Scenario: Key without a prefix
- **WHEN** the token is `abcdefghijklmnop`
- **THEN** it shows as `***mnop`

### Requirement: Session cookie input
`plane auth session` SHALL store a browser `session_id` cookie for endpoints that reject API keys. It SHALL take the value from `--api-key` or a no-echo prompt, and fail with `session cookie is required` when the value is empty. It SHALL need an API URL from `--api-url` or the active profile, failing with `no API URL configured. Run 'plane auth login' first` otherwise.

#### Scenario: No API URL yet
- **WHEN** the active profile has no `api_url` and `--api-url` is not given
- **THEN** the command fails with `no API URL configured. Run 'plane auth login' first`

### Requirement: Session cookie validation
`plane auth session` SHALL validate the cookie by calling `GET /api/v1/users/me/` with header `Cookie: session_id=<value>`. On success it SHALL store the value as `<profile>/session-token` and print `Session stored for <display name> (<email>)` to stderr unless `--quiet` is set. On failure it SHALL fail with `session validation failed: <err>` and store nothing.

#### Scenario: Invalid cookie
- **WHEN** the validation call returns 403
- **THEN** the command fails with `session validation failed: …` and nothing is stored

### Requirement: Profile switching
`plane auth switch <profile>` SHALL take exactly one argument, set it as the active profile and save the config. A profile name that is not in the config SHALL fail with `profile "<name>" does not exist`.

#### Scenario: Unknown profile
- **WHEN** the user runs `plane auth switch nope` and no profile `nope` exists
- **THEN** the command fails with `profile "nope" does not exist`, exit code 1, and the active profile is unchanged

### Requirement: Legacy keyring notice
When the keyring has no `<profile>/api-key` entry, `PLANE_API_KEY` is unset, and the directory `~/.config/plane-cli/keyring` (left by v0.6.1 and earlier) exists, the CLI SHALL print once per process: `Note: credentials in <dir> are from an older version and can no longer be read — run 'plane auth login' to store them in the OS keyring.` A missing session token SHALL never trigger the notice.

#### Scenario: Upgrade from a file-backend version
- **WHEN** a user upgraded from v0.6.1, still has `~/.config/plane-cli/keyring`, and runs `plane me`
- **THEN** stderr shows the note once, followed by the `no credentials found` error

### Requirement: Current user
`plane me` SHALL call `GET /api/v1/users/me/` with the resolved credentials and print the user. In table format it SHALL print a `Field`/`Value` table with ID, Display Name, Email, First Name, Last Name, Active (`yes`/`no`) and Date Joined (`YYYY-MM-DD`). In JSON format it SHALL print the user object.

#### Scenario: JSON output
- **WHEN** the user runs `plane me -o json`
- **THEN** stdout is an indented JSON object with fields such as `id`, `display_name` and `email`
