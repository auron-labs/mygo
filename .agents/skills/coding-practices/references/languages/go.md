# Go

Read when writing or changing Go code. These are defaults for when the project has no convention of its own; the project's established style, its lint configuration, and the `go` line in `go.mod` win. Language-neutral rules are in [Coding Practices](../../SKILL.md).

## First look

- `go.mod`: the `go` line decides which language and standard library features exist, so use nothing newer and do not raise it to get a feature. The `require` block shows what is already available (`golang.org/x/sync`, an assertion library, a logger) before anything new is considered.
- `.golangci.yml` or `.golangci.toml`: the enabled linters are the project's written style. Fix what they report instead of adding `//nolint`.
- A neighbouring package and its `_test.go` files: how errors are wrapped, how dependencies reach a constructor, and what tests assert with.
- How the project formats, vets, lints, and tests: look in `Makefile`, `mise.toml`, `Taskfile.yml`, or the CI workflow and run that. A bare `go test ./...` can miss build tags, `-race`, or a generate step.

## Use what Go already has

| Instead of hand-writing | Use | Since |
| --- | --- | --- |
| A multi-error type, or failures joined into one string | `errors.Join`; several `%w` verbs in one `fmt.Errorf` | 1.20 |
| Contains, index, sort, dedupe, clone, and reverse loops; `sort.Slice`; `minInt` and friends | `slices`, `maps`, `cmp.Compare`, and the `min`, `max`, `clear` builtins | 1.21 |
| A levelled or key-value logging wrapper, or a logging dependency used only for structure | `log/slog` | 1.21 |
| `for i := 0; i < n; i++` as a counter; `v := v` copies before a closure or goroutine | `for i := range n`; loop variables are already per-iteration | 1.22 |
| Path-parameter parsing, or a router dependency used only for methods and `{id}` segments | `http.ServeMux` patterns such as `"GET /items/{id}"`, read with `r.PathValue("id")` | 1.22 |
| First-non-empty `if` chains, `append` chains, `rand.Seed` boilerplate | `cmp.Or`, `slices.Concat`, `math/rand/v2` | 1.22 |
| Collect keys then sort; callback visitors and channel-based iterators | `slices.Sorted(maps.Keys(m))`; `iter.Seq` with `slices.Collect` | 1.23 |
| `context.WithCancel(context.Background())` in a test; `os.Chdir` with a manual restore | `t.Context()`, `t.Chdir()` | 1.24 |
| `wg.Add(1)`, `go func`, `defer wg.Done()`; sleeps and polling in tests of timers | `wg.Go(fn)`; `testing/synctest` | 1.25 |
| `var target *T` followed by `errors.As(err, &target)` | `errors.AsType[*T](err)` | 1.26 |

## Errors

- Wrap with `%w` and say what this function was doing: `fmt.Errorf("reading config %q: %w", path, err)`. Keep messages lowercase, with no trailing punctuation and no "failed to" prefix, because every layer adds a clause and the result is read as one line.
- Return an error or handle it, not both. Logging and returning produces a log line per layer for one failure, so log once where the chain ends (the handler, `main`, the worker loop) and check that it does: `slog.Error("syncing invoice", "invoice_id", id, "err", err)`, with identifiers as attributes. A handler that writes a 500, or a goroutine that drops its error, without logging leaves nothing to diagnose.
- Inspect with `errors.Is` and `errors.As`, because `==`, a type assertion, and matching on `err.Error()` all stop working once something wraps the error.
- Declare a sentinel (`var ErrNotFound = errors.New("store: not found")`) when callers only branch on the condition, and a struct type with `Unwrap` when they need data from it. Whatever you wrap with `%w` becomes part of your API, so translate a dependency's error such as `sql.ErrNoRows` into your own at the package boundary.
- Return errors from library and domain code. Keep `panic` for broken invariants and `Must` helpers run at start-up, and call `log.Fatal` or `os.Exit` only in `main`, because they skip every deferred cleanup.

```go
// Before: logged at every layer, cause flattened to text.
log.Printf("failed to load user: %v", err)
return nil, fmt.Errorf("failed to load user: %v", err)

// After: one clause of context, cause still matchable, logged once by whoever handles it.
return nil, fmt.Errorf("loading user %s: %w", id, err)
```

## Types, interfaces and API shape

- Start with a concrete type and return it from constructors. Declare an interface, usually unexported, in the package that consumes it and with only the methods that consumer calls, once there is a second implementation or a real seam: network, database, clock, filesystem.
- Do not add an interface so a test can mock your own in-process code. Test the concrete type, and keep the seam at the edge where the real thing is slow or nondeterministic.
- Make the zero value usable, or provide `New` taking required dependencies as parameters and optional settings in one config struct. Reach for functional options (`WithTimeout(...)`) only on a public API with many optional settings, because each option costs a function and hides the defaults.
- Use pointer receivers on any type that is mutated or holds a `sync.Mutex`, and keep one receiver kind per type. Embed only when the inner type's whole method set should be the outer type's API; otherwise use a named field, since embedding a `sync.Mutex` exports `Lock`.
- Write a type parameter when the same body would otherwise be copied per type or take `any` with assertions, not for a single instantiation. Keep `any`, `map[string]any`, and `reflect` for shapes unknown until run time, such as arbitrary JSON.

## Values, slices and maps

- Treat a nil slice as an empty one: `var out []T` works with `append`, `len`, and `range`. The exceptions are a nil map, which panics on write, and `encoding/json`, where a nil slice encodes as `null` and `[]T{}` as `[]`.
- Clone at ownership boundaries with `slices.Clone` or `maps.Clone`: when storing a slice or map argument, or returning one that is a field. `append` on a slice you were handed can write into the caller's backing array.
- Put `defer` straight after the successful acquire, and move a loop body that defers into its own function, because `defer` runs at function exit and every file, lock, or `rows` stays open until then. Check the error from `Close` on anything you wrote to.
- Use `time.Duration` and `time.Time` in signatures and config instead of `int` seconds, and compare instants with `Equal`, since `==` also compares location and the monotonic reading.

## Concurrency and context

- Write blocking functions that take `ctx` and return an `error`, and let the caller add `go`. Add concurrency only when the task needs it, because a `Start()` that spawns internally hides the goroutine's lifetime and drops its error.
- Before any `go` statement, know what stops the goroutine (`ctx` or a closed channel), who waits for it, and where its error goes. Use `errgroup.WithContext` with `SetLimit` when `golang.org/x/sync` is already required, in place of hand-built worker pools and error channels; otherwise `sync.WaitGroup` and `errors.Join`.
- Guard shared state with a `sync.Mutex` declared beside the fields it protects, and use channels to hand off work or signal completion. Only the sender closes a channel, and a lock is not held across I/O or a callback.
- Take `ctx context.Context` as the first parameter of anything that blocks or does I/O, and pass on the one you were given (`r.Context()` in a handler). Do not store it in a struct or start from `context.Background()` below `main`; `context.WithoutCancel` (1.21) covers work that must outlive the request.
- Honour cancellation: give every blocking `select` a `<-ctx.Done()` case, check `ctx.Err()` in long loops, and `defer cancel()` right after `WithTimeout` or `WithCancel`. Wait with a timer inside that `select`, not `time.Sleep`, which cannot be interrupted.

## Packages and naming

- Name a package for what it provides (`invoice`, `store`) and put a helper beside its caller or the type it serves. `util`, `common`, `helpers`, `models`, and `types` say nothing and collect everything; do not add them, or `pkg/` and layer directories the project does not already have.
- Choose names as they read at the call site, package included: `store.Open` and `user.New`, not `store.OpenStore` and `user.NewUser`. Getters drop `Get`, initialisms keep one case (`userID`, `HTTPClient`), and receivers are short and the same on every method.
- Unexport by default and put packages other modules should not import under `internal/`, which the compiler enforces. Import cycles do not compile: two packages that need each other are one package, or the consumer declares a small interface.
- Build dependencies in `main` and pass them in. Avoid `init()` side effects and mutable package variables, because `init` cannot return an error and runs before every test that imports the package; package level is for constants, sentinel errors, and `regexp.MustCompile`.

## Tests

- Use a table with `t.Run(tc.name, ...)` when cases differ only in inputs and expected results. When cases need different setup, or the loop body starts branching on per-case flags and setup funcs, write separate test functions.
- Start helpers with `t.Helper()`, pass `t`, and fail inside them with `t.Fatalf` instead of returning an error. Use `t.Cleanup`, `t.TempDir()`, `t.Setenv()`, and `t.Context()` (1.24) so teardown and cancellation are tied to the test.
- Prefer the real type, then a small hand-written fake of the consumer's interface, then `httptest.NewServer` or `httptest.NewRecorder` for HTTP. Call-expectation mocks assert how the code is written and break on every refactor; use the mock or assertion library the project already has, and do not add one.
- Do not synchronise with `time.Sleep`. Wait on a channel or `WaitGroup`, inject the clock as `now func() time.Time`, or run timer code under `testing/synctest` (1.25), and run with `-race` when the change touches goroutines.
- Assert errors with `errors.Is` or `errors.As` and values with `slices.Equal`, `maps.Equal`, or the project's diff helper, since matching `err.Error()` text ties the test to wording. Report as `Parse(%q) = %v, want %v`, with `t.Errorf` unless continuing is pointless.

## Smells in generated Go

| Smell | Write instead |
| --- | --- |
| `type UserService interface` beside `userServiceImpl`, its only implementation | Export the struct; let a consumer declare the methods it needs |
| `x, _ := f()`, or `if err != nil { return nil }` | Return the wrapped error, or handle it and comment why ignoring is safe |
| `var e *MyError` then `return e` from a function returning `error` | `return nil`; a nil pointer inside an interface is not `== nil` |
| `x, err := f()` in a nested block while an outer `err` is returned later | Declare `x` first and assign with `=`, or return inside the block |
| `go func() { ... }()` that nothing stops, waits for, or collects errors from | A blocking function taking `ctx`, started by an owner that waits |
| `context.Background()` or `context.TODO()` below `main`; a `ctx` struct field | The caller's `ctx`, threaded as the first parameter |
| `http.Get` or a zero `http.Client`, which never time out; `http.Error(...)` with no `return` | A client with `Timeout` or a request built with `ctx`; `return` after writing the error |
| `GetName()` and setters for every field, builders, `WithX` options for two settings | Exported fields or one config struct; a `Name()` method only where an invariant needs it |
| An `iota` enum whose zero value is a real state | Reserve zero for unset when absence must be distinguishable |
| `// NewClient creates a new client.` and other comments that restate the name | What the caller cannot see: units, ownership, errors returned, goroutine safety |
