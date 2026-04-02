# Visual Multi-Script Layout

Generates a PNG showing gopretext line-breaking across six different scripts and text modes, all wrapped at 300px using Go Regular at 14px.

Each block shows:
- A labeled header with the script name and line count
- The wrapped lines drawn inside a light background box
- Thin separator lines between text lines

## Scripts

1. **Latin** — standard English prose
2. **CJK (Chinese)** — character-level line breaking
3. **CJK (Japanese)** — mixed kana and kanji
4. **Arabic** — right-to-left text (metrics are correct; glyph shaping requires a shaping-aware font)
5. **Mixed** — English, Arabic, Chinese, and Japanese in one paragraph
6. **Soft Hyphens** — discretionary hyphen insertion

## Usage

```bash
go run ./examples/visual-scripts/
```

This produces `scripts.png` in the current directory.

## Notes

Go Regular does not contain CJK or Arabic glyphs, so those characters render as `.notdef` boxes. The line breaks and measured widths are still correct because gopretext uses the font's actual glyph metrics for layout decisions.
