## RENAMED Requirements

- FROM: `### Requirement: Required flags still apply in Mode A`
- TO: `### Requirement: Required flags in Mode A`

## MODIFIED Requirements

### Requirement: Required flags in Mode A
A Mode A command SHALL fail with `required flag(s) "<a>", "<b>" not set` (names sorted) and exit code 1, before any request, when a required flag is missing, except with `--batch`, where required flags SHALL not be needed. Flag values given alongside `--batch` SHALL be ignored; only the stdin lines are sent.

#### Scenario: Batch create without the required flag
- **WHEN** the cached `Create Label` spec requires `name` and the user pipes `{"name":"a"}` into `plane label create -p FOO --batch`
- **THEN** one label is created from the line, stdout carries `{"result":…}` and stderr ends with `1 succeeded, 0 failed`

#### Scenario: Placeholder flag
- **WHEN** the user runs `plane label create -p FOO --name unused --batch` with two lines on stdin
- **THEN** two labels are created from the lines and `unused` is not sent

#### Scenario: Missing required flag without batch
- **WHEN** the user runs `plane label create -p FOO` without `--name`
- **THEN** stderr shows `required flag(s) "name" not set`, the exit code is 1, and no request is sent
