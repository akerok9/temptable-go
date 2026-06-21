# temptable-go

`temptable-go` prints a Celsius-to-Fahrenheit table for a range of integer temperatures. It is a small Go CLI with no dependencies, intended as a readable starting point for learning flag parsing, table formatting, and input validation.

## Quick start

```sh
go run . --from 0 --to 100 --step 10
```

```text
Celsius  Fahrenheit
-------  ----------
0        32.0
10       50.0
...
100      212.0
```

Install from source if you want the binary on your PATH:

```sh
go install github.com/akerok9/temptable-go@latest
```

## How it works

The program parses three integer flags, builds the row list, and writes a tab-aligned table. Conversion uses the standard formula `F = C * 9/5 + 32`; output values are rounded to one decimal place. The table includes both endpoints when the range divides evenly by the step.

## Options

| Flag | Default | Meaning |
| --- | --- | --- |
| `--from` | `0` | First Celsius value in the table. |
| `--to` | `100` | Last Celsius value in the table. |
| `--step` | `10` | Positive increment between rows. |

The command exits with status `2` for invalid flags or ranges and status `0` on success. A table is capped at 10,000 rows to keep accidental huge ranges from filling the terminal.

## Examples

A short winter range:

```sh
go run . --from -10 --to 10 --step 5
```

```text
Celsius  Fahrenheit
-------  ----------
-10      14.0
-5       23.0
0        32.0
5        41.0
10       50.0
```

A single reading can be requested by setting `--from` and `--to` to the same value:

```sh
go run . --from 37 --to 37
```

## Development and tests

The project uses only the Go standard library. Run the test suite with:

```sh
go test ./...
```

Tests cover conversion values, range validation, table output, and the CLI exit codes. Formatting is checked with `gofmt`; static checks use `go vet`.

## Limitations

Only integer Celsius bounds and steps are supported. The table is printed to standard output; redirect it to a file when you need to keep a copy.
