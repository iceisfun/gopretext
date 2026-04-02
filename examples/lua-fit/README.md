# Lua FitText Example

Demonstrates using `engine:fit_text()` from Lua to find the optimal font size for kiosk-style labels. Each label has a fixed box and a maximum line count. The script finds the biggest font that fits, then renders the lines using the returned prepared handle.

```
go run .
```

Shows: `pretext.new_fake()`, `engine:fit_text()` with `font` and `line_height` callbacks, and reusing `r.prepared` with `engine:layout_with_lines()`.
