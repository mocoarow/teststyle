# teststyle

[![Test](https://img.shields.io/github/actions/workflow/status/mocoarow/teststyle/test.yml?branch=main&event=push&logo=github&label=test)](https://github.com/mocoarow/teststyle/actions/workflows/test.yml)
[![Codecov](https://img.shields.io/codecov/c/github/mocoarow/teststyle?logo=codecov)](https://codecov.io/gh/mocoarow/teststyle)
[![Go Reference](https://pkg.go.dev/badge/github.com/mocoarow/teststyle.svg)](https://pkg.go.dev/github.com/mocoarow/teststyle)
[![Go Version](https://img.shields.io/github/go-mod/go-version/mocoarow/teststyle?logo=go)](go.mod)
[![License](https://img.shields.io/github/license/mocoarow/teststyle)](LICENSE)

`teststyle` is a Go static analysis tool (linter) that reports tests that break test conventions.

## Usage

```bash
go install github.com/mocoarow/teststyle/cmd/teststyle@latest
teststyle ./...
teststyle -name.pattern='^Test[A-Z]' ./...
```

Run `teststyle -help` to see every flag.

## Rules

Each rule is switched with `-<key>.enabled`. Only `dupcase` is disabled by default.

| key | reports |
| --- | --- |
| `name` | test names that do not match `-name.pattern` |
| `gwt` | tests without `given`, `when` and `then` comments in this order (`-gwt.pattern`) |
| `wanterr` | table fields matching `-wanterr.pattern` that are `bool`, or `error` with both nil and non-nil rows |
| `nobranch` | `if`, `for`, `switch` and `select` in tests, except the loop over a table that calls `t.Run` |
| `errorassert` | `assert.Error` and `assert.Errorf` |
| `dupcase` | tests in the same file whose bodies differ only in the values of number, string and rune literals of the same kind |

## Development

Requires Go 1.26, [golangci-lint](https://golangci-lint.run/) v2 and [Task](https://taskfile.dev/).

```bash
task check  # fmt, lint and tests with coverage
task build  # build bin/teststyle
```

## License

[MIT](LICENSE)
