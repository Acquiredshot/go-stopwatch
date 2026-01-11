# Go Stopwatch (Terminal)

A simple terminal stopwatch with start/stop/lap/reset commands to practice time handling and clean struct design.

## Run

```bash
cd stopwatch
go mod init stopwatch
go run .
```
Then type commands: `start`, `lap`, `stop`, `reset`, `status`, `quit`.

## Test

```bash
cd stopwatch
go test ./...
```

## Design

- `Stopwatch` encapsulates timing state and exposes `Start()`, `Stop()`, `Reset()`, `Lap()`, `Elapsed()`.
- `SetNow(func() time.Time)` lets tests control time deterministically.
- `FormatDuration(time.Duration)` prints `mm:ss.mmm`.

## License

This project is licensed under the MIT License. See [LICENSE](LICENSE).

See [NOTICE](NOTICE) for information about dependencies and licensing.

## CI

This repository runs a license audit on every push and PR via GitHub Actions. See [/.github/workflows/license-check.yml](.github/workflows/license-check.yml).
