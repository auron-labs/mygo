# Rust

Read when writing or changing Rust code. These are defaults for when the project has no convention of its own; the project's established style, lint configuration, edition, and `rust-version` in `Cargo.toml` win. Language-neutral rules are in [Coding Practices](../../SKILL.md).

## First look

- `Cargo.toml`: `edition` and `rust-version` decide which syntax and std APIs exist; without `rust-version`, the toolchain file or CI does. Note whether the crate is a library with outside callers or an application: a library's `pub` items are a contract, an application can stay concrete and simple.
- `[lints]` or `[workspace.lints]`, `clippy.toml`, and `rustfmt.toml`: write code that passes the project's lints instead of suppressing them.
- Existing dependencies and a nearby module: which error crate (`thiserror`, `anyhow`, `eyre`, `snafu`, or none), which async runtime, and how errors and tests are laid out. Match them; do not add a second style.
- How the project runs fmt, clippy, and tests (a task runner, `xtask`, or the CI config). Use those commands and flags. If the tree is not already rustfmt-clean, format only the files you changed, because a whole-tree reformat buries the change.

## Use what Rust already has

| Instead of hand-writing | Use | Since |
| --- | --- | --- |
| `format!("{}: {}", name, count)` | Inline arguments, `format!("{name}: {count}")`; plain identifiers only | 1.58 |
| `impl Default` that only picks an enum variant | `#[derive(Default)]` with `#[default]` on the variant | 1.62 |
| `Arc` clones so spawned threads can read local data | `std::thread::scope`, whose threads borrow from the stack | 1.63 |
| `match` or `if let` written only to return early | `let Some(x) = opt else { return ... };` | 1.65 |
| `map_or(false, ..)`, `map_or(true, ..)` | `Option::is_some_and`, `Result::is_ok_and`; `Option::is_none_or` | 1.70; 1.82 |
| `lazy_static!`, `once_cell` | `std::sync::OnceLock`; `std::sync::LazyLock` | 1.70; 1.80 |
| `#[async_trait]` on a trait never used as `dyn` | `async fn` in traits | 1.75 |
| `#[allow(lint)]` | `#[expect(lint, reason = "...")]`, which warns once the lint stops firing | 1.81 |
| Closures returning `Box::pin(async move { .. })` | Async closures, `async \|x\| ..`, with `AsyncFn` bounds | 1.85 |
| Nested `if let` | `let` chains, `if let Some(x) = a && x > 0`; edition 2024 only | 1.88 |

## Errors and panics

- Return `Result` for anything that input, I/O, or the environment can cause. Keep `unwrap`, `expect`, `v[i]`, and `unreachable!` for invariants the surrounding code establishes, and say why in `expect("...")`: a panic reports a bug, not a failure the caller could handle.
- Propagate with `?` and add what the lower error lacks: the operation and the path, key, or line. A bare `io::Error` says "No such file or directory" without naming the file.
- For errors a caller matches on, define an enum or struct that implements `Display` and `std::error::Error`, carries the data needed to act, and returns the wrapped cause from `source()`; use `thiserror` when it is already a dependency. `String`, `()`, and `Box<dyn Error>` give callers nothing to match.
- In an application, one opaque error with context is enough: the project's `anyhow` or `eyre` if present, otherwise `Box<dyn Error + Send + Sync>`. Keep those types out of a library's public signatures.
- Log an error where it is handled, with its whole chain. `{err}` prints only the outermost message, because the causes sit behind `source()`: use `{err:#}` or `{err:?}` with `anyhow` or `eyre`, record the error as a `tracing` field (`error = ?err`), or walk `source()`, and add the path or id as fields.
- Write `Display` messages in lowercase with no trailing full stop, and leave the cause's text to `source()`, because reporters that walk the chain would print it twice. `fn main() -> Result<(), E>` prints `E` with `Debug`, so a CLI with its own error type prints the `Display` chain itself and returns an `ExitCode`.

```rust
// Before: panics on a missing file or a bad value, and the message names neither.
let text = fs::read_to_string(path).unwrap();
let port: u16 = text.trim().parse().expect("invalid port");

// After: the caller gets a typed error holding the path and the cause.
let text = fs::read_to_string(path)
    .map_err(|source| ConfigError::Read { path: path.to_owned(), source })?;
let port: u16 = text.trim().parse()
    .map_err(|source| ConfigError::Port { path: path.to_owned(), source })?;
```

## Ownership and signatures

- Take the borrowed form of a parameter: `&str`, `&[T]`, `&Path`, `Option<&T>`, not `&String`, `&Vec<T>`, `&PathBuf`, `&Option<T>`, so callers can pass literals, slices, and owned values alike. `impl AsRef<Path>` or `impl Into<String>` earns its place on a public library entry point, not on internal functions.
- Take `T` by value when the function stores or consumes it, instead of `&T` with a `.clone()` inside, so the caller decides whether a copy is needed. Return owned values (`String`, `Vec<T>`) unless the result is plainly a view into an argument.
- A `.clone()` added to quieten the borrow checker is a design question: first shorten the borrow with a block or a named `let`, move a field out with `std::mem::take` or `Option::take`, or split the struct so its parts borrow separately. Cloning an `Arc` or small data on purpose is fine.
- Reach for `Rc<RefCell<T>>` or `Arc<Mutex<T>>` only when shared ownership is the design, since they move borrow errors to run time; pass `&mut T` down the call stack, or give a task ownership and take the result back from its handle. Constructors return `Self`, and the caller chooses the wrapper.
- Let structs own their data (`String`, `PathBuf`, `Vec<T>`), because a `&'a` field puts a lifetime on every type that contains it. Write lifetimes only where elision fails, and read a demand for `'static` as a request for an owned value.

## Types that carry meaning

- Replace a `bool` parameter with a two-variant enum or two functions: `report(Detail::Full)` reads at the call site and `report(true)` does not. A closed set of strings likewise becomes an enum with `FromStr` and `Display`.
- Use `Option` for absence instead of `-1`, `0`, or `""`, and a data-carrying enum instead of a struct whose fields are valid only in some states.
- Give a value with an invariant, or an id or unit that is easy to mix up with another, a newtype with a private field and one fallible constructor (`TryFrom`, `FromStr`, or `new() -> Result`); code past that point trusts the type. Plain data with no invariant keeps public fields, where getters, setters, and a validating constructor are noise.
- Match your own enums exhaustively, with no `_` arm, so that adding a variant fails to compile at every place that must handle it. Keep the wildcard for primitives and for foreign `#[non_exhaustive]` enums.
- Convert numbers with `From` when the conversion is lossless and `TryFrom` when it is not, because `as` truncates, wraps, or saturates silently.

## Traits and API shape

- Implement the standard trait instead of an ad hoc method: `From` or `TryFrom` (never `Into`), `FromStr`, `Display`, `Default`, `IntoIterator`. Callers then get `?`, `.into()`, `.parse()`, `format!`, and `for` without learning new names.
- Derive `Debug` on every type, and `Clone`, `PartialEq`, `Eq`, `Hash`, `Ord`, `Default` where they make sense; a library derives eagerly because downstream crates cannot add them. Keep `PartialEq`, `Ord`, and `Hash` in agreement: derive all of them or hand-write all of them over the same fields, or maps and sorts misbehave.
- Start with concrete types, adding a generic parameter when two real types need it and `dyn Trait` for a mixed collection or an implementation chosen at run time. A trait with one implementer, or `<S: AsRef<str>>` on a private function, is ceremony.
- Keep items private, then `pub(crate)`, then `pub`. In a library, mark public enums and structs that may grow `#[non_exhaustive]`, and put `#[must_use]` where dropping the result is certainly a bug, such as a builder method or a guard.
- Follow std naming, because it signals cost: getters without `get_` that return a reference (`fn name(&self) -> &str`), `as_` for free views, `to_` for conversions that do work, `into_` for ones that consume `self`.

## Async and concurrency

Task, lock, and `select!` names below are tokio's; use the equivalents of the runtime the project already has.

- Release a `std::sync::Mutex` guard or `RefCell` borrow before `.await`: take what you need inside a block, then await. A guard held across the await makes the future `!Send` or stalls every task waiting on the lock; use the runtime's async mutex only when the lock has to span the await.
- Keep blocking work out of async functions: `std::fs`, `std::thread::sleep`, synchronous clients, and long CPU loops hold an executor thread. Use the async equivalent or `spawn_blocking`.
- Give every spawned task an owner. Keep the `JoinHandle` or `JoinSet`, await it, and handle both its error and a panic, because a dropped handle detaches the task and its failure disappears.
- In `select!`, the branches that lose are dropped at their last `.await`. Use only cancel-safe operations there (a channel `recv` is; `read_exact` or a multi-step write is not), or create the future once outside the loop and poll it by reference.
- Write a plain `fn` when nothing inside awaits. An `async fn` that never awaits only spreads `.await` through its callers.

## Tests

- Keep parsing and decisions in functions that take `&str`, `impl Read`, or plain values and return data, and let `main` or the handler do the I/O. Write output to an `impl Write` parameter instead of `println!`, so a test needs no files or child process.
- `unwrap` and `expect` are fine in tests: the panic is the assertion and points at the line. Return `Result` from a test only when a long run of `?` reads better.
- Assert on an error's variant and data with `matches!` or `assert_eq!`, not on its message text. Give `#[should_panic]` an `expected = "..."`, or it passes on any panic.
- In a library, doc examples are compiled and run by `cargo test`. Keep them real, and use `?` behind hidden `# ` lines instead of `unwrap`, since readers copy them.

## Smells in generated Rust

| Smell | Write instead |
| --- | --- |
| `expect("failed to ...")` or `unwrap_or_else(\|e\| panic!(..))` where an `unwrap` stood | That is the same panic with more words. Return the error |
| `if x.is_some() { x.unwrap() }` | `if let Some(x) = x`, `let ... else`, or `?` |
| `Result<T, String>`, `map_err(\|e\| e.to_string())`, `map_err(\|_\| ..)` | A typed error that keeps the cause as its `source()` |
| `for i in 0..v.len()` with `v[i]`; a `Vec` filled by a `push` loop | `for x in &v`, `enumerate`, `zip`, `windows`; `filter`, `map`, `collect`, with `collect::<Result<Vec<_>, _>>()?` for fallible steps |
| A long chain with nested closures, `for_each` side effects, or a tuple-state `fold` | A plain `for` loop, which is clearer once the body has several steps, early exits, `?`, or `.await` |
| `.collect::<Vec<_>>()` only to iterate again; `.to_string()` or `.clone()` on a value read once | Pass the iterator or the borrow along |
| `HashMap` iterated into output, a serialised file, or an assertion | `BTreeMap`, or sort first: hash order changes between runs |
| `#![deny(warnings)]`; `#[allow(dead_code)]` or `#[allow(clippy::..)]` to get a clean build | Fix the cause or delete the dead code. A justified exception is `#[expect(lint, reason = "...")]` on the narrowest item |
| `unsafe`, `transmute`, or `unsafe impl Send` to get past the compiler | A safe design. Where `unsafe` is truly required, such as FFI, the smallest block with a `// SAFETY:` comment saying why the invariants hold |
| Java-shaped code: `FooManager`, getters and setters on every field, a builder for a three-field struct | A name for what the type is, public fields for plain data, a struct literal with `..Default::default()` |
