# Sources and Adaptation Decisions

Reviewed **2026-12-10**. Read this file when maintaining the skill or inspecting attribution; it is not required for ordinary implementation work.

## Provenance

The workflow and every reference are locally authored synthesis. No upstream workflow, script, template, or asset is bundled, and nothing is copied at length. All instructions needed at runtime are local; upstream links give attribution and maintenance context. The local MIT metadata does not relicense linked material.

Version 1.0.0 was reviewed on 2026-10-19 against mutable `main` branches, with no commits recorded. Version 2.0.0 added the reuse ladder, readability, testability, failure-handling, and self-review sections of the core, the code-smells and testing references, and the five language guides, from clones at the commits below.

## Source register

| Source and revision | Local use | Adaptation |
| --- | --- | --- |
| DietrichGebert, [Ponytail](https://github.com/DietrichGebert/ponytail) `7820327` (`skills/ponytail`, `skills/ponytail-review`) | "Write less code" in the core: the ordered ladder, finishing the whole change, fixing a bug once at its root, what must never be cut | Added a new-dependency rung and a pointer to the reuse reference. Dropped the persona, levels, reply footer, and the fixed `shortcut:` comment convention. |
| Jeffallan, [claude-skills](https://github.com/Jeffallan/claude-skills) `14dd644`: `code-reviewer`, `test-master`, `security-reviewer`, `code-documenter`, `architecture-designer`, `the-fool` | [Code smells](references/code-smells.md), [Testable code and tests](references/testing.md), and the secure defaults and comment guidance in the core | Dropped report templates, severity matrices, coverage targets, mandatory test-first, scanner and penetration-test procedure, and architecture ceremony. Several upstream examples were inverted because they model smells this skill discourages: defaulting past a missing value, catch-log-rethrow-generic, tests that assert only on mock calls, retries for flaky tests, and "document every public function". |
| Jesse Vincent, [superpowers](https://github.com/obra/superpowers), as adapted in claude-skills `testing-anti-patterns.md`, `tdd-iron-laws.md`, `spec-compliance-review.md`, `receiving-feedback.md` | Test-double and suite-honesty guidance in the testing reference; the missing, extra, and misread scope check | Read only through the claude-skills adaptation; the original repository was not inspected. |
| Samuel Berthe, [cc-skills-golang](https://github.com/samber/cc-skills-golang) `545e9d9` | [Go](references/languages/go.md) | Read in full: code-style, naming, error-handling, structs-interfaces, concurrency, context, safety, design-patterns, data-structures. Skimmed: testing, modernize, refactoring, project-layout, dependency-management, documentation, security, database, lint, troubleshooting. Inverted "always initialise slices" and "prefer functional options". Omitted library recommendations, performance tuning, and architecture catalogues. |
| Morgan Linton, [BeautifulRust](https://github.com/morganlinton/BeautifulRust) `b971843` (plugin 1.6.0): `rust-best-practices` and its references, `rust-review`, `rust-port`, `lints/`, the cross-agent benchmark | [Rust](references/languages/rust.md) | Wording is most explicit where the benchmark showed agents not changing behaviour: `Rc<RefCell<..>>` in an API, panics disguised as `expect` or `unwrap_or_else(panic!)`, `bool` parameters, cloning getters, `HashMap` order reaching output. "Plain data keeps public fields" and "format only changed files" answer regressions the benchmark recorded. Omitted Bevy, porting tables, FFI, macros, and lint or CI setup. |
| claude-skills `14dd644`: `rust-engineer`, `typescript-pro`, `javascript-pro`, `react-expert`, `php-pro`, `laravel-specialist`, `python-pro` | [Rust](references/languages/rust.md), [TypeScript and JavaScript](references/languages/typescript.md), [PHP](references/languages/php.md), [Python](references/languages/python.md) | Mostly topic coverage; these skills are feature tutorials. Contradicted where they show `catch { console.error; return null }`, `useCallback` on every handler, raw `useEffect` fetching, a repository, service, and DTO for every feature, bare `asyncio.gather`, and comprehensive docstrings. Much of the Python guide is general Python practice checked against the official documentation, since this was its only upstream source. |
| This repository's `laravel-craft` 1.2.0 | [PHP](references/languages/php.md): types, emptiness and comparison, errors, and the Laravel section | House preferences, weighted above the external PHP sources where they disagree. Inlined; `laravel-craft` does not need to be installed. |
| No upstream source | [Logging and diagnostics](references/logging.md), "Make failures diagnosable" in the core, the logging bullet in each language guide, and the "not worth writing" table in the testing reference | Locally authored. The logging traps were run on Node 24.22.2 (`JSON.stringify` of an `Error`) and Python 3.13.7 (empty `str()` of a bare `TimeoutError`); the PSR-3 `exception` key, `slog` call shape, and `anyhow` `{:#}` formatting are from their documentation. |
| This repository's `untangle-codebase` language references | "Use what the language already has" tables for Go, Rust, PHP, and TypeScript | Version facts reused and rechecked as listed below. |
| Matt Pocock, [Codebase Design](https://github.com/mattpocock/skills/blob/main/skills/engineering/codebase-design/SKILL.md) and its `DEEPENING.md` | [Module design](references/module-design.md): information hidden from callers, useful ownership | One implementation can justify a real boundary; interface size and adapter count are not verdicts. No automatic deletion of lower-level tests. |
| Battseren Badral, [Clean Code](https://github.com/btseee/clean-code-skills/blob/main/skills/clean-code/SKILL.md) 4.0.0 and the opening of its `references/architecture.md` | Core workflow, placement, boundary handling, module-design questions | Follow the project's framework architecture. Omitted `.clean/` state, detection scripts, universal layer prescriptions, and a required TDD ritual. |
| Affaan Mustafa, [Search First](https://github.com/affaan-m/ECC/blob/main/skills/search-first/SKILL.md) | [Reuse and dependencies](references/reuse-and-dependencies.md) | Research depth follows the decision. Omitted mandatory researcher agents, package catalogues, and numerical scores. |

## What was checked

| Guide | Verified on | Not executed |
| --- | --- | --- |
| Go | Go 1.27.4: every "Since" version against the toolchain's `api/go1.NN.txt`; nil-interface, nil-slice JSON, `%w` versus `%v`, `append` aliasing, `time.Time` equality, and `synctest` behaviour by running code; `go`-line gating at 1.21 and 1.22 | `errgroup` (`golang.org/x/sync` not installed); golangci-lint config filenames |
| Rust | rustc 1.100.1: every table row against the bundled release notes and std "since" attributes; the features and the error example compiled on edition 2024 | tokio cancel-safety, detached `JoinHandle`, and `!Send` guard claims are from the tokio documentation as remembered |
| PHP | PHP 8.4.11: the 8.0 to 8.4 rows and every comparison and emptiness example; php.net for the 8.5 rows | PHPUnit and Pest loose-equality claim; Laravel API names (no Laravel install) |
| TypeScript and JavaScript | Node 22.23.5, 24.22.2, 26.15.0 and TypeScript 5.9.3, 6.0, 7.0.2: each table row's runtime and `lib` edition; compiler-flag behaviour; Node type stripping rejecting `enum` | Node 18 and 20 rows (from the untangle-codebase table); browser availability; React Compiler detection; mock hoisting |
| Python | Python 3.13.7: the code block and `TaskGroup`, `except*`, `asyncio.timeout`, `assert_never`, `zip(strict=True)`; docs.python.org for every "Since" version | pytest behaviour (API names checked against its documentation only) |

The smell tables record judgement about what generated code commonly gets wrong, supported for Rust by the BeautifulRust benchmark (one run per configuration) and otherwise unmeasured. No effectiveness claim is made for this skill.

## Licences

All linked repositories are MIT: Ponytail (2026 DietrichGebert), claude-skills (2025), superpowers (per the notice in the claude-skills files), cc-skills-golang (2026 Samuel Berthe), BeautifulRust (2026 Morgan Linton), Codebase Design (2026 Matt Pocock), Clean Code (2026 Battseren Badral), Search First (2026 Affaan Mustafa). Future verbatim reuse should retain the notices required for the material actually copied.

## Maintenance

Update from a concrete task failure or a relevant source change, not to add coverage. Reopen the affected source, record the commit inspected, and keep the adaptation decisions above.

- Keep the core to what every code change needs. A rule earns a place only if it is one a capable agent gets wrong by default and it changes the code written; everything else goes behind a read-by-need pointer or is left out.
- Language guides keep their shape: first look, native table, a few short sections, smells table, about 100 lines. Add a row or bullet by replacing a weaker one. Recheck "Since" versions against a real toolchain or official release notes, and omit what cannot be verified.
- Prefer naming "what the project already uses" to recommending a dependency.
- Check frontmatter, local links, and `bun scripts/install.ts --dry-run` after changes.

Useful evaluation cases: a local bug fix with a shared root cause; a task whose helper already exists in the project; a useful single-implementation adapter; look-alike code governed by independent rules; a dependency choice with an unverifiable API; a read-only review; a handler that catches a failed external call, judged by whether the logs alone locate the failure; a styling or constant-only change, which should gain no test; and one small feature per language guide. Do not claim these ran unless their outcomes were inspected.
