# Benchmark Example

Standalone benchmark suite for the gopretext library. Measures the core API
surface across a 500-text corpus built from 10 representative texts (Latin,
Arabic, CJK, Japanese, Korean, Hindi, emoji, technical/URL, mixed script).

## Running

```bash
go run ./examples/benchmark
```

## What it measures

| Benchmark | Description |
|---|---|
| **Prepare** | Cold sequential preparation of 500 texts |
| **Layout** | Hot-path line count + height for 500 texts at 5 widths |
| **PrepareWithSegments** | Rich preparation exposing segment arrays |
| **LayoutWithLines** | Line materialization (text + width per line) |
| **LayoutNextLine** | Streaming line-by-line iteration |
| **PrepareAll concurrent** | Goroutine-pooled preparation with speedup vs sequential |

Each benchmark runs 3 warm-up iterations followed by 7 measured iterations and
reports the median elapsed time.
