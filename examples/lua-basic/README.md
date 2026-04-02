# Lua Basic Example

Demonstrates embedding gopretext in a Lua script via golua. The Lua script prepares text once and lays it out at three different widths, printing each line.

```
go run .
```

Shows the full Lua API: `pretext.new_fake()`, `engine:prepare_with_segments()`, `engine:layout_with_lines()`, and iteration over `r.lines`.
