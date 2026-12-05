# darkwave

A lightweight, concurrent URL health monitor for the terminal. Point it at a list of endpoints and it probes them on a fixed interval using a pool of workers, then prints a live table of uptime and latency stats. Written in Go with zero external dependencies.

```
URL                        HEALTHY   STATUS   CHECKS   UPTIME   AVG LATENCY
https://example.com        true      200      12       100.0%   84ms
https://api.example.com    false     503      12       58.3%    231ms
```

## Features

- **Concurrent probing** with a configurable worker pool
- **Live stats table** refreshed every interval: health, last HTTP status, total checks, uptime %, and average latency
- **Flexible input**: pass URLs as arguments, load them from a file, or both
- **Input validation**: only `http`/`https` URLs with a host are accepted, and duplicates are dropped
- **No pile-ups**: a new round of probes is only queued once the previous round has been picked up, so a slow target can't build an unbounded backlog
- **Graceful shutdown**: `Ctrl+C` or `SIGTERM` stops the scheduler cleanly and prints a final snapshot
- **Standard library only**, no third-party modules

## Quick start

Requires Go (see `go.mod` for the version). Check yours with `go version`.

**1. Clone the repo**

```bash
git clone https://github.com/Mayankkaira/darkwave.git
cd darkwave
```

**2. Run it without building**

Check URLs straight from the command line:

```bash
go run ./cmd/darkwave https://example.com https://golang.org
```

Or check URLs from a text file (one URL per line):

```bash
go run ./cmd/darkwave -file urls.txt
```

You can use both together, and add flags before the URLs:

```bash
go run ./cmd/darkwave -interval 10s -timeout 2s -workers 8 -file urls.txt https://example.com
```

**3. Or build a binary and run that**

```bash
go build -o darkwave ./cmd/darkwave

./darkwave https://example.com https://golang.org
./darkwave -file urls.txt
```

On Windows the binary is `darkwave.exe`, so build with `go build -o darkwave.exe ./cmd/darkwave` and run `.\darkwave.exe -file urls.txt`.

**4. Stop it**

Press `Ctrl+C`. It shuts down cleanly and prints a final summary table.

## Installation

Prefer a global command? Install it once and run `darkwave` from anywhere:

```bash
go install github.com/Mayankkaira/darkwave/cmd/darkwave@latest
darkwave -file urls.txt
```

Make sure `$(go env GOPATH)/bin` is on your `PATH`.

## Usage

```bash
darkwave [-interval 5s] [-timeout 3s] [-workers 4] [-file path] <url1> [url2...]
```

### Flags

| Flag        | Default | Description                    |
| ----------- | ------- | ------------------------------ |
| `-interval` | `5s`    | How often to probe the URLs    |
| `-timeout`  | `3s`    | Per-request HTTP timeout       |
| `-workers`  | `4`     | Number of concurrent workers   |
| `-file`     | none    | Path to a file containing URLs |

At least one URL is required, either as an argument or via `-file`. A worker count of zero or less falls back to 1.

### Examples

Monitor two URLs every 10 seconds:

```bash
darkwave -interval 10s https://example.com https://golang.org
```

Load URLs from a file:

```bash
darkwave -file urls.txt
```

Combine both, with a tighter timeout and more workers:

```bash
darkwave -file urls.txt -timeout 2s -workers 8 https://example.com
```

### URL file format

One URL per line. Blank lines and lines starting with `#` are ignored.

```text
# production
https://example.com
https://api.example.com/health

# staging
https://staging.example.com
```

A sample is included in [`urls.txt`](urls.txt).

## What counts as healthy

Each probe sends a `GET` request with the user agent `darkwave/1.0`. A check is **healthy** if the request completes within the timeout and the final response status is `2xx`. Anything else is a failure:

- network errors, DNS failures, and timeouts (status shows as `0`)
- any non-`2xx` final status, such as `404` or `503`

Latency is measured from sending the request until the response headers arrive. The response body is drained (up to 1 MiB) so connections can be reused, but that time isn't counted. Failed checks still contribute to average latency.

## Output

Every interval, darkwave prints a table sorted by URL:

| Column        | Meaning                                             |
| ------------- | --------------------------------------------------- |
| `URL`         | The monitored endpoint                              |
| `HEALTHY`     | Whether the most recent probe succeeded             |
| `STATUS`      | Last HTTP status code received (`0` on no response) |
| `CHECKS`      | Total probes completed for this URL                 |
| `UPTIME`      | Successful checks as a percentage of all checks     |
| `AVG LATENCY` | Mean response time across all checks                |

A URL appears in the table once its first check completes. On shutdown darkwave prints one last snapshot so you keep the final numbers. Probes interrupted by shutdown are discarded rather than counted as failures.

## Project structure

```
darkwave/
├── cmd/darkwave/     # CLI entry point: flags, URL loading/validation, output
├── internal/
│   ├── probe/        # HTTP client and Result type for a single check
│   ├── scheduler/    # Worker pool that dispatches probes on an interval
│   └── stats/        # Thread-safe per-URL stats store
├── urls.txt          # Example URL list
└── go.mod
```

## How it works

1. `main` parses flags, loads URLs from arguments and/or `-file`, then validates and de-duplicates them. Any invalid URL aborts startup with an error.
2. The scheduler starts `-workers` goroutines reading from a buffered job channel. It dispatches every URL immediately, then again on each `-interval` tick, skipping a tick if the previous batch hasn't been fully picked up yet.
3. Workers call `probe.Client.Check` and record each `Result` in the stats store.
4. The store keeps per-URL counters (checks, successes, failures, total latency, last status, last error) behind a `sync.RWMutex`.
5. A separate ticker in `main` takes a copy of the store via `Snapshot()` and prints the table, so printing never blocks probing.
6. On `SIGINT`/`SIGTERM`, the context is cancelled, the job channel is closed, workers finish, and a final snapshot is printed.

## License

Add a license of your choice (MIT is a common pick for projects like this).
