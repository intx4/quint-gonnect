# Examples

Each directory is one example. Most have a Quint spec, a Go implementation and a gonnect test. The exceptions are:

- `branches` and `turnstile` declare their small implementation in the test file.
- `twospecs` has no implementation. Its two drivers keep the state themselves.
- `bankbyhand` has only a test. It uses the spec and the implementation of `bank`.

| Example | What it shows | Needs |
|---|---|---|
| [`mongolock`](mongolock) | A lease lock on MongoDB with a real bug, and the saved trace that catches it | quint, Docker |
| [`dnsplan`](dnsplan) | A missing fencing check, caught by a saved trace | quint |
| [`bank`](bank) | Mutation testing of a gonnect test with gremlins | quint |
| [`bankbyhand`](bankbyhand) | The spec of `bank` without generated code, as a fallback | quint |
| [`branches`](branches) | State in imported modules | quint |
| [`counter`](counter) | Traces from `quint test` instead of `quint run` | quint |
| [`jobqueue`](jobqueue) | Every Quint type that the generator supports | quint |
| [`turnstile`](turnstile) | A state variable left out with `-skip` | quint |
| [`twospecs`](twospecs) | Two specs in one test package | quint |

Run one with `go test ./examples/<name>/` from the root of the repository. `mongolock` is a module of its own: run `go test ./...` inside `examples/mongolock`.

## When you add an example

1. Create `examples/<name>/` with the spec, the implementation and a test. Put the `//go:generate` line in the test file, as the other examples do.
2. Run `go generate ./examples/<name>/` and commit the generated `<spec>mbttest/` directory.
3. Run `go test -count=1 ./examples/<name>/`. The run must leave no new file in the repository. If the example shows a bug on purpose, commit the failing trace and make the test expect the failure, as `dnsplan` and `mongolock` do. Otherwise a passing example saves nothing.
4. Run `./scripts/lint.sh`.
5. Add the example to the table above and to the list in the [README](../README.md#documentation).
6. Commit, then run `./scripts/check-generated.sh` on the clean working tree. It regenerates every `*_gonnect.go` file and fails if one differs from the committed copy. CI runs this script too.

If the example needs a package outside the standard library, give it a `go.mod` of its own with a `replace` line, as `mongolock` has. The root module has no dependencies, and an example must not add one. For such an example, also:

- add its `go generate` line to `scripts/check-generated.sh`,
- add its directory to the loop in `scripts/lint.sh`,
- add a step for its tests to the `test` job in `.github/workflows/ci.yml`, as `mongolock` has.

No `./...` from the root reaches a module of its own, so without these three entries nothing checks it.

## When you change the generator

Run `go generate ./...` in the root and in `examples/mongolock`, commit the changed `*_gonnect.go` files with the change, and run `./scripts/check-generated.sh`.
