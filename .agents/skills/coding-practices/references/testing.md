# Testable Code and Tests

Read when adding or changing tests, or when code is hard to test. Difficulty writing a test is usually information about the design, so look at the design before reaching for heavier mocking.

## Design code so it can be tested

- Separate decisions from effects. Work out what should happen in a function that takes values and returns values, then apply the result in a thin layer that does the I/O.
- Pass collaborators in, along with time, randomness, and environment values. A test can then supply a fixed clock or an in-memory store without patching globals.
- Keep I/O at the edges: read and parse at the entry point, pass plain data inward, write at the end. Code in the middle should not know where its data came from.
- Do no work in constructors or at import. Connecting, reading files, or starting tasks there makes every test pay for it and makes load order matter.
- Make output deterministic: stable ordering, and no timestamps or generated identifiers unless they were passed in.

## Decide whether the test is worth writing

Name the realistic mistake the test would catch: an off-by-one, the wrong branch, a missing permission check, a swapped argument, a dropped field. If the only way to make it fail is to edit the line it mirrors, it detects change, not defects. Every test also costs CI time and upkeep for as long as it lives, so the number of tests is a cost, not evidence of quality.

| Not worth writing | Why | What gives the confidence instead |
| --- | --- | --- |
| A constant, configuration value, CSS variable, colour, or piece of copy equals what was just written | It restates the source and fails only when someone changes the value on purpose. | Nothing; for appearance, look at the rendered result. |
| A class, method, field, export, or file exists; a value has a certain type | The compiler, type checker, or first real use already says so. | A test of the behaviour that uses it. |
| A component or page renders, with nothing about behaviour asserted; a snapshot of whole markup | It passes for wrong output and breaks on every harmless edit. | Assert what the user can do and see: the invalid form shows its error and does not submit. |
| Getters, setters, pass-through methods, trivial constructors | No logic, so no defect to catch. | Coverage arrives through the behaviour that calls them. |
| The framework or a library does its job: the ORM saves, the router routes, the validator's built-in rule works | It tests someone else's code. | Test your rule, query, or configuration through a real entry point. |
| Source text, file layout, or documentation wording matched by string search | It fails on refactors that change nothing. | A lint rule or type, if the constraint is real. |
| The same behaviour again at another level, or one case per trivial input variation | Extra run time for no new failure it could catch. | One test at the lowest level that exercises the risk, with boundary cases only. |

- Do test behaviour that can go wrong and that someone would notice: rules and calculations, branches, parsing and validation, permissions and tenant boundaries, state transitions, data writes, money and time, failure handling, and every bug you fix.
- Use the lowest level that exercises the real risk. Logic with many cases suits focused tests; wiring, queries, serialisation, and configuration need a test through the real entry point, and one such test often replaces many on glue.
- Test through the public interface. If a private helper seems to need its own test, it is either reachable through public behaviour or a concept that deserves its own unit.
- Cover the inputs where defects cluster: empty, zero, one, many, the last item, boundaries, duplicates, malformed input, and the failure of each external call.
- A trivial or mechanical change needs no new test. Asked to add tests, cover the riskiest behaviour first and say what you left untested instead of padding the count. Do not add to a pile of low-value tests; remove the ones your change makes obsolete and mention the rest.

## Write a test worth keeping

- One behaviour per test, so a failure names what broke. Several assertions are fine when they describe the same outcome.
- Name the test for the behaviour and its condition, such as "rejects an expired coupon", not the method name or a number.
- Arrange, act, assert, in that order and visibly separate. Keep the data that explains the expected result in the test body, not in distant shared setup.
- Derive the expected value from the requirement, a worked example, or a trusted reference. Recomputing it with the production logic makes the test agree with any bug.
- Write expectations as specific literals (`"00123"`, `90`, a named error), not "is truthy" or "does not throw". Add a failure message when the default output would not tell a reader what went wrong.

## Test doubles

- Prefer the real object. Use a fake, such as an in-memory implementation, for things that are slow or external, and a mock only when neither fits.
- Mock true boundaries: network services, third-party APIs, the clock, payments, email. Mocking the project's own modules tests the wiring you imagined, not the wiring that exists.
- Assert on outcomes: the returned value, stored state, or emitted message. A test whose only assertions are that a mock was called proves its own setup.
- Check an interaction only when the call is the behaviour, such as "sends one email", and keep an outcome assertion beside it.
- Make doubles faithful: the same shape, required fields, and failure modes as the real thing. A stub that returns only `{ success: true }` hides the crash production will hit.

## Test smells

| Smell | Why it hurts | Do instead |
| --- | --- | --- |
| Mirrors the implementation | Expected values built with the same logic pass with the same bug. | Use literal expectations taken from the requirement. |
| Asserts only on mocks | It verifies the test's setup, not the code's behaviour. | Assert on real output or state. |
| Tests private structure | It breaks on every refactor and catches no defect. | Go through the public interface. |
| Vague assertion | "Not null" and "does not throw" pass for wrong results. | Assert the specific value or error. |
| Everything mocked | No real code path runs, and many mocks signal too many collaborators. | Use real parts; mock only boundaries; simplify the unit. |
| Shared or order-dependent state | Results change with run order and parallelism. | Each test builds and cleans up its own state. |
| Sleeps and real time | Slow, and flaky under load. | Inject the clock, or wait on a condition. |
| Hidden setup | A large fixture hides why the result is expected. | Keep relevant data in the test; use helpers for the rest. |

## Keep the suite honest

- A failing test is evidence. Decide whether the code or the test is wrong before changing either.
- Do not get to green by loosening an assertion, skipping or deleting a test, special-casing the test's input, or regenerating expected output without reading the difference.
- When behaviour is meant to change, update the expectation to the new requirement and say so. Report failures that predate your change and checks you could not run.
- For a bug, write the test that reproduces it and watch it fail for the right reason before fixing. A test you have never seen fail may not test anything.
- A flaky test is a defect with a cause: shared state, timing, ordering, or a real network call. Find the cause; retries and longer sleeps only hide it.
