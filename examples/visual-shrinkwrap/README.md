# Visual Shrinkwrap Example

Generates a PNG (`shrinkwrap.png`) showing chat-style message bubbles where each bubble is shrinkwrapped to the narrowest width that preserves its line count at a 500px maximum.

## Algorithm

For each message, `Layout()` is called at `maxWidth=500` to get the baseline line count. A binary search then finds the smallest width that still produces the same number of lines. This is the optimal shrinkwrap width.

## Running

```sh
go run .
# => Generated shrinkwrap.png
```

## Dependencies

- `github.com/iceisfun/gopretext` -- text preparation and layout
- `github.com/fogleman/gg` -- 2D rendering to PNG
- `golang.org/x/image/font/opentype` -- OpenType font face
- `golang.org/x/image/font/gofont/goregular` -- Go Regular font data
