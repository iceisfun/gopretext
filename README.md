# gopretext

Go port of [pretext](https://github.com/chenglou/pretext) — fast text layout with Unicode-aware word breaking, CJK support, bidi metadata, and pluggable font measurement.

## Installation

```
go get github.com/iceisfun/gopretext
```

## Quick Start

```go
package main

import (
    "fmt"
    "github.com/iceisfun/gopretext"
)

func main() {
    engine := gopretext.NewEngine(gopretext.FakeMeasurer{})

    prepared := engine.Prepare("The quick brown fox jumps over the lazy dog.", "16px Inter")
    result := engine.Layout(prepared, 200, 19)
    fmt.Printf("Lines: %d, Height: %.0f\n", result.LineCount, result.Height)
}
```

## API Reference

### NewEngine

```go
func NewEngine(measurer TextMeasurer, opts ...EngineOption) *Engine
```

Creates a new layout engine. The `TextMeasurer` interface has one method:

```go
type TextMeasurer interface {
    MeasureText(text string, font string) float64
}
```

Options: `WithProfile(EngineProfile)`, `WithLocale(string)`.

### Prepare / PrepareWithSegments

```go
func (e *Engine) Prepare(text, font string, opts ...PrepareOptions) *PreparedText
func (e *Engine) PrepareWithSegments(text, font string, opts ...PrepareOptions) *PreparedTextWithSegments
```

Segments text, measures each segment, caches widths. Call once per text block. The result is width-independent — the same `PreparedText` can be laid out at any width.

`PrepareWithSegments` exposes the segment text array for custom rendering.

### Layout

```go
func (e *Engine) Layout(p *PreparedText, maxWidth, lineHeight float64) LayoutResult
```

Pure arithmetic on cached widths. No measurement calls. Returns `{LineCount, Height}`.

### LayoutWithLines

```go
func (e *Engine) LayoutWithLines(p *PreparedTextWithSegments, maxWidth, lineHeight float64) LayoutLinesResult
```

Returns per-line text, widths, and boundary cursors alongside the aggregate result.

### LayoutNextLine

```go
func (e *Engine) LayoutNextLine(p *PreparedTextWithSegments, start LayoutCursor, maxWidth float64) *LayoutLine
```

Single-line stepping for streaming or variable-width layout. Returns nil at end-of-text.

### WalkLineRanges

```go
func (e *Engine) WalkLineRanges(p *PreparedTextWithSegments, maxWidth float64, fn func(LayoutLineRange)) int
```

Walks line geometry without materializing text. Returns total line count.

### MeasureNaturalWidth

```go
func (e *Engine) MeasureNaturalWidth(p *PreparedTextWithSegments) float64
```

Returns the intrinsic width — the widest line without container-forced wraps.

### EngineProfile

```go
type EngineProfile struct {
    LineFitEpsilon                     float64
    CarryCJKAfterClosingQuote          bool
    PreferPrefixWidthsForBreakableRuns bool
    PreferEarlySoftHyphenBreak         bool
}
```

Configures browser-like line-fitting behavior. `DefaultEngineProfile()` returns tight epsilon (0.005), no quirks.

### FakeMeasurer

```go
type FakeMeasurer struct{}
```

Deterministic text measurer for testing. Replicates the TypeScript test suite's character width rules. Useful for downstream package tests.

## White-space Modes

```go
engine.Prepare(text, font, gopretext.PrepareOptions{WhiteSpace: gopretext.WhiteSpacePreWrap})
```

- `WhiteSpaceNormal` (default) — CSS `white-space: normal` behavior
- `WhiteSpacePreWrap` — preserves spaces, tabs, and hard breaks

## Architecture

Two-phase design:

1. **Prepare** (expensive, once) — segments text via word boundaries, measures each segment, caches widths, computes grapheme breakpoints for overflow-wrap
2. **Layout** (cheap, on resize) — pure arithmetic on cached widths, no measurement calls

The `Engine` struct holds the measurer, profile, and caches. Use `WithConcurrency()` to enable goroutine-safe `Prepare` calls.

## FitText

Find the largest font size that fits text in a box:

```go
result := engine.FitText("PRICE TAG", gopretext.FitConstraints{
    MaxWidth:  300,
    MaxHeight: 80,
    MaxLines:  1,
    Font:      func(s float64) string { return fmt.Sprintf("%.1fpx bold Helvetica", s) },
})
// result.FontSize, result.Prepared ready to render
```

## Lua Bindings

The `luapretext` subpackage provides Lua bindings via [golua](https://github.com/iceisfun/golua):

```go
import "github.com/iceisfun/gopretext/luapretext"

luapretext.Open(v) // registers "pretext" global
```

```lua
local engine = pretext.new_fake()
local p = engine:prepare_with_segments("hello world", "16px Inter")
local r = engine:layout_with_lines(p, 200, 19)
for _, line in ipairs(r.lines) do print(line.text) end
```

See [luapretext/README.md](luapretext/README.md) for the full Lua API reference.

## Dependencies

- [github.com/rivo/uniseg](https://github.com/rivo/uniseg) — Unicode word and grapheme segmentation
- [github.com/iceisfun/golua](https://github.com/iceisfun/golua) — Lua bindings (optional, via luapretext subpackage)

## License

MIT
