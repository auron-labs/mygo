---
name: coding-practices
description: Implement features, fix bugs, and refactor so the result is clean, readable, testable, and no larger than the task needs. Use for any code change, including reusing existing helpers and installed packages before writing new code; choosing names, structure, module boundaries, and error handling; adding logging that makes failures diagnosable; writing tests that catch real defects; and avoiding common code smells. Routes to language guidance for Go, Rust, PHP and Laravel, TypeScript, JavaScript and React, and Python.
version: 2.1.0
source: local
license: MIT
---

# Coding Practices

Write what a careful maintainer of this project would have written: the smallest change that fully solves the task, in the project's own idiom, easy to read and easy to prove correct. Everything here is a default with a reason. Project instructions and established conventions win, and a default that does not fit the case in front of you is a prompt to think, not a gate.

## Start from the project

1. Read the applicable instructions, the manifest, relevant tests, and a neighbouring implementation. Trace the affected entry points to the code that owns the behaviour and its side effects. Inspect the working diff and preserve unrelated edits.
2. Name the observable result requested, the contracts that must keep holding, and a check that would catch a wrong implementation. Keep possible future requirements out of this task.
3. Read the guide for each language the change touches (below) before writing code in it.
4. Implement the complete path, including failure behaviour, in the behaviour's existing home. Run focused verification and the project's required gates.

Scale this to the change: a routine edit needs no plan or architecture note. A review or plan request stays read-only, and an implementation request does not authorise unrelated cleanup.

## Route by language and task

| Writing or changing | Read first |
| --- | --- |
| Go | [Go](references/languages/go.md) |
| Rust | [Rust](references/languages/rust.md) |
| PHP, including Laravel | [PHP](references/languages/php.md) |
| TypeScript or JavaScript, including React | [TypeScript and JavaScript](references/languages/typescript.md) |
| Python | [Python](references/languages/python.md) |

For any other language, apply the sections below with the project's conventions. Where more specific framework or project guidance is already in context, it wins.

| When the work involves | Read |
| --- | --- |
| Refactoring, untangling hard-to-follow code, or reviewing a larger diff of your own | [Code smells](references/code-smells.md) |
| Code that can fail at run time, any `catch`, or a request to add logging | [Logging and diagnostics](references/logging.md) |
| Adding or changing tests, or code that is hard to test | [Testable code and tests](references/testing.md) |
| Changing module boundaries, moving responsibilities, extracting or consolidating code | [Module design](references/module-design.md) |
| Adding a dependency, or choosing whether to reuse, adapt, or build something substantial | [Reuse and dependencies](references/reuse-and-dependencies.md) |
| Maintaining this skill | [Sources](SOURCES.md) |

## Write less code

Every line you add has to be read, tested, and maintained by someone. Before writing, stop at the first rung that fully does the job:

1. **Nothing.** Does it need to exist? Leave out features, options, and flexibility nobody asked for.
2. **The project.** A helper, component, service, type, or pattern already does it. Search by behaviour and by the names a colleague would have chosen, then use it the way neighbouring code does. Extend a near match where it lives instead of writing a sibling.
3. **The language and framework.** The standard library or a framework feature covers it at the project's version, unless the project has its own equivalent.
4. **An installed dependency.** Read the manifest and lockfile, and check the API in the installed version, not from memory.
5. **A new dependency**, only for substantial commodity work with edge cases you would otherwise own: parsers, protocols, file formats, time zones, cryptography. Never for a few lines.
6. **New code.** The minimum that works, placed where the project keeps that kind of code.

- Be lazy about the solution, never about the change. Finish every caller, test, fixture, configuration entry, and export the change reaches.
- Fix a bug once, at its root. Find every caller of the code you touch first; a guard added on one symptom path leaves the shared code wrong.
- Add no abstraction, option, wrapper, layer, or configuration for a requirement that does not exist today. A concrete version is cheap to generalise later; a speculative one has to be understood and preserved until then.
- Replace code in place. No `_v2` or `new` names, parallel old paths, compatibility shims, re-exports, or commented-out blocks unless an external contract requires them.
- Leave nothing behind: no dead code, debug output, `TODO` bodies, or hard-coded placeholders.
- The shortest diff wins once it is readable. A one-liner that needs decoding is not short, and deleting beats adding.
- Never cut validation at trust boundaries, authorisation, error handling that prevents data loss, cleanup and transaction guarantees, accessibility, or anything that was asked for. Code you move or merge keeps all of these.

## Make it readable

- **Names.** Use the project's domain vocabulary and name things for what they mean, not their type or mechanism. `data`, `info`, `handle`, `Manager`, `Helper`, and `utils` say nothing. Rename when behaviour changes.
- **Functions.** Shape them by responsibility, not length: guard clauses for invalid cases, then the normal path flat and inline. Extract only for reuse, a real domain concept, or detail worth hiding. A giant mixed function and a trail of one-use helpers cost the reader equally.
- **Signatures.** Make them say what they mean. Prefer two named functions or an enum to a boolean flag, a small type to a bare string or number that carries rules or units, and explicit states to a bag of optional fields whose combinations are mostly invalid.
- **Structure.** Keep what changes together close together. Add a wrapper or layer only when it owns policy, translation, lifecycle, or an external boundary. Share a decision that must change consistently; leave look-alike code apart when its rules evolve independently.
- **Types.** Fix the type or narrow with a real check instead of silencing the checker with a cast, a catch-all type, or a suppression, which turns a compile-time error into a production one.
- **Comments.** Write only what the code cannot say: a constraint, a non-obvious reason, a unit, what triggers a workaround. Never narrate the code or the edit ("added", "now uses", "fixed"); history belongs in the commit. A doc comment states the contract the signature cannot, at the project's existing density. Update or delete the comment beside any code you change.

## Make it testable

- Separate decisions from effects: work out what should happen in code that takes values and returns values, then apply it in a thin caller that does the I/O.
- Pass in collaborators, the clock, randomness, and environment values instead of reaching for them, so a test can supply fixed ones without patching globals.
- Do no work in constructors or at import or module load. Avoid mutable global state and singletons.
- Make output deterministic: stable ordering, and no timestamps or generated identifiers that were not passed in.
- Design so a fresh instance or an injected collaborator is enough for a test. Add no test-only hooks or branches to production code.

## Keep failures honest

- Validate and normalise untrusted data once where it enters, on every entry path: HTTP, jobs, CLI, plugins, persisted data. After that, trust the internal contract. Null checks, fallbacks, and `try`/`catch` around states that cannot occur bury the real invariants.
- Apply a default in one authoritative place, and distinguish a missing value from a valid `0`, `false`, or empty one.
- Let an error propagate unless this code can recover, clean up, translate, or report. Keep the original cause and add the operation and resource as it travels.
- Never let failure pass as success: no `null`, empty result, or default returned because something went wrong, and no silent fallback that masks bad input or configuration.
- Secure defaults: bind values into SQL and pass commands as argument lists; check that this caller may act on this specific object on every entry path; keep secrets and personal data out of source, logs, and error messages; parse untrusted input with data-only formats; confine user-influenced paths to a fixed base; use the framework's output escaping and the platform's cryptography and secure random source.

## Make failures diagnosable

Assume the next failure happens on a machine you cannot see and the logs are all anyone has. They must show which step failed, on what input, and why, without adding a line and running it again.

- Every place an error stops travelling owes a log entry: a `catch` that does not rethrow, a fallback or default, a retry, an error turned into a status code, exit code, toast, or `false`. Background tasks, jobs, and listeners have no caller to report for them, so they log their own failures.
- Before relying on a caller to report an error you propagate, open that caller and confirm it logs the error object. Wrap with context on the way up so the one entry tells the whole path.
- An entry names the operation, carries the identifiers and the offending input as fields, and includes the error itself with its cause and stack, not only its message. "Failed to process request" helps nobody.
- Log each failed external call (target, status or exit code, a bounded excerpt of the response or stderr) and each decision that silently changes what happens: skipped, nothing matched, fallback taken, feature off, early return. A run that "did nothing" with empty logs is the commonest dead end.
- Leave out the noise: "entering" and "done" lines, the same failure at every layer, an info line per loop item, payloads and secrets. Use the project's logger, levels, and error tracker.

## Prove it works

A test earns its place by catching a mistake someone could plausibly make. Before writing one, name the wrong implementation it would fail on: an off-by-one, the wrong branch, a missing permission check, a swapped argument. If the only way to break the test is to edit the line it mirrors, it is a change detector; do not write it.

- **Worth testing:** rules and calculations, branches, parsing and validation, permissions, state transitions, data writes, failure handling, wiring through a real entry point, and every bug you fix, reproduced as a failing test first when feasible.
- **Not worth testing:** that a constant, configuration value, CSS variable, colour, or piece of copy equals what you just wrote; that a class, field, or export exists; that something renders with no behaviour asserted; accessors; anything the type checker, framework, or library already guarantees; source text or file layout.
- **Fewer, stronger tests.** Each test costs CI time and upkeep for as long as it lives, so the count is a cost, not evidence. One test through the public entry point beats ten on glue, and a trivial or mechanical change needs none. Asked to add tests, cover the riskiest behaviour and say what you left out; do not pad.
- Assert observable results with literal expectations taken from the requirement, not recomputed with the production logic. Use real collaborators and fakes, mock only true boundaries, and do not accept "the mock was called" as proof.
- Run the relevant existing checks and required gates. Never reach green by weakening an assertion, skipping or deleting a test, or special-casing its input. Report failures that predate your change and verification you could not run.

## Finish

Report what changed, the checks actually run and their results, and what remains unverified or out of scope. Stop when the requested behaviour and its verification are complete.
