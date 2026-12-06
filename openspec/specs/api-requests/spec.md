# api-requests Specification

## Purpose

Covers every HTTP call plane-cli makes to a Plane instance: headers and timeouts, how HTTP errors become messages and exit codes, the JSON error envelope that scripts and agents read on stderr, retrying after rate limiting, and `--verbose` logging with secrets redacted.

## Requirements

### Requirement: Request headers and timeout
Every API request made with an API key SHALL carry `X-API-Key: <key>`, `Content-Type: application/json` and `Accept: application/json`. Requests made with a session cookie SHALL carry `Cookie: session_id=<value>` instead of `X-API-Key`. Each request SHALL time out after 30 seconds. The API base URL SHALL have trailing `/` removed before paths are appended.

#### Scenario: Trailing slash in configured URL
- **WHEN** the API URL is `https://plane.example.com/` and a command calls `/api/v1/users/me/`
- **THEN** the request goes to `https://plane.example.com/api/v1/users/me/`

### Requirement: Request bodies
POST, PATCH and PUT requests SHALL send the body as JSON. When a generated command has no body values, it SHALL send `{}`. GET and DELETE requests SHALL send no body.

#### Scenario: Update with no fields
- **WHEN** the user runs a generated PATCH command with only path flags
- **THEN** the request body is `{}`

### Requirement: HTTP errors
A response with status 400 or above SHALL become an API error carrying the status code, the request URL and the response body. Its message SHALL be `API error <code> (<url>): <body>`, or the HTTP status text in place of the body when the body is empty. A 204 response SHALL be treated as success with no content.

#### Scenario: Not found
- **WHEN** the API returns 404 with body `{"error":"Not found"}`
- **THEN** stderr shows `API error 404 (<url>): {"error":"Not found"}`

### Requirement: Exit codes
The process SHALL exit with 0 on success and otherwise with a code from the error: 2 for HTTP 401 or 403, 3 for 404, 4 for 400 or 422, 5 for 429, and 1 for any other HTTP status or non-HTTP error. Name-resolution failures under `--strict` SHALL exit 4. These codes SHALL apply only when the API error is returned as is; an API error wrapped in another error's message SHALL exit 1.

#### Scenario: Validation error
- **WHEN** a create command is rejected with HTTP 400
- **THEN** the exit code is 4

#### Scenario: Server error
- **WHEN** the API returns HTTP 500
- **THEN** the exit code is 1

#### Scenario: Wrapped error
- **WHEN** `plane complete --param state -p FOO` fails because the states list returns 404
- **THEN** the error reads `fetching state list: API error 404 …` and the exit code is 1

### Requirement: Error output stream and format
Errors SHALL go to stderr. They SHALL be printed as one compact JSON object when the output format is JSON (explicit `-o json`, or stdout is not a terminal and no `-o` is given), and as plain text otherwise.

#### Scenario: Plain text on a terminal
- **WHEN** a command fails in a terminal with no `-o`
- **THEN** stderr shows the error message as plain text

### Requirement: JSON error envelope
The JSON error SHALL be `{"error":true,"code":<n>,"exit_code":<n>,"message":"<text>","url":"<URL>"}`. For an API error, `code` SHALL be the HTTP status, `message` the response body (or status text when the body is empty), and `url` the request URL. For any other error, `code` SHALL be 0, `message` the error text, and `url` omitted.

#### Scenario: Agent reads a JSON error
- **WHEN** `plane issue get -p FOO --resource-id <uuid> -o json` gets a 404 with body `{"detail":"Not found."}`
- **THEN** stderr is `{"error":true,"code":404,"exit_code":3,"message":"{\"detail\":\"Not found.\"}","url":"<url>"}` and the exit code is 3

#### Scenario: Non-API error
- **WHEN** the project flag is missing and output is JSON
- **THEN** stderr is `{"error":true,"code":0,"exit_code":1,"message":"project is required. Use --project flag"}`

### Requirement: Retry on rate limiting
`--retry N` SHALL allow up to N retries of a request that receives HTTP 429; the default 0 SHALL mean no retry. Each retry SHALL resend the same body. When retries run out, the last 429 SHALL be returned (exit code 5). A cancelled context SHALL stop retrying. Other error statuses SHALL never be retried.

#### Scenario: Default no retry
- **WHEN** `--retry` is not given and the API returns 429
- **THEN** the command fails at once with exit code 5

#### Scenario: Retries exhausted
- **WHEN** `--retry 2` is set and the API returns 429 three times
- **THEN** the CLI sends 3 requests and fails with exit code 5

### Requirement: Retry wait time
The wait before a retry SHALL be the `Retry-After` header when it is a positive whole number of seconds, or the time until its HTTP date (zero when the date has passed). Otherwise it SHALL be 2^attempt seconds: 1 s, 2 s, 4 s and so on. Every wait SHALL be capped at 60 seconds. Before each wait the CLI SHALL print `Rate limited (429). Retry <i>/<N> in <wait>...` to stderr unless `--quiet` is set.

#### Scenario: Retry-After honoured
- **WHEN** `--retry 2` is set and the first response is 429 with `Retry-After: 3`, then 200
- **THEN** the CLI waits 3 seconds, retries once, and succeeds

#### Scenario: Large Retry-After capped
- **WHEN** a 429 response carries `Retry-After: 300` and retries remain
- **THEN** the CLI waits 60 seconds

### Requirement: Verbose HTTP logging
With `--verbose`, the CLI SHALL log each request to stderr as `> <METHOD> <URL>` followed by `> <Header>: <value>` lines, and each response as `< <status> <path> (<duration>)`. The `X-API-Key` header value SHALL print as `REDACTED`, and the key SHALL be replaced with `REDACTED` anywhere it appears in the URL or other header values. For session requests, the `Cookie` header SHALL print as `REDACTED`.

#### Scenario: Debugging a call
- **WHEN** the user runs `plane me --verbose`
- **THEN** stderr contains `> GET https://…/api/v1/users/me/`, `> X-Api-Key: REDACTED` and a `< 200 OK /api/v1/users/me/ (…)` line, and never the key itself
