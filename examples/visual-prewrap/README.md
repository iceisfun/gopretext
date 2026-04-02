# Visual Pre-Wrap Editor

Generates a PNG simulating a code editor using gopretext's `pre-wrap` whitespace mode. The layout preserves literal `\n` newlines and `\t` tabs from the source text, matching CSS `white-space: pre-wrap` behavior.

## Content

A Go `fibonacci` function and `main` function rendered with Go Mono at 13px in a dark editor theme.

## Features

- Dark background (#1E1E1E) with a title bar
- Line numbers in a left gutter
- Tab stop marker lines at every 8 characters
- Pre-wrap mode preserves all whitespace and newlines from the source

## Usage

```bash
go run ./examples/visual-prewrap/
```

This produces `prewrap-editor.png` in the current directory.

## How it works

The code string contains literal `\n` and `\t` characters. By passing `PrepareOptions{WhiteSpace: gopretext.WhiteSpacePreWrap}`, gopretext treats these as preserved whitespace — tabs expand to tab stops and newlines force line breaks, just like a real code editor or `<pre>` element.
