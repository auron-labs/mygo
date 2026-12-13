# Code Smells

Read when refactoring, reviewing your own diff on a larger change, or untangling code that is hard to follow. A smell is a prompt to look closer, not a verdict: confirm it costs a reader, caller, or test something before you change it. Each group pairs opposite failures, so curing one should not produce its neighbour. Smells particular to one language are in that language's guide under `languages/`.

## Code that should not exist

| Smell | How it shows up | Do instead |
| --- | --- | --- |
| Reinvented helper | A new utility repeats one in the project, standard library, or an installed package. | Search first, then call the existing one the way nearby code does. |
| Speculative generality | An interface, registry, option, or type parameter with one user and no current requirement. | Write the concrete version; generalise when a second real case arrives. |
| Pass-through wrapper | A function or class that forwards the same arguments to one target. | Call the target directly unless the wrapper owns policy or translation. |
| Dead code and leftovers | Unused functions, parameters, imports, commented-out blocks, debug output. | Delete them; version control keeps the history. |
| Uninvited compatibility | Old and new paths kept side by side, re-exports, `_v2`, `new`, or `enhanced` names. | Replace in place and update every caller in the same change. |
| Defensive noise | Null checks, fallbacks, or try/catch around values an internal contract already guarantees. | Validate once where data enters, then trust the invariant. |

## Hard to read

| Smell | How it shows up | Do instead |
| --- | --- | --- |
| Deep nesting | Conditions three or more levels deep, with the normal path at the bottom. | Return early on invalid cases and keep the normal path flat. |
| Mixed levels | One function interleaves business decisions with parsing, formatting, and I/O detail. | Extract the detail that is a concept of its own; keep the story inline. |
| Over-fragmentation | A simple flow split across one-use helpers the reader must jump between. | Inline helpers that neither hide detail nor get reused. |
| Vague or stale names | `data`, `handle`, `process`, `manager`, `utils`, or a name that no longer matches behaviour. | Name by domain meaning and rename when behaviour changes. |
| Magic values | Bare numbers or strings whose meaning lives elsewhere. | Use a named constant or enum where context does not make the meaning plain. |
| Narrating comments | Comments that restate the code or describe the edit and its history. | Remove them; keep only the reason the code cannot show. |

## Hard to change

| Smell | How it shows up | Do instead |
| --- | --- | --- |
| Boolean flag parameter | `render(item, true, false)`, or a flag that selects between two behaviours. | Write two named functions, or pass a named option when the body is truly shared. |
| Primitive obsession | Identifiers, money, units, and states passed as bare strings and numbers that are easy to swap. | Give values with rules or units a small type, or group arguments that travel together. |
| Duplicated decision | The same threshold, mapping, or validation rule written in several places. | Give the rule one owner; leave look-alike code apart when its rules differ. |
| Invalid states allowed | Several optional fields or flags whose combinations are mostly invalid. | Model the valid states explicitly, for example one status with per-state data. |
| Shotgun change | One small requirement edits many unrelated files. | Move things that change together next to each other. |
| Leaky interface | Callers must know call order, internal fields, or provider details to use a module. | Hide the detail behind one operation that does the whole job. |

## Hard to test

| Smell | How it shows up | Do instead |
| --- | --- | --- |
| Hidden dependency | A function reads the clock, randomness, environment, network, or filesystem internally. | Pass the value or collaborator in. |
| Global mutable state | Module-level variables or singletons changed at run time. | Pass state explicitly and create fresh instances. |
| Work at construction or import | Constructors or module load connect, read files, or start tasks. | Only assign there; do the work in an explicit call at startup. |
| Decision tangled with effect | Working out what to do is interleaved with doing it. | Compute a result, then apply it in a thin caller. |
| Test-only hooks | `resetForTesting`, widened visibility, or a branch on a test flag in production code. | Design so a fresh instance or injected collaborator is enough. |
| Unstable output | Unordered iteration, timestamps, or generated identifiers leak into results. | Sort, or inject the source, so the same input gives the same output. |

## Code that hides failures

| Smell | How it shows up | Do instead |
| --- | --- | --- |
| Swallowed error | An empty catch, a catch-all that logs and continues, or an ignored result. | Let it propagate, or handle it where recovery is real. |
| Failure dressed as a value | Returning null, an empty list, `false`, or a default when the operation failed. | Keep failure distinguishable from a valid empty result. |
| Silent fallback | A default or alternate path that masks bad input or configuration. | Fail with a message naming what was wrong. |
| Lost context | A new generic error replaces the original, or every layer logs the same failure. | Wrap once with operation context, keep the cause, report once. |
| Type escape hatch | Casts, catch-all types, or suppressed warnings used to quiet the checker. | Fix the type, or narrow with a real check at the boundary. |
| Faked completion | `TODO` bodies, hard-coded returns, or placeholder data presented as working. | Implement it, or say plainly that it is not done. |

## Refactoring safely

- Work in small behaviour-preserving steps and run the checks between them, so a failure points at the last step.
- Where coverage is missing, first pin the current behaviour with a test at the public boundary. Without it you cannot tell a refactor from a regression.
- Keep refactoring separate from behaviour change, in its own step or commit, so a regression has one suspect.
- Code you move or merge keeps its validation, error handling, and edge cases. When a signature or return value changes, find and check every caller.
- Stop at the requested scope. Mention other smells you noticed instead of fixing them.
