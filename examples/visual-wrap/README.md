# Visual Wrap Comparison

Generates a PNG showing the same text wrapped at four different container widths (150, 250, 400, 600px), using Go Regular at 14px.

Each container shows:
- A label with the width, line count, and computed height
- Numbered lines with the actual wrapped text
- Thin red lines at each line-break boundary

## Usage

```bash
go run ./examples/visual-wrap/
```

This produces `wrap-comparison.png` in the current directory.

## How it works

A `GoFontMeasurer` struct implements `gopretext.TextMeasurer` by wrapping an `opentype.Face` and using `font.MeasureString`. The same font face drives both the gopretext layout engine and the gg image renderer, so the line breaks in the PNG match the measured widths exactly.

The text is prepared once with `PrepareWithSegments`, then laid out at each width with `LayoutWithLines` to get per-line text and geometry.
