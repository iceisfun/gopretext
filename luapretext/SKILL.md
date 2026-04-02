# LuaPretext — Lua Bindings Skill Reference

## Overview

Lua bindings for the gopretext text layout library via golua. Registers a `pretext` global module in a Lua VM.

Package: `github.com/iceisfun/gopretext/luapretext`
Depends on: `github.com/iceisfun/golua`, `github.com/iceisfun/gopretext`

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

### Module functions

```lua
-- Create engine with custom Lua measurer function
local engine = pretext.new(function(text, font) return width end)

-- Create engine with built-in deterministic measurer (testing)
local engine = pretext.new_fake()
```

### Engine methods (colon-call convention)

```lua
-- Prepare (opaque handle for layout)
local p = engine:prepare(text, font)
local p = engine:prepare(text, font, { white_space = "pre-wrap" })

-- Prepare with segments (needed for layout_with_lines, layout_next_line, walk_line_ranges)
local p = engine:prepare_with_segments(text, font)
local p = engine:prepare_with_segments(text, font, { white_space = "pre-wrap" })

-- Layout: line count and height
local r = engine:layout(p, max_width, line_height)
-- r.line_count, r.height

-- Layout with lines: materialized line text
local r = engine:layout_with_lines(p, max_width, line_height)
-- r.line_count, r.height, r.lines
-- r.lines[i].text, r.lines[i].width, r.lines[i].start, r.lines[i].end_cursor

-- Streaming layout (variable width per line)
local line = engine:layout_next_line(p, cursor_or_nil, max_width)
-- line.text, line.width, line.start, line.end_cursor
-- Returns nil at end of text. Pass nil cursor for first line.

-- Walk line geometry (no text materialization)
local count = engine:walk_line_ranges(p, max_width, function(line)
    -- line.width, line.start, line.end_cursor
end)

-- Natural width (widest line without soft wrapping)
local w = engine:measure_natural_width(p)

-- Fit text to a box (binary search for largest font size)
local r = engine:fit_text(text, constraints_table)
-- r.font_size, r.font, r.line_count, r.height, r.natural_width, r.prepared

-- Cache management
engine:clear_cache()
engine:set_locale("th")
engine:set_locale()  -- reset to default
```

### Cursor tables

```lua
-- Cursors are plain tables with two integer fields
{ segment_index = 0, grapheme_index = 0 }

-- Pass nil for the initial cursor in layout_next_line
-- Use line.end_cursor to continue from the previous line
```

### fit_text constraints table

```lua
engine:fit_text(text, {
    max_width = 300,        -- required: container width
    max_height = 80,        -- required: container height
    min_size = 6,           -- default 1: smallest font size
    max_size = 200,         -- default 200: largest font size
    precision = 0.5,        -- default 0.5: search granularity
    max_lines = 1,          -- default 0 (unlimited): max line count
    white_space = "normal", -- "normal" or "pre-wrap"
    font = function(size)   -- optional: build font string from size
        return string.format("%.1fpx Helvetica", size)
    end,
    line_height = function(size)  -- optional: derive line height from size
        return size * 1.2
    end,
})
```

## Return types

| Method | Returns |
|--------|---------|
| `layout` | `{ line_count, height }` |
| `layout_with_lines` | `{ line_count, height, lines }` |
| `layout_next_line` | `{ text, width, start, end_cursor }` or nil |
| `walk_line_ranges` | count (number); callback gets `{ width, start, end_cursor }` |
| `measure_natural_width` | number |
| `fit_text` | `{ font_size, font, line_count, height, natural_width, prepared }` |

## Important patterns

- Engine methods use colon syntax: `engine:layout(p, w, h)` (self is implicit first arg)
- Prepared handles from `prepare` only work with `layout`
- Prepared handles from `prepare_with_segments` work with all layout methods
- `fit_text` returns a `prepared` handle that works with `layout_with_lines`
- The `font` and `line_height` callbacks in fit_text are called ~12 times during binary search
- Custom measurer function receives `(text, font)` and must return a number (width)
- `end_cursor` (not `end`) is used for the line end cursor to avoid Lua keyword conflict
- Passing nil as cursor to `layout_next_line` starts from the beginning

## Integration with gocanvas

When gocanvas is available in the same Lua VM via luacanvas:

```lua
-- Use gocanvas for measurement, gopretext for layout
local c = canvas.new(1, 1)
local font = canvas.load_font("font.ttf")
c:set_font(font:new_face(14))

local engine = pretext.new(function(text, _font_str)
    return c:measure_text(text).width
end)
```
