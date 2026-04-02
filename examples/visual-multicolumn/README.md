# Visual Multicolumn Example

Two-column text layout with a circular obstacle, rendered to a PNG.

Text flows top-to-bottom in the left column, then continues in the right
column. Lines whose vertical position intersects the circle get a narrower
available width, so text wraps around the obstacle.

Uses `LayoutNextLine` with per-line variable widths to achieve the
obstacle-aware reflow.

## Run

```bash
go run .
```

Produces `multicolumn.png`.
