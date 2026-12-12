# rlimit-bucket

Token bucket rate limiter for webhook payload streams. The CLI reads one JSON payload per line, uses the `source` field as the bucket key, and prints a JSON report with rejected counts.

## Quick start

go run . --rate 5 --burst 10 < events.ndjson

Sample input:

{"id":"evt_1","source":"stripe"}
{"id":"evt_2","source":"stripe"}
{"id":"evt_3","source":"github"}

Sample output:

allow stripe
allow stripe
allow github
{
  "accepted": 3,
  "rejected": 0,
  "rejected_by_key": {}
}

## Flags

| Flag | Default | Description |
| --- | --- | --- |
| --rate | 5 | Tokens added per second for each key. |
| --burst | 10 | Maximum tokens a key can hold. |
| --url | empty | Optional webhook URL that receives the final JSON report. |

Exit codes:

- 0: input processed and report written.
- 1: input, output, or webhook delivery failed.
- 2: invalid flags or non-positive rate/burst.

## Payload format

- JSON lines with a `source` field use that value as the bucket key.
- Plain text lines use the whole trimmed line as the key.
- Empty lines are skipped.
- Rejected events do not consume tokens.

## Behavior notes

- Each key starts with a full bucket.
- Buckets refill at `--rate` tokens per second up to `--burst`.
- The final report is always written to stdout.
- `--url` posts the same report as JSON with a five second timeout.
- The webhook sender does not retry failed deliveries.

## Tests

go test ./...

Run a single test:

go test -run TestRunReportsRejectedByKey ./...

## Limitations

- State is held in memory for one process run.
- The limiter does not persist buckets between restarts.
- The webhook sender accepts any 2xx response.
