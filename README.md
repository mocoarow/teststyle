# teststyle

`teststyle` is a Go static analysis tool (linter) that reports tests that break test conventions.

## Usage

```bash
go install github.com/mocoarow/teststyle/cmd/teststyle@latest
teststyle ./...
teststyle -name.pattern='^Test[A-Z]' ./...
```

Run `teststyle -help` to see every flag.

## Development

Requires Go 1.26, [golangci-lint](https://golangci-lint.run/) v2 and [Task](https://taskfile.dev/).

```bash
task check  # fmt, lint and tests with coverage
task build  # build bin/teststyle
```

## License

[MIT](LICENSE)
