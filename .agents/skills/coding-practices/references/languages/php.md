# PHP

Read when writing or changing PHP code. These are defaults for when the project has no convention of its own; the project's established style, its analyser level, and the PHP version constraint in `composer.json` win. Language-neutral rules are in [Coding Practices](../../SKILL.md).

## First look

- `require.php` and `config.platform.php` in `composer.json` decide which syntax and functions exist, at the constraint's minimum. A newer local interpreter does not raise it.
- Read `composer.json` and `composer.lock` for installed packages, and search the project's own helpers, before writing a utility: the framework or a dependency probably has it.
- Read `phpstan.neon` or `psalm.xml` (level and baseline), the Pint or PHP-CS-Fixer config, and two neighbouring files to see whether they declare `strict_types`, mark classes `final`, and use Pest or PHPUnit.
- Find how the project formats, analyses, and tests in the `scripts` section of `composer.json`, the task runner, or CI, and run those commands instead of guessing at `vendor/bin` invocations.

## Use what PHP already has

| Instead of hand-writing | Use | Since |
| --- | --- | --- |
| `strpos($s, $x) !== false`, `substr` comparisons | `str_contains`, `str_starts_with`, `str_ends_with` | 8.0 |
| A `switch` that assigns or returns a value | `match`: strict comparison, no fall-through, throws on an unhandled value | 8.0 |
| Property declarations plus `$this->x = $x` lines | Constructor promotion | 8.0 |
| Positional `null, null, true` to reach a later parameter; boolean flags nobody can read | Named arguments: `in_array($id, $ids, strict: true)` | 8.0 |
| Class constants or bare strings for a closed set; `fn ($s) => trim($s)` wrappers | Backed enums; first-class callables such as `trim(...)` | 8.1 |
| Private properties with getters on a value object | `readonly` properties, or a `readonly class` | 8.1, 8.2 |
| Decode-to-validate; docblock types on constants; hoping a method still overrides its parent | `json_validate`, typed class constants, `#[\Override]` | 8.3 |
| A `foreach` search with `break`; `array_filter` then `reset` | `array_find`, `array_find_key`, `array_any`, `array_all` | 8.4 |
| Trivial getter and setter pairs; a private property with a public getter | Property hooks; asymmetric visibility such as `public private(set)` | 8.4 |
| `reset` and `end` wrappers; nested call chains; clone-then-assign in `with*()` methods | `array_first`, `array_last`; the pipe operator; `clone($this, ['x' => $x])` | 8.5 |

## Types and data

- Declare `strict_types=1` in new files when neighbouring files do, or when there is no convention. Leave existing files alone in an unrelated change, because the directive alters scalar coercion for every call made from that file.
- Put native types on every parameter, return, and property, and use `void` instead of a meaningless `true`. Keep PHPDoc for what native types cannot say (`list<Order>`, `array<string, int>`, `array{id: int, total: int}`, `class-string<T>`, generics) and never to restate the signature.
- Give a string-keyed array a small `final readonly class` with a promoted constructor once it crosses more than one function boundary, because every reader otherwise has to rediscover its keys. A short array used locally is fine. `readonly` is shallow: objects it holds can still change.
- Use a backed enum for a closed set that is stored or sent over the wire, keeping the values already persisted. Convert with `tryFrom()` at the boundary, pass the enum inward, and map it with a `match` that has no `default` so a new case is reported instead of falling into the wrong arm.
- Treat an analyser error as a question about the contract. Fix the type at its source or narrow with `instanceof`; an added `@phpstan-ignore`, inline `@var`, cast, baseline entry, or lowered level hides the next real error as well.

```php
// Before: the caller must know the keys, and that false means "no rate"
function findRate(array $params) { /* ... */ return false; }

// After: the signature carries the shape, and failure cannot pass as a result
final readonly class RateQuery
{
    public function __construct(public Currency $from, public Currency $to, public DateTimeImmutable $on) {}
}

function findRate(RateQuery $query): Rate { /* throws RateUnavailable */ }
```

## Values, comparison, and absence

- Compare with `===` and pass `true` as the strict flag to `in_array` and `array_search`. Loose comparison treats numeric strings as numbers, so `'1e3' == '1000'` and `in_array('01', ['1'])` are both true, and `switch` compares the same way.
- Say which emptiness you mean (`=== null`, `=== ''`, `=== []`) instead of `empty()` or `?:`, because both treat `0`, `'0'`, and `[]` as nothing and silently drop a valid zero.
- Use `??` and `isset()` only where missing and `null` mean the same thing. Use `array_key_exists()` when an explicit `null` must be distinguished from an omitted key, as in a partial update.
- Use `?->` where `null` is a legitimate outcome, not to quiet a nullability error. A chain of them turns a broken invariant into a `null` that surfaces far from its cause.
- Use `DateTimeImmutable` instead of `DateTime`, because `modify()` on a shared `DateTime` changes it for every holder. Keep money in integer minor units or the project's decimal type: `(int) ((0.1 + 0.7) * 10)` is `7`.

## Errors

- Throw when a function cannot do what its name promises. Return `?T` only when absence is an ordinary answer, and never `false` or a `['success' => false]` array, because a caller that forgets the check carries on with bad data.
- Check built-ins that signal failure by return value at the call: `strpos` and `array_search` return `0` for the first position and `false` for none, and `file_get_contents`, `preg_match`, and `strtotime` return `false`. Pass `JSON_THROW_ON_ERROR` to `json_decode` and `json_encode`, and handle the failure instead of prefixing `@`.
- Catch the narrowest type at a place that can recover, translate, or clean up. Pass the original as `previous` when wrapping, use `finally` for cleanup, and keep `catch (\Throwable)` for the outermost boundary that reports and rethrows.
- Log where an exception is handled, passing the object under PSR-3's `exception` context key beside the identifiers: `$logger->error('Syncing invoice failed', ['invoice_id' => $id, 'exception' => $e])`. `$e->getMessage()` alone drops the class, trace, and `previous` chain; in Laravel, `report($e)` records a caught exception when the request carries on.
- Reach for `InvalidArgumentException`, `DomainException`, or `RuntimeException` first. Add an exception class when a caller catches it specifically or it carries useful context, not to build a hierarchy.

## Structure and testability

- Inject collaborators through the constructor as promoted `private readonly` properties instead of calling `new`, a static method, or the container inside the logic, so a test can hand in a fake. `new` remains right for value objects and exceptions.
- Pass the current time, random values, and configuration in (the project's clock, or a `DateTimeImmutable $now` argument) instead of calling `time()`, `date()`, `random_int()`, or `getenv()` mid-calculation, which leaves the rule deterministic.
- Keep state on an injected instance, not in `static` properties, `static` locals, or singletons. Static state leaks between tests and, under queue workers and other long-running processes, between requests.
- Make classes `final` and members `private` where the project does, and add an interface only for an external boundary, a second implementation, or a fake a test needs. Prefer a collaborator to a trait or base class, which hides what the class depends on.
- Bind every value in SQL. Identifiers such as column names and sort direction cannot be bound, so map them through an allowlist (`match` or an enum) instead of interpolating request input.

## Tests

- Write tests in the suite's existing framework and style without converting it. On PHPUnit, check the installed version: attributes such as `#[DataProvider]` replace docblock annotations, which 11 deprecated and 12 removed.
- Use a data provider or Pest dataset with named cases for one rule over several inputs, instead of copied test methods or a loop inside one test that stops at the first failure.
- Build real objects for code the project owns and a hand-written fake for an owned interface. Mock only a boundary the test should not cross, and assert the result or state, since `expects($this->once())` alone proves wiring.
- Use `assertSame` or `toBe` for scalars. `assertEquals` and `toEqual` compare loosely, so a string where an integer was promised still passes.

## Laravel

This section applies only in Laravel projects; the framework's conventions and the project's existing patterns win over everything above.

- Persist only validated data: `$request->validated()` or `$request->safe()->only([...])`, never `$request->all()`. Derive owner, tenant, price, and role from trusted state, because `$fillable` limits columns, not who may set them.
- Authorise the specific model with a policy or gate, through whichever of `Gate::authorize()`, `can` middleware, or a form request's `authorize()` the project uses. Route model binding and an `exists` rule prove existence, not permission.
- A simple validated write can stay in the controller. Put a multi-step operation in the project's existing action or service home instead of introducing repositories, a DTO package, or a new layer it does not already use.
- Eager-load what the response will read, including relations touched by resources (`with()`, `withCount()`, `withExists()`), and use `exists()` for existence. Check whether the project enables `Model::preventLazyLoading()`, which turns a missed relation into an exception.
- Reach for collections, `Arr`, `Str`, casts, and query scopes before writing a helper, and keep a plain `foreach` when a pipeline would hide mutation or failure handling.
- Read settings with `config()`. Call `env()` only inside `config/` files, because it stops seeing `.env` values once configuration is cached.
- Wrap writes that must commit together in `DB::transaction()`, and dispatch jobs that read those rows after commit. Give jobs identifiers, not request objects, and make them safe to run twice, because retries happen.
- Test through the HTTP layer with factories and `Http::fake()`, `Queue::fake()`, `Mail::fake()`, or `Storage::fake()` instead of mocking facades or models. A queue fake proves dispatch only, so test the job's own outcome separately.

## Smells in generated PHP

| Smell | Write instead |
| --- | --- |
| `if (!empty($data['qty']))` where `0` is a valid value | `array_key_exists('qty', $data)` or `!== null`, matching the contract |
| `array $data` or `array $options` parameters read with `$data['x'] ?? null` | Typed parameters, or one small `readonly` class |
| A docblock on every method repeating its signature | No docblock; PHPDoc only for shapes and generics |
| `catch (\Exception $e) { return false; }`, or log and carry on | Let it propagate, or catch the specific type and rethrow with `previous` |
| `return ['success' => false, 'message' => ...]` from internal code | Return the value; throw on failure |
| `isset($x) && is_array($x) && count($x) > 0` on a parameter typed `array` | `$x !== []`: trust the declared type |
| Interface, service, repository, and DTO created for one operation | One class in the project's existing home |
| `Helper::doThing()` statics, `getInstance()`, `self::$cache` | An injected instance |
| `"ORDER BY $sort"`, `whereRaw("name = '$name'")` | Bound values and allowlisted identifiers |
| `array_filter($items)` to drop nulls, then treated as a list | `array_filter($items, fn ($v) => $v !== null)` and `array_values()`, since the bare form also drops `0` and `'0'` and keeps gaps in the keys |
