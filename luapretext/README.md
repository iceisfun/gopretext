# luapretext

Lua bindings for [gopretext](https://github.com/iceisfun/gopretext) via [golua](https://github.com/iceisfun/golua).

## Setup

```go
import (
    "github.com/iceisfun/golua/stdlib"
    "github.com/iceisfun/golua/vm"
    "github.com/iceisfun/gopretext/luapretext"
)

v := vm.New()
stdlib.Open(v)
luapretext.Open(v)
```

## Lua API

### Create an engine

```lua
-- With a custom measurer function (e.g. wrapping gocanvas)
local engine = pretext.new(function(text, font)
    return canvas:measure_text(text).width
end)

-- With the built-in deterministic measurer (for testing)
local engine = pretext.new_fake()
```

### Prepare and layout

```lua
local p = engine:prepare("hello world", "16px Inter")
local r = engine:layout(p, 200, 19)
print(r.line_count, r.height)
```

### Rich layout with line text

```lua
local p = engine:prepare_with_segments("hello world", "16px Inter")
local r = engine:layout_with_lines(p, 200, 19)
for _, line in ipairs(r.lines) do
    print(line.text, line.width)
end
```

### Streaming layout (variable width per line)

```lua
local p = engine:prepare_with_segments(text, font)
local cursor = nil
while true do
    local line = engine:layout_next_line(p, cursor, max_width)
    if line == nil then break end
    -- render line.text at current position
    cursor = line.end_cursor
end
```

### Walk line geometry (no text materialization)

```lua
local count = engine:walk_line_ranges(p, 200, function(line)
    print(line.width)
end)
```

### Measure natural width

```lua
local w = engine:measure_natural_width(p)
```

### Fit text to a box

```lua
local r = engine:fit_text("PRICE TAG", {
    max_width = 300,
    max_height = 80,
    max_lines = 1,
    font = function(size)
        return string.format("%.1fpx bold Helvetica", size)
    end,
    line_height = function(size) return size * 1.5 end,
})
print(r.font_size, r.line_count, r.height)

-- r.prepared is ready to use with layout_with_lines
local lines = engine:layout_with_lines(r.prepared, 300, r.height / r.line_count)
```

### Pre-wrap mode

```lua
local p = engine:prepare("line1\nline2", font, { white_space = "pre-wrap" })
```

### Cache management

```lua
engine:clear_cache()
engine:set_locale("th")
engine:set_locale()  -- reset to default
```

## FitText constraints

| Field | Type | Default | Description |
|-------|------|---------|-------------|
| `max_width` | number | required | Container width in pixels |
| `max_height` | number | required | Container height in pixels |
| `min_size` | number | 1 | Smallest font size to try |
| `max_size` | number | 200 | Largest font size to try |
| `precision` | number | 0.5 | Search granularity in points |
| `max_lines` | number | 0 | Max line count (0 = unlimited) |
| `white_space` | string | "normal" | "normal" or "pre-wrap" |
| `font` | function | size -> "Xpx sans-serif" | Builds font string from size |
| `line_height` | function | size -> size * 1.2 | Derives line height from size |

## Return types

### layout result
`{ line_count, height }`

### layout line
`{ text, width, start, end_cursor }`

### cursor
`{ segment_index, grapheme_index }`

### fit result
`{ font_size, font, line_count, height, natural_width, prepared }`
