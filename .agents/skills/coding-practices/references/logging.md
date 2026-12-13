# Logging and Diagnostics

Read when writing or changing code that can fail at run time (I/O, external calls, parsing, jobs, startup, anything that catches an error), and whenever asked to add or improve logging. The test for all of it: this fails on a machine you cannot see, and the logs are all anyone has. Can they tell which step failed, on what input, and why, without adding a line and running it again?

## Where a log is owed

| Place | Record |
| --- | --- |
| Wherever an error stops travelling: a `catch` that does not rethrow, a fallback or default, a retry, an error turned into a status code, exit code, toast, or `false` | The operation, the identifiers, and the error object with its cause and stack. Error level, or warning when the code recovered. |
| A failed external call: HTTP, database, queue, subprocess, filesystem | The target (host and path, command, file), the status or exit code, a bounded excerpt of the response body or stderr, and the duration. |
| Background work with no caller: goroutines, tasks, promises, queued jobs, listeners, scheduled runs | The failure, logged in the task or its supervisor, because nothing upstream will report it. |
| An entry point: request, job, command, webhook | Start and outcome with the request or job identifier, the key parameters, and the duration, unless the framework already does. |
| A decision that silently changes what happens: an item skipped, nothing matched, a fallback taken, a feature off, an early return on a precondition | The decision and the value that drove it, at info or debug level. A run that "did nothing" with empty logs is the commonest dead end. |
| Start-up | The resolved settings that change behaviour (environment, endpoints, enabled features) with secrets redacted. A missing or invalid setting fails naming the key. |
| A state change someone may need to trace: a record created or deleted, a payment, a permission change, an outbound side effect | What changed, which identifier, and who caused it, at info level. |

## What a useful entry contains

- A fixed message naming the operation in the domain's words, such as "syncing invoice", with the values as structured fields where the logger supports them, so entries can be searched and grouped.
- The identifiers needed to find the record and the run: ids, keys, paths, and the request, job, or correlation identifier the project already propagates.
- The input that distinguishes this failure: the value that failed validation, the row number, the URL, the size. Bounded and redacted.
- The error itself, not only its message. Pass the error object so the type, stack, and cause chain survive; the message alone is often empty or generic.
- Expected against actual where a check failed: "expected 3 line items, got 0".
- A level that says who must act: error when the operation failed, warning when it recovered or degraded, info for lifecycle and state changes, debug for diagnostic detail.

## Log once, and make sure of the once

- Add context as an error travels up (the operation and resource at each layer) and log it where it stops. Wrapping costs no extra lines and makes the single entry tell the whole path.
- Before relying on a caller to report an error you propagate, open that caller and confirm it logs the error object. If the boundary only returns a generic message, the detail is lost there, and that is where the log belongs.
- Whoever turns an error into something else owns the entry. A handler that answers 500, a component that shows "Something went wrong", a loop that skips the bad item, and a function that returns a default have each ended the chain.
- The message for the user and the entry in the log are different things. The user gets something safe and actionable; the log keeps the full detail. Do not shrink the log to match the message.
- Use the project's logger, field names, levels, and correlation mechanism, and send the exception to its error tracker where it has one. Do not add `print` or `console.log` beside an existing logger, or bring in a second logging library.

## Noise to leave out

| Noise | Do instead |
| --- | --- |
| "Entering X", "exiting X", "done", "here" | Log the outcome with its counts, identifiers, and duration. |
| The same failure logged at every layer it passes through | Wrap with context and log once where it stops. |
| An info line per item in a large loop | Debug per item, each failure logged with its item, and one summary: processed, skipped, failed. |
| "Failed to process request", "An error occurred", or the error's message with nothing else | The operation, the identifiers, and the error object. |
| Whole payloads, tokens, passwords, personal data | Named fields, redacted and truncated. |
| "Saved user" written before the save returns | Log after the operation, with its result. |

## Check it

- For each operation in the change that can fail, picture the failure and read what would be logged. Where it is cheap to trigger (a wrong path, a bad URL, invalid input), trigger it and read the real output.
- When asked to add logging to existing code, walk one flow from entry point to result and apply the first table at each step. Lines sprinkled at the top of functions miss the failure paths, which is where they are needed.
- If an answer to "which step, on what input, why" is missing from the output, the logging is not finished.
