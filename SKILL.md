# GoPretext -- Project Skill Reference

## Overview

Go port of the pretext TypeScript text layout library. Fast text layout with Unicode-aware word breaking, CJK support, bidi metadata, and pluggable font measurement.

Module: `github.com/iceisfun/gopretext`

## Architecture

Two-phase design: expensive `Prepare` once (segmentation + measurement), cheap `Layout` on every resize (pure arithmetic). The `Engine` struct holds the measurer, profile, and caches.

**Core modules:**
- `layout.go` — public API surface: Prepare, Layout, LayoutWithLines, LayoutNextLine, WalkLineRanges, MeasureNaturalWidth
- `analysis.go` — text segmentation, Unicode preprocessing, kinsoku rules, punctuation merging, URL/numeric run detection
- `linebreak.go` — pure arithmetic line-breaking engine with simple + rich dual paths
- `measurement.go` — TextMeasurer interface, EngineProfile, Engine struct, metric caching
- `bidi.go` — simplified UAX#9 bidi metadata for custom rendering
- `inlineflow.go` — experimental mixed inline runs with atomic pills

**Supporting files:**
- `types.go` — all type definitions (SegmentBreakKind, LayoutCursor, PreparedText, etc.)
- `unicode_helpers.go` — IsCJK rune classification
- `measure_fake.go` — FakeMeasurer for testing (exported for downstream use)

## Key Types

- `Engine` — entry point; create with `NewEngine(measurer, opts...)`
- `TextMeasurer` — interface: `MeasureText(text, font string) float64`
- `PreparedText` — opaque handle from Prepare; pass to Layout
- `PreparedTextWithSegments` — rich variant exposing `Segments []string`
- `LayoutCursor` — `{SegmentIndex, GraphemeIndex}` position in prepared text
- `LayoutResult` — `{LineCount, Height}`
- `LayoutLine` — `{Text, Width, Start, End}`
- `LayoutLineRange` — `{Width, Start, End}` without text materialization
- `EngineProfile` — browser-like line-fitting configuration
- `PrepareOptions` — `{WhiteSpace}` for normal or pre-wrap mode

## Public API

```go
func NewEngine(measurer TextMeasurer, opts ...EngineOption) *Engine
func (e *Engine) Prepare(text, font string, opts ...PrepareOptions) *PreparedText
func (e *Engine) PrepareWithSegments(text, font string, opts ...PrepareOptions) *PreparedTextWithSegments
func (e *Engine) Layout(p *PreparedText, maxWidth, lineHeight float64) LayoutResult
func (e *Engine) LayoutWithLines(p *PreparedTextWithSegments, maxWidth, lineHeight float64) LayoutLinesResult
func (e *Engine) LayoutNextLine(p *PreparedTextWithSegments, start LayoutCursor, maxWidth float64) *LayoutLine
func (e *Engine) WalkLineRanges(p *PreparedTextWithSegments, maxWidth float64, fn func(LayoutLineRange)) int
func (e *Engine) MeasureNaturalWidth(p *PreparedTextWithSegments) float64
func (e *Engine) ClearCache()
func (e *Engine) SetLocale(locale string)
```

## Testing

- `FakeMeasurer` replicates the TS test suite's character width rules exactly
- 74+ tests ported from the TypeScript suite covering analysis, layout, and inline flow
- Run: `go test ./...`

## Dependencies

- `github.com/rivo/uniseg` — word/grapheme segmentation (UAX#29)

## Important Patterns

- `Engine` is not goroutine-safe; create separate engines for concurrent use
- `PreparedText` is opaque; use `PreparedTextWithSegments` for segment access
- Layout is pure arithmetic on cached widths — no measurement calls
- `EngineProfile` replaces browser-specific auto-detection with explicit configuration
- `FakeMeasurer` is exported for downstream test use
- Word segmentation uses `rivo/uniseg` (UAX#29); Myanmar and Hangul may segment differently than browser `Intl.Segmenter`

## Inline Flow (Experimental)

```go
func (e *Engine) PrepareInlineFlow(items []InlineFlowItem) *PreparedInlineFlow
func (e *Engine) LayoutNextInlineFlowLine(p *PreparedInlineFlow, maxWidth float64, start *InlineFlowCursor) *InlineFlowLine
func (e *Engine) WalkInlineFlowLines(p *PreparedInlineFlow, maxWidth float64, onLine func(*InlineFlowLine)) int
func (e *Engine) MeasureInlineFlow(p *PreparedInlineFlow, maxWidth, lineHeight float64) LayoutResult
```

Handles mixed inline runs with atomic pills, boundary whitespace collapse, and per-item extra width.
