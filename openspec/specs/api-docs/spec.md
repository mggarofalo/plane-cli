# api-docs Specification

## Purpose

Covers `plane docs`, which browses Plane's API documentation from the terminal: where the docs index comes from and how it is cached, finding topics and pages, printing a page as text or its parsed spec as JSON, and refreshing or listing the cached specs.

## Requirements

### Requirement: Docs base URL
The docs base URL SHALL come from `--docs-url` (on `plane docs` and its subcommands), then `PLANE_DOCS_URL`, then the active profile's `docs_url`, then `https://developers.plane.so`.

#### Scenario: Self-hosted docs mirror
- **WHEN** `PLANE_DOCS_URL=https://docs.internal.example.com` is set
- **THEN** `plane docs update` fetches `https://docs.internal.example.com/llms.txt`

### Requirement: Docs index loading
`plane docs` SHALL load its topic index from the cache file `<cache dir>/docs-<profile>.json` when it exists, parses, holds at least one topic, and was written for the same base URL. Otherwise it SHALL fetch `<base URL>/llms.txt` with a 15-second timeout, parse it, and write the cache. The cache SHALL not expire on its own.

#### Scenario: Base URL changed
- **WHEN** the cache was written for `https://developers.plane.so` and `--docs-url https://mirror.example.com` is given
- **THEN** the cache is ignored and the index is fetched from the mirror

### Requirement: Built-in docs fallback
When the index can be neither read from the cache nor fetched, `plane docs` SHALL use the built-in topic list with entry URLs rebased onto the base URL, and print `hint: using built-in defaults. Run 'plane docs update' to fetch latest docs index.` to stderr unless `--quiet`.

#### Scenario: Offline first run
- **WHEN** there is no docs cache and the network is down
- **THEN** `plane docs` lists the built-in topics and stderr shows the hint

### Requirement: llms.txt parsing
The parser SHALL turn each `## <Section>` heading into a topic named by lower-casing it and replacing spaces with `-`, and each following line `- [Title](URL)` or `- [Title](URL): description` into an entry of that topic. Lines starting with `# `, `> `, `Docs:` or `Full LLM-friendly content:`, blank lines, and entries before the first heading SHALL be ignored. An index with no topics SHALL count as a failed fetch.

#### Scenario: Section and entry
- **WHEN** llms.txt contains `## API Reference` followed by `- [Create Work Item](https://…/add-issue): Create a work item`
- **THEN** topic `api-reference` has an entry titled `Create Work Item` with that URL and description

### Requirement: Listing topics
`plane docs` with no arguments SHALL print every topic with its entry count, usage examples and the base URL. It SHALL accept at most two arguments.

#### Scenario: Topic list
- **WHEN** the user runs `plane docs`
- **THEN** stdout starts with `Plane API Documentation Topics` and ends with `Full docs: <base URL>`

### Requirement: Finding a topic
`plane docs <topic>` SHALL find the topic by exact name, ignoring case. Failing that, it SHALL gather every entry whose title or URL contains the argument, ignoring case, into an ad-hoc topic. A topic with one entry SHALL fetch and print that page; a topic with several SHALL list their titles and URLs. No match SHALL fail with `unknown topic "<name>". Run 'plane docs' to see available topics`.

#### Scenario: Unknown topic
- **WHEN** the user runs `plane docs nothing-matches-this`
- **THEN** the command fails with `unknown topic "nothing-matches-this". Run 'plane docs' to see available topics`

### Requirement: Fetching a page
`plane docs <topic> <action>` SHALL fetch the first entry of the topic whose title contains `<action>`, ignoring case. When none does, it SHALL print `No match for "<action>" in topic "<topic>". Available pages:` to stderr (unless `--quiet`) and list the topic. `--url <url>` SHALL fetch and print that page directly. A fetched page SHALL go to stdout, framed on stderr by `Fetching <url> ...` and `Source: <url>` unless `--quiet`.

#### Scenario: Fetch one page
- **WHEN** the user runs `plane docs issue create`
- **THEN** stderr shows `Fetching <url> ...`, stdout shows the page as text, and stderr ends with `Source: <url>`

### Requirement: Page text conversion
Fetched docs pages SHALL be reduced to readable text. Only the content inside `<main>` (or from the `vp-doc` element) SHALL be kept. Code blocks SHALL become fenced blocks, `h1` to `h4` SHALL become `#` to `####` headings, list items SHALL become `- item` lines, and links SHALL become `text (href)`. Remaining tags SHALL be removed, common HTML entities decoded, and runs of 3 or more newlines collapsed to 2.

#### Scenario: Link
- **WHEN** a page contains `<a href="/x">Docs</a>`
- **THEN** the text shows `Docs (/x)`

### Requirement: Page fetch errors
Docs page requests SHALL time out after 15 seconds. A response other than 200 SHALL fail with `fetching <url>: HTTP <code>`.

#### Scenario: Missing page
- **WHEN** a docs page returns 404
- **THEN** the command fails with `fetching <url>: HTTP 404`

### Requirement: Endpoint spec as JSON
`plane docs <topic> <action> -o json` (only when `-o json` is given explicitly) SHALL print the entry's endpoint spec as indented JSON: `topic_name`, `entry_title`, `source_url`, `method`, `path_template`, `params` (each with `name`, `type`, `required`, `location`, and `description` and `enum` when present) and `status_code`. It SHALL use the cached spec when one exists, and otherwise fetch, parse and cache it.

#### Scenario: Inspect what the parser saw
- **WHEN** the user runs `plane docs label create -o json`
- **THEN** stdout is the spec with `"method": "POST"` and the label params

### Requirement: Refreshing the index
`plane docs update` SHALL fetch and parse `<base URL>/llms.txt` regardless of the cache, rewrite the cache, and print `Updated: <n> topics, <m> entries.` to stderr unless `--quiet`. A failure SHALL return `updating docs: <err>`.

#### Scenario: Update
- **WHEN** the user runs `plane docs update` and the index has 12 sections
- **THEN** stderr ends with `Updated: 12 topics, <m> entries.`

### Requirement: Pre-warming the spec cache
`plane docs update-specs` SHALL fetch, parse and cache the endpoint spec for every built-in topic entry that would become a subcommand. When the docs base URL is not the default, it SHALL rewrite each entry URL's default base to the configured one. It SHALL fetch with 8 workers in parallel. Individual failures SHALL not change the exit code 0.

#### Scenario: Custom docs URL
- **WHEN** `PLANE_DOCS_URL=https://mirror.example.com` is set
- **THEN** every spec page is fetched from `https://mirror.example.com/api-reference/…`

### Requirement: Spec pre-warm progress
`plane docs update-specs` SHALL print `Fetching specs for <n> endpoints...` before fetching and `Updated: <s> endpoint specs cached.` after, with ` (<f> failed)` before the full stop when any failed. Both lines SHALL go to stderr and be suppressed by `--quiet`.

#### Scenario: Partial failure
- **WHEN** 3 of 120 pages fail to download
- **THEN** stderr ends with `Updated: 117 endpoint specs cached (3 failed).` and the exit code is 0

### Requirement: Listing cached specs
`plane docs list-specs` SHALL group the active profile's cached spec files by topic, sorted by topic and file name. In table format it SHALL print `Cached endpoint specs (profile: <p>)`, then per topic its spec count and the age of its oldest spec (`just now`, `<n>m ago`, `<n>h ago` or `<n>d ago`), then per file its fetch date and size, then `Total: <n> specs across <t> topics`.

#### Scenario: Table listing
- **WHEN** 6 label specs were cached 2 hours ago
- **THEN** stdout includes `label/`, `6 specs` and `(oldest: 2h ago)`

### Requirement: Empty spec cache listing
With no cached specs, `plane docs list-specs` SHALL print `No cached specs found. Run 'plane docs update-specs' to populate.` to stderr and exit 0.

#### Scenario: Empty cache
- **WHEN** the user runs `plane docs list-specs` before any spec is cached
- **THEN** stderr shows the message and the exit code is 0

### Requirement: Spec coverage summary
`plane docs list-specs` SHALL count the endpoints in the loaded docs index (entries that would become subcommands) and compare that with the number of cached specs. It SHALL print `Missing: <n> endpoints (run 'plane docs update-specs' to populate)`, `Note: <n> extra cached specs (stale entries from removed endpoints?)` or `All endpoints cached.`, and nothing when the index count is 0.

#### Scenario: Fewer specs than endpoints
- **WHEN** the index lists 100 endpoints and 90 specs are cached
- **THEN** stdout includes `Missing: 10 endpoints (run 'plane docs update-specs' to populate)`

### Requirement: Cached spec listing as JSON
With `-o json`, `plane docs list-specs` SHALL print `topics` (each with `name`, `files`, `oldest`, `newest`, and `is_stale`, true when the oldest spec is over 24 hours old), `total_specs`, and `total_endpoints` and `missing_count` when they are non-zero.

#### Scenario: JSON listing
- **WHEN** the user runs `plane docs list-specs -o json`
- **THEN** stdout is one JSON object with `topics` and `total_specs`
