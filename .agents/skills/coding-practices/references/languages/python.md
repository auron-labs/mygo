# Python

Read when writing or changing Python. These are defaults for when the project has no convention of its own; the project's established style, lint and type-checker configuration, and `requires-python` win. Language-neutral rules are in [Coding Practices](../../SKILL.md).

## First look

- `requires-python` in `pyproject.toml` decides which syntax and standard library exist. Write for the oldest supported version, not the installed interpreter, and use a backport such as `typing_extensions` only when it is already a dependency.
- Declared dependencies and the lockfile (`uv.lock`, `poetry.lock`, `requirements*.txt`) name the package manager and what is already installed. Use the validation, HTTP, CLI, or test library the project has before writing or adding one.
- Ruff, mypy, and pyright settings are the style guide, including how strict typing is. Write code that passes as configured instead of adding `# noqa`.
- A neighbouring module and its test show how this project names things, raises, logs, and passes dependencies. Find the format, lint, type-check, and test commands in `pyproject.toml`, the task runner, or CI; do not assume bare `pytest` and `ruff` work.

## Use what Python already has

| Instead of hand-writing | Use | Since |
| --- | --- | --- |
| `typing.List`, `Dict`, `Optional`, `Union` | `list[str]`, `dict[str, int]`, `X \| None` | 3.9, 3.10 |
| `TypeVar` and `TypeAlias` declarations | `def first[T](xs: Sequence[T]) -> T`, `class Box[T]`, `type Pair[T] = tuple[T, T]` | 3.12 |
| `__init__`, `__eq__`, `__repr__`, and `__slots__` for a record | `@dataclass(frozen=True, slots=True, kw_only=True)` | 3.10 |
| `class Status(str, Enum)` or bare string constants | `enum.StrEnum` | 3.11 |
| Slice arithmetic for chunks and neighbours; a length check before `zip` | `itertools.batched`, `itertools.pairwise`, `zip(a, b, strict=True)` | 3.12, 3.10, 3.10 |
| `s[len(prefix):]` after `startswith`; `lru_cache(maxsize=None)` | `str.removeprefix`, `str.removesuffix`; `functools.cache` | 3.9 |
| `datetime.utcnow()`, `pytz` | `datetime.now(UTC)` (`timezone.utc` before 3.11), `zoneinfo.ZoneInfo` | 3.11, 3.9 |
| A TOML parser dependency for reading; data paths built from `__file__` | `tomllib`; `importlib.resources.files()` | 3.11, 3.9 |
| `gather` with manual cancellation, `wait_for` wrappers, `run_in_executor(None, ...)` | `asyncio.TaskGroup`, `asyncio.timeout`, `asyncio.to_thread` | 3.11, 3.11, 3.9 |
| Quoted own-class return types, `raise AssertionError("unreachable")`, unchecked overrides | `typing.Self`, `typing.assert_never`, `@typing.override` | 3.11, 3.11, 3.12 |

## Types and data

- Annotate the parameters and return type of every public function in the newest syntax the minimum version allows, and leave obvious locals to inference. The signature is the documentation the checker keeps honest.
- Accept the loosest type the body needs (`Iterable`, `Sequence`, `Mapping` from `collections.abc`) and return a concrete `list` or `dict`. Callers can then pass a tuple or generator, and a `Mapping` parameter promises not to mutate.
- Give a value with known fields a type: `@dataclass(frozen=True, slots=True)` by default, `NamedTuple` when callers unpack it, `TypedDict` only for data that must stay a dict such as a JSON payload. A `dict[str, Any]` passed through layers hides its fields from both the reader and the checker.
- Model a closed set of values as an `Enum`, `StrEnum`, or `Literal[...]`, and branch on it with `match` ending in `case _: assert_never(value)`. The checker then reports every branch a new member needs.
- Treat `Any`, `cast()`, and `# type: ignore` as escape hatches: `Any` turns checking off for everything it touches, `cast` checks nothing at runtime, and an ignore should name its code, as in `# type: ignore[arg-type]`. Type unknown input as `object` and narrow it with `isinstance` or the validation library the project already has (pydantic, attrs, msgspec).

## Values and iteration

- Test for absence with `is None`. `if limit:` and `limit or default` also fire on `0`, `""`, and empty collections, so a valid falsy argument is silently replaced.
- Use a comprehension for one transform or filter that builds a collection, and a generator expression when feeding `sum`, `any`, `all`, `min`, or `"".join`. Keep a `for` loop when there are side effects, error handling, or more than two clauses, because a nested comprehension reads worse than the loop it replaced.
- Reach for `enumerate`, `zip`, `dict.items()`, `Counter`, `defaultdict`, and `itertools` before index arithmetic and hand-built accumulators. `range(len(xs))` is where off-by-one errors live.
- Keep datetimes timezone-aware and convert at the edges, because naive and aware values cannot be ordered against each other and a naive one is read as local time. Use `Decimal` built from strings, or integer minor units, for money, and `time.monotonic()` for elapsed time.

## Errors and resources

- Catch the narrowest exception you can handle, around the smallest block that raises it, and let the rest reach the boundary that reports it. A broad handler also hides the `TypeError` and `AttributeError` from bugs in your own code.
- Translate with `raise ConfigError(f"cannot load {path}") from err` so the cause survives, and re-raise with a bare `raise`. Add an exception class only when a caller catches it separately; otherwise `ValueError`, `LookupError`, and the other built-ins say enough.
- For files, the network, and anything another process can change, attempt the operation and catch `FileNotFoundError` instead of testing `exists()` first, because the check races with the use. Keep `contextlib.suppress` to a single statement whose failure genuinely means nothing.
- Hold files, locks, connections, and temporary directories in `with`, and wrap paired setup and teardown in `@contextmanager` instead of repeating `try`/`finally` at call sites. Use `pathlib.Path`, and pass `encoding="utf-8"` to text I/O because before 3.15 the default is the machine's locale.
- Log through `logging.getLogger(__name__)` or the project's logger, not `print`, and pass values as arguments: `log.info("loaded %d rows", n)`. Formatting is then skipped when the level is off.
- Wherever an `except` does not re-raise, call `log.exception("syncing invoice %s", invoice_id)`, or pass `exc_info=True`, so the traceback and cause chain are recorded. `f"failed: {err}"` drops both, and `str(err)` is empty for exceptions such as a bare `TimeoutError()`.

## Functions, classes and modules

- Start with a function. A class earns its place when it holds state across calls or is one of several implementations; a class with `__init__` and one method is a function, with `functools.partial` when configuration must be bound.
- Expose plain attributes and switch to `@property` later if one needs validation or computing, since callers do not change. Write a module function instead of a `@staticmethod`, and keep `@classmethod` for alternative constructors.
- Make boolean and optional parameters keyword-only with a bare `*`, so call sites read `fetch(url, retry=False)` and not `fetch(url, False)`.
- Type a dependency as a small `Protocol` declared beside the code that uses it, and pass the collaborator in. Tests and second implementations then satisfy it without inheriting; keep `abc.ABC` for a base that shares behaviour, and prefer composition to mixins.
- Importing a module should only define things. Reading the environment, opening connections, configuring logging, and filling mutable module globals belong in `main()` or a factory, run under `if __name__ == "__main__":`, because otherwise every importer and every test pays for them and cannot substitute them.

```python
# Generated: stateless class, dict records, falsy default
class ReportBuilder:
    def build(self, rows: List[Dict[str, Any]], limit: Optional[int] = None) -> Dict[str, Any]:
        limit = limit or 100  # limit=0 silently becomes 100
        return {"rows": rows[:limit], "truncated": len(rows) > limit}

# Preferred: function, typed records, explicit None check
def build_report(rows: Sequence[Row], limit: int | None = None) -> Report:
    if limit is None:
        limit = 100
    return Report(rows=tuple(rows[:limit]), truncated=len(rows) > limit)
```

## Async

- Keep blocking calls out of coroutines: `time.sleep`, `requests`, a synchronous database driver, or a CPU-bound loop stalls every task on the event loop. Use the async client the project already has, or `await asyncio.to_thread(fn, arg)`.
- Run concurrent work in `async with asyncio.TaskGroup() as tg:` and read `task.result()` after the block. It cancels the siblings when one task fails and raises an `ExceptionGroup` to handle with `except*`; bare `gather` leaves the others running, and `return_exceptions=True` is right only when every result is then inspected.
- Give each task from `asyncio.create_task` an owner that keeps a reference and awaits or cancels it. The loop holds only weak references, so an unowned task can vanish mid-flight and its exception is never seen.
- Bound waits with `async with asyncio.timeout(seconds):` and fan-out over large inputs with an `asyncio.Semaphore`. Clean up in `finally` and let `asyncio.CancelledError` propagate, because a bare `except:` swallows it and the task never stops.

## Tests

- Write pytest tests as plain functions with bare `assert`, using the runner and async plugin the project already has. Assertion rewriting shows both sides of a failure, so `TestCase` classes and `assertEqual` add only noise.
- Use the built-in fixtures before hand-rolled setup: `tmp_path` for files, `monkeypatch` for environment variables, attributes, and the working directory, `caplog` and `capsys` for output. They undo themselves; shared setup goes in a `yield` fixture in the nearest `conftest.py`.
- Express a table of cases with `@pytest.mark.parametrize` and `pytest.param(..., id="empty input")`, not copied tests or a loop inside one test, which stops at the first failing case without naming it. Keep raising and non-raising cases in separate tests instead of branching on a flag.
- Assert failures with `with pytest.raises(ValueError, match="negative"):` around the one statement that should raise, so an error raised earlier for another reason does not pass the test.
- Prefer a small fake passed in as a parameter (client, repository, clock) to `mock.patch` on internals, and assert on results, not on `assert_called_once_with`, so tests need no network, sleeps, or real clock. When patching is needed, patch the name where the code under test looks it up and use `autospec=True`.

## Smells in generated Python

| Smell | Write instead |
| --- | --- |
| `except Exception as e:` then log and return `None`, `False`, or `{"error": str(e)}` | Catch the specific error where recovery exists; otherwise let it propagate |
| A `Manager`, `Helper`, or `Utils` class of static methods; `get_x()` and `set_x()` | Module functions; an attribute or `@property` |
| Bare `dict`, `list`, `tuple`, or `Callable` in a signature; `-> Any` when the result is known | `dict[str, int]`, `Callable[[int], str]`, the real return type |
| `def add(item, items=[])`; `def stamp(now=datetime.now())` | A `None` default built inside the function; `field(default_factory=list)` in a dataclass |
| `isinstance`, `hasattr`, or `getattr(x, "name", None)` guards on a value whose type is already annotated | Trust the annotation; validate once where the data enters |
| An `Args:` and `Returns:` docstring restating the annotations; comments narrating each line | One line saying what the signature cannot, in the project's docstring style |
| Hand-written `to_dict()`, `from_dict()`, or `copy_with()` on a record | `dataclasses.asdict` and `replace`, or the project's validation library |
| `subprocess.run(f"git log {ref}", shell=True)`; `cursor.execute(f"... {user_id}")` | `subprocess.run(["git", "log", ref], check=True)`; the driver's placeholders |
| Imports inside functions to dodge a cycle; `except ImportError` or `sys.version_info` fallbacks for versions below `requires-python` | Top-level imports; move the shared piece to a third module; delete the fallback |
| `async def` that awaits nothing; `asyncio.run()` or a new event loop inside library code | A plain function; one `asyncio.run(main())` at the entry point |
