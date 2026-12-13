# TypeScript and JavaScript

Read when writing or changing TypeScript or JavaScript. These are defaults for when the project has no convention of its own; the project's established style, lint rules, `tsconfig.json`, and runtime targets win. Language-neutral rules are in [Coding Practices](../../SKILL.md).

## First look

- `package.json`: `dependencies` and `scripts` name the framework, test runner, schema library, and how checks run. The lockfile names the package manager, and `"type"` says whether `.js` files are ESM or CommonJS.
- `tsconfig.json`: `strict` and extra flags such as `noUncheckedIndexedAccess`, `exactOptionalPropertyTypes`, and `verbatimModuleSyntax`; `target` and `lib` decide which built-ins type-check; `module` and `moduleResolution` decide how import specifiers are written.
- The runtime: `engines`, a Node version file, or the browser target decides which built-ins exist when the code runs.
- The lint and format config, then one neighbouring module and its test, for naming, export style, error handling, and file placement. Match them.

## Use what the platform already has

The runtime decides what exists and `lib` decides what type-checks, so confirm both; for code that ships to browsers, check the build target instead of the Node column. If `tsc` rejects a built-in the runtime has, `lib` is behind: raise it or avoid the feature, do not cast around it.

| Instead of hand-writing or importing | Use | Available from |
| --- | --- | --- |
| `JSON.parse(JSON.stringify(x))`, deep-clone helpers | `structuredClone(x)` | Node 18 |
| `arr[arr.length - 1]`, reverse-then-find | `at(-1)`, `findLast`, `findLastIndex` | Node 18; `lib` ES2022 for `at`, ES2023 for `findLast` |
| `[...arr].sort()` and other copy-then-mutate code | `toSorted`, `toReversed`, `toSpliced`, `with` | Node 20; `lib` ES2023 |
| `reduce` into buckets, `groupBy` helpers | `Object.groupBy`, `Map.groupBy` | Node 22; `lib` ES2024 |
| Set arithmetic with `filter` and `has`; arrays built only to `map` an iterator | `union`, `intersection`, `difference`, `isSubsetOf`; iterator helpers | Node 22; `lib` ES2025 |
| A deferred with an outer `let resolve`; loops that collect an async iterator | `Promise.withResolvers()`, `Array.fromAsync()` | Node 22; `lib` ES2024, ESNext for `fromAsync` |
| HTTP client packages for plain requests, UUID packages for v4, timer-based timeout wrappers | global `fetch`, `crypto.randomUUID()`, `AbortSignal.timeout(ms)` | Node 18 |
| Concatenated query strings, regex URL parsing; hand-formatted dates, numbers, currency, plurals, lists | `URL`, `URLSearchParams`; `Intl.DateTimeFormat`, `NumberFormat`, `RelativeTimeFormat`, `PluralRules`, `ListFormat` | Every maintained runtime |
| `argv` loops, `dotenv` for plain loading, `fileURLToPath(import.meta.url)` | `util.parseArgs`, `--env-file`, `import.meta.dirname` | Node 20 |

## Types that tell the truth

- Treat `any`, `as`, non-null `!`, and `@ts-ignore` as unchecked claims, not fixes. Narrow with `typeof`, `in`, `instanceof`, or a discriminant, or correct the declaration that is wrong; where a suppression is unavoidable, use `@ts-expect-error` with a reason, because it fails once the error is gone.
- Type data from outside the program as `unknown` and parse it once where it enters, with the schema library the project already uses. `JSON.parse` and `response.json()` return `any`, so `const user: User = await res.json()` compiles and checks nothing; derive the type from the schema (`z.infer<typeof UserSchema>` or the library's equivalent) so shape and validation cannot drift.
- Annotate the parameters and return type of exported functions and let locals infer. An explicit return type reports a mistake at the function instead of at every caller, while `const count: number = items.length` only adds noise.
- Derive a type from whatever owns the shape instead of writing a second copy: `typeof config`, `ReturnType<typeof createStore>`, `User["id"]`, `Pick`, `Omit`, `Partial`. Copies drift without an error.
- Work with the project's strictness, not around it. Under `noUncheckedIndexedAccess`, `items[0]` and `record[key]` are `T | undefined`: handle the miss or iterate with `for...of` rather than adding `!`, and do not loosen `tsconfig.json` to make an error disappear.

## Modelling data

- Model states that exclude each other as a discriminated union on one literal field, and end the `switch` with a `never` check so a new variant fails to compile wherever it must be handled. A bag of flags and optional fields allows impossible combinations and pushes `?.` and `!` onto every reader.

```ts
// not: { isLoading: boolean; data?: T; error?: Error }
type Load<T> =
  | { status: "loading" }
  | { status: "ready"; data: T }
  | { status: "failed"; error: Error };

function label(state: Load<User>): string {
  switch (state.status) {
    case "loading": return "Loading";
    case "ready": return state.data.name;
    case "failed": return state.error.message;
    default: throw new Error(`Unhandled: ${JSON.stringify(state satisfies never)}`);
  }
}
```

- Use a string literal union, or an `as const` object with `type Status = (typeof Status)[keyof typeof Status]` when the values are needed at run time, rather than `enum`. Enums and constructor parameter properties emit runtime code, so Node's type stripping and `erasableSyntaxOnly` reject them; keep enums where the project already uses them.
- Check a constant against a type with `satisfies`: `{ ... } satisfies Record<string, Route>` validates every entry and keeps the literal keys, where an annotation widens them and `as` skips the check.
- Take `readonly T[]` or `Readonly<T>` for inputs you only read, and update by copying (`{ ...user, name }`, `toSorted`, `with`). `sort`, `reverse`, and `splice` change the caller's array in place, which is a bug when that array is component state or a shared constant.
- Add a type parameter only when it links two positions, such as an argument to the return type. `function get<T>(key: string): T` is a cast the caller cannot see; return `unknown` or accept a parser, and prefer a plain union or overload to conditional-type machinery.

## Async and errors

- Await, return, or deliberately hand off every promise. A floating promise loses its rejection and its ordering; `array.forEach(async ...)` and an `async` callback passed where a `void` function is expected both float.
- Start independent work together with `Promise.all`, or `Promise.allSettled` when one failure should not discard the other results. Keep `await` inside a loop only when each step depends on the last or the target needs rate limiting.
- Catch only where the code can recover, translate, or report. The caught value is `unknown`: narrow with `instanceof Error`, and when rethrowing use `new Error("Loading invoice failed", { cause: error })` so the original stack survives.
- Log the error object with its identifiers through the project's logger, as in `logger.error("Loading invoice failed", { invoiceId, error })`, wherever a `catch` does not rethrow. `error.message` and `` `${error}` `` drop the stack and `cause`, `JSON.stringify(error)` is `{}`, and a toast or a 500 with no log leaves nothing to diagnose.
- Throw `Error` instances, with a subclass only when callers branch on the kind. Return a result union such as `{ ok: true; value } | { ok: false; error }` for expected failures only where the project already does, because mixing the two makes callers handle each failure twice.
- Take an `AbortSignal` for cancellable work and pass it on to `fetch`, timers, and listeners, with `AbortSignal.timeout(ms)` and `AbortSignal.any([...])` for deadlines. `Promise.race` against a timer returns early but leaves the request running.

## Modules and structure

- Write imports the way the package already does. `moduleResolution` decides whether relative specifiers carry an extension (`./user.js` in ESM under `nodenext`, none under `bundler`); use `import type` for type-only imports, which `verbatimModuleSyntax` requires, and the `node:` prefix for Node built-ins.
- Prefer named exports, because one name per symbol keeps search, rename, and auto-import reliable. Use a default export only where a framework requires one.
- Import from the file that owns the symbol, or from a feature's deliberate `index.ts`. Do not add barrels that re-export a folder: they hide ownership and are the usual source of import cycles.
- Keep the top level of a module free of side effects: no connecting, listening, or scattered `process.env` reads on import. Read and validate the environment once in a config module and pass values in, so any module can be imported in a test without mocks.

## Tests

- Use the runner and helpers already in `scripts` and `devDependencies` (`vitest`, `jest`, `bun test`, `node:test`), and copy import style and file placement from a neighbouring test. Do not add a second runner or mix `jest.fn` into a Vitest suite.
- Test through the exported API. Build fixtures with a small typed factory such as `makeUser(overrides: Partial<User> = {})` instead of `as any` objects, so a changed type breaks the fixture rather than passing a stale shape.
- Substitute at the boundary: pass `fetch`, the clock, or a client in as a parameter, or intercept HTTP with the network mock the project already uses. `vi.mock` and `jest.mock` on your own modules are hoisted, tie the test to import paths, and mostly prove that mocks were called.
- Control time with the runner's fake timers rather than real sleeps, and restore them afterwards. Await every async assertion: `expect(promise).rejects.toThrow()` without `await` can settle after the test has already passed.

## React

Applies only in React projects; the project's framework and React version come first.

- Compute what can be computed during render. A value derived from props or state is a `const` in the component body; copying it into `useState` and syncing with `useEffect` renders once with a stale value. Reset state when identity changes with `key`.
- Use `useEffect` only to synchronise with something outside React (a subscription, timer, DOM API, or third-party widget), return its cleanup, and list honest dependencies. Logic caused by a user action belongs in the event handler.
- Fetch through the data layer the project already has, such as TanStack Query, SWR, router loaders, or Server Components. A hand-written `useEffect` plus `useState` fetch has no caching, deduplication, or race handling.
- Leave out `useMemo`, `useCallback`, and `memo` until a measured cost or a referential-identity requirement calls for them. Where React Compiler is enabled (`babel-plugin-react-compiler` in the build), skip manual memoisation.
- Give list items a stable `key` from the data. Index keys suit only lists that never reorder, insert, or delete, and ids generated during render remount every item.
- Keep state in the lowest component that needs it, and pass elements as `children` before reaching for context to avoid prop drilling. Reuse the project's components, design system, and form library before writing new ones.
- Render native interactive elements (`button`, `a`, `label` with `input`) rather than a `div` with `onClick`, and type wrappers as `React.ComponentProps<"button">` plus their own props so native attributes pass through. Test with Testing Library through `getByRole`, `getByLabelText`, and `userEvent`, which only find accessible markup.

## Smells in generated TypeScript

| Smell | Write instead |
| --- | --- |
| `JSON.parse(text) as Config`, `const user: User = await res.json()` | Parse `unknown` with the project's schema and use the inferred type |
| Every field optional, then `a?.b?.c` on values the types say exist | Required fields by default; `?.` only where absence is a real state, so a broken invariant fails where it breaks |
| `port \|\| 3000`, `if (count)` where `0`, `""`, or `false` is valid | `port ?? 3000`, `count !== undefined` |
| `items.forEach(async (item) => { await save(item); })` | `for (const item of items) await save(item);` or `await Promise.all(items.map((item) => save(item)))` |
| `new Promise(async (resolve) => ...)`, or `new Promise` around an existing promise | Return the promise from an `async` function; `Promise.withResolvers()` or `promisify` for callback APIs |
| `catch (error) { console.error(error); return null; }` | Let it propagate, or rethrow with `{ cause: error }`; a failure must not look like an empty result |
| Reading a `fetch` body without checking `response.ok` | Throw on `!response.ok` first; `fetch` rejects only on network failure |
| `class UserService` with only static methods, `export default new Client()` | Exported functions that take collaborators as parameters; a module is already a single instance |
