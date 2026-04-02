// Package luapretext provides Lua bindings for the gopretext text layout
// library via golua. Call Open(v) to register a "pretext" module in a Lua VM.
//
// # Quick start
//
//	v := vm.New()
//	stdlib.Open(v)
//	luapretext.Open(v)
//
// # Lua API
//
// Create an engine with a Lua measurement function:
//
//	local engine = pretext.new(function(text, font)
//	    return canvas:measure_text(text).width
//	end)
//
// Or use the built-in deterministic measurer for testing:
//
//	local engine = pretext.new_fake()
//
// Prepare and lay out text:
//
//	local p = engine:prepare("hello world", "16px Inter")
//	local r = engine:layout(p, 200, 19)
//	print(r.line_count, r.height)
//
// Rich layout with line text:
//
//	local p = engine:prepare_with_segments("hello world", "16px Inter")
//	local r = engine:layout_with_lines(p, 200, 19)
//	for _, line in ipairs(r.lines) do
//	    print(line.text, line.width)
//	end
//
// Fit text to a box:
//
//	local r = engine:fit_text("PRICE TAG", {
//	    max_width = 300, max_height = 80, max_lines = 1,
//	})
//	print(r.font_size, r.line_count)
package luapretext

import (
	"fmt"
	"math"

	"github.com/iceisfun/golua/vm"
	"github.com/iceisfun/gopretext"
)

// Open registers the "pretext" module as a global in the given Lua VM.
// It provides pretext.new(measurer_fn), pretext.new_fake(), and all engine
// methods via the colon-call convention.
func Open(v *vm.VM) {
	mod := vm.NewEmptyTable()

	mod.SetString("new", vm.NewNativeFunc(newEngine))
	mod.SetString("new_fake", vm.NewNativeFunc(newFakeEngine))

	v.SetGlobal("pretext", vm.NewTable(mod))
}

// --- engine constructor ---

// luaMeasurer wraps a Lua function as a gopretext.TextMeasurer.
type luaMeasurer struct {
	v  *vm.VM
	fn vm.Value
}

func (m *luaMeasurer) MeasureText(text string, font string) float64 {
	results, err := m.v.ProtectedCall(m.fn, []vm.Value{
		vm.NewString(text),
		vm.NewString(font),
	})
	if err != nil {
		panic(&vm.LuaError{Value: vm.NewString(fmt.Sprintf("measurer error: %v", err))})
	}
	if len(results) == 0 || !results[0].IsNumber() {
		panic(&vm.LuaError{Value: vm.NewString("measurer must return a number")})
	}
	return results[0].AsFloat()
}

func newEngine(v *vm.VM) int {
	fn := v.Get(1)
	if !fn.IsCallable() {
		panic(&vm.LuaError{Value: vm.NewString("pretext.new: argument #1 must be a measurer function")})
	}
	measurer := &luaMeasurer{v: v, fn: fn}
	engine := gopretext.NewEngine(measurer)
	v.Set(0, vm.NewTable(engineToTable(engine)))
	return 1
}

func newFakeEngine(v *vm.VM) int {
	engine := gopretext.NewEngine(gopretext.FakeMeasurer{})
	v.Set(0, vm.NewTable(engineToTable(engine)))
	return 1
}

// --- engine methods table ---

func engineToTable(engine *gopretext.Engine) *vm.Table {
	t := vm.NewEmptyTable()

	// Store the Go engine pointer in a userdata-like slot.
	// We use a closure capture instead of actual userdata.

	t.SetString("prepare", vm.NewNativeFunc(func(v *vm.VM) int {
		text, font, opts := parsePrepareArgs(v)
		p := engine.Prepare(text, font, opts...)
		v.Set(0, vm.NewTable(preparedToTable(p)))
		return 1
	}))

	t.SetString("prepare_with_segments", vm.NewNativeFunc(func(v *vm.VM) int {
		text, font, opts := parsePrepareArgs(v)
		p := engine.PrepareWithSegments(text, font, opts...)
		v.Set(0, vm.NewTable(preparedWithSegmentsToTable(p)))
		return 1
	}))

	t.SetString("layout", vm.NewNativeFunc(func(v *vm.VM) int {
		p := getPrepared(v, 2)
		maxWidth := requireFloat(v, 3, "layout: max_width")
		lineHeight := requireFloat(v, 4, "layout: line_height")
		r := engine.Layout(p, maxWidth, lineHeight)
		v.Set(0, vm.NewTable(layoutResultToTable(r)))
		return 1
	}))

	t.SetString("layout_with_lines", vm.NewNativeFunc(func(v *vm.VM) int {
		p := getPreparedWithSegments(v, 2)
		maxWidth := requireFloat(v, 3, "layout_with_lines: max_width")
		lineHeight := requireFloat(v, 4, "layout_with_lines: line_height")
		r := engine.LayoutWithLines(p, maxWidth, lineHeight)
		v.Set(0, vm.NewTable(layoutLinesResultToTable(r)))
		return 1
	}))

	t.SetString("layout_next_line", vm.NewNativeFunc(func(v *vm.VM) int {
		p := getPreparedWithSegments(v, 2)
		cursor := parseCursor(v, 3)
		maxWidth := requireFloat(v, 4, "layout_next_line: max_width")
		line := engine.LayoutNextLine(p, cursor, maxWidth)
		if line == nil {
			v.Set(0, vm.Nil)
			return 1
		}
		v.Set(0, vm.NewTable(layoutLineToTable(*line)))
		return 1
	}))

	t.SetString("walk_line_ranges", vm.NewNativeFunc(func(v *vm.VM) int {
		p := getPreparedWithSegments(v, 2)
		maxWidth := requireFloat(v, 3, "walk_line_ranges: max_width")
		fn := v.Get(4)
		if !fn.IsCallable() {
			panic(&vm.LuaError{Value: vm.NewString("walk_line_ranges: argument #3 must be a function")})
		}
		count := engine.WalkLineRanges(p, maxWidth, func(lr gopretext.LayoutLineRange) {
			_, _ = v.ProtectedCall(fn, []vm.Value{vm.NewTable(lineRangeToTable(lr))})
		})
		v.Set(0, vm.NewInt(int64(count)))
		return 1
	}))

	t.SetString("measure_natural_width", vm.NewNativeFunc(func(v *vm.VM) int {
		p := getPreparedWithSegments(v, 2)
		w := engine.MeasureNaturalWidth(p)
		v.Set(0, vm.NewFloat(w))
		return 1
	}))

	t.SetString("fit_text", vm.NewNativeFunc(func(v *vm.VM) int {
		text := requireString(v, 2, "fit_text: text")
		constraints := parseFitConstraints(v, 3)
		r := engine.FitText(text, constraints)
		v.Set(0, vm.NewTable(fitResultToTable(r)))
		return 1
	}))

	t.SetString("clear_cache", vm.NewNativeFunc(func(_ *vm.VM) int {
		engine.ClearCache()
		return 0
	}))

	t.SetString("set_locale", vm.NewNativeFunc(func(v *vm.VM) int {
		locale := ""
		if v.ArgCount() >= 2 && v.Get(2).IsString() {
			locale = v.Get(2).AsString()
		}
		engine.SetLocale(locale)
		return 0
	}))

	return t
}

// --- argument parsing ---

func parsePrepareArgs(v *vm.VM) (string, string, []gopretext.PrepareOptions) {
	// self is arg 1 (colon call), text is 2, font is 3, opts is 4
	text := requireString(v, 2, "prepare: text")
	font := requireString(v, 3, "prepare: font")

	var opts []gopretext.PrepareOptions
	if v.ArgCount() >= 4 && v.Get(4).IsTable() {
		tbl := v.Get(4).AsTable()
		ws := tbl.Get(vm.NewString("white_space"))
		if ws.IsString() {
			opts = append(opts, gopretext.PrepareOptions{
				WhiteSpace: gopretext.WhiteSpaceMode(ws.AsString()),
			})
		}
	}
	return text, font, opts
}

func parseCursor(v *vm.VM, idx int) gopretext.LayoutCursor {
	arg := v.Get(idx)
	if arg.IsNil() {
		return gopretext.LayoutCursor{}
	}
	if !arg.IsTable() {
		panic(&vm.LuaError{Value: vm.NewString("expected cursor table or nil")})
	}
	tbl := arg.AsTable()
	c := gopretext.LayoutCursor{}
	si := tbl.Get(vm.NewString("segment_index"))
	if si.IsNumber() {
		c.SegmentIndex = int(si.AsInt())
	}
	gi := tbl.Get(vm.NewString("grapheme_index"))
	if gi.IsNumber() {
		c.GraphemeIndex = int(gi.AsInt())
	}
	return c
}

func parseFitConstraints(v *vm.VM, idx int) gopretext.FitConstraints {
	c := gopretext.FitConstraints{}
	arg := v.Get(idx)
	if !arg.IsTable() {
		panic(&vm.LuaError{Value: vm.NewString("fit_text: argument #2 must be a constraints table")})
	}
	tbl := arg.AsTable()

	if val := tbl.Get(vm.NewString("max_width")); val.IsNumber() {
		c.MaxWidth = val.AsFloat()
	}
	if val := tbl.Get(vm.NewString("max_height")); val.IsNumber() {
		c.MaxHeight = val.AsFloat()
	}
	if val := tbl.Get(vm.NewString("min_size")); val.IsNumber() {
		c.MinSize = val.AsFloat()
	}
	if val := tbl.Get(vm.NewString("max_size")); val.IsNumber() {
		c.MaxSize = val.AsFloat()
	}
	if val := tbl.Get(vm.NewString("precision")); val.IsNumber() {
		c.Precision = val.AsFloat()
	}
	if val := tbl.Get(vm.NewString("max_lines")); val.IsNumber() {
		c.MaxLines = int(val.AsInt())
	}
	if val := tbl.Get(vm.NewString("white_space")); val.IsString() {
		c.WhiteSpace = gopretext.WhiteSpaceMode(val.AsString())
	}

	// font: optional Lua function(size) -> string
	if fn := tbl.Get(vm.NewString("font")); fn.IsCallable() {
		c.Font = func(size float64) string {
			results, err := v.ProtectedCall(fn, []vm.Value{vm.NewFloat(size)})
			if err != nil || len(results) == 0 || !results[0].IsString() {
				return fmt.Sprintf("%.1fpx sans-serif", size)
			}
			return results[0].AsString()
		}
	}

	// line_height: optional Lua function(size) -> number
	if fn := tbl.Get(vm.NewString("line_height")); fn.IsCallable() {
		c.LineHeight = func(size float64) float64 {
			results, err := v.ProtectedCall(fn, []vm.Value{vm.NewFloat(size)})
			if err != nil || len(results) == 0 || !results[0].IsNumber() {
				return math.Round(size * 1.2)
			}
			return results[0].AsFloat()
		}
	}

	return c
}

// --- prepared text storage ---

// We store Go pointers inside Lua tables using native-func closures that
// capture the pointer. This avoids userdata and keeps the API table-based.

func preparedToTable(p *gopretext.PreparedText) *vm.Table {
	t := vm.NewEmptyTable()
	preparedRegistry.Store(t, p)
	return t
}

func preparedWithSegmentsToTable(p *gopretext.PreparedTextWithSegments) *vm.Table {
	t := vm.NewEmptyTable()

	// Expose segments as a Lua array.
	segs := vm.NewEmptyTable()
	for i, s := range p.Segments {
		segs.SetInt(i+1, vm.NewString(s))
	}
	t.SetString("segments", vm.NewTable(segs))

	// Store both pointer types for retrieval.
	preparedRegistry.Store(t, &p.PreparedText)
	preparedWithSegsRegistry.Store(t, p)
	return t
}

func getPrepared(v *vm.VM, idx int) *gopretext.PreparedText {
	arg := v.Get(idx)
	if !arg.IsTable() {
		panic(&vm.LuaError{Value: vm.NewString("expected prepared text table")})
	}
	tbl := arg.AsTable()
	if p, ok := preparedRegistry.Load(tbl); ok {
		return p.(*gopretext.PreparedText)
	}
	panic(&vm.LuaError{Value: vm.NewString("expected prepared text table (not a valid prepared handle)")})
}

func getPreparedWithSegments(v *vm.VM, idx int) *gopretext.PreparedTextWithSegments {
	arg := v.Get(idx)
	if !arg.IsTable() {
		panic(&vm.LuaError{Value: vm.NewString("expected prepared text with segments table")})
	}
	tbl := arg.AsTable()
	if p, ok := preparedWithSegsRegistry.Load(tbl); ok {
		return p.(*gopretext.PreparedTextWithSegments)
	}
	panic(&vm.LuaError{Value: vm.NewString("expected prepared_with_segments handle (use engine:prepare_with_segments)")})
}

// --- result conversion ---

func layoutResultToTable(r gopretext.LayoutResult) *vm.Table {
	t := vm.NewEmptyTable()
	t.SetString("line_count", vm.NewInt(int64(r.LineCount)))
	t.SetString("height", vm.NewFloat(r.Height))
	return t
}

func layoutLineToTable(l gopretext.LayoutLine) *vm.Table {
	t := vm.NewEmptyTable()
	t.SetString("text", vm.NewString(l.Text))
	t.SetString("width", vm.NewFloat(l.Width))
	t.SetString("start", vm.NewTable(cursorToTable(l.Start)))
	t.SetString("end_cursor", vm.NewTable(cursorToTable(l.End)))
	return t
}

func layoutLinesResultToTable(r gopretext.LayoutLinesResult) *vm.Table {
	t := vm.NewEmptyTable()
	t.SetString("line_count", vm.NewInt(int64(r.LineCount)))
	t.SetString("height", vm.NewFloat(r.Height))

	lines := vm.NewEmptyTable()
	for i, l := range r.Lines {
		lines.SetInt(i+1, vm.NewTable(layoutLineToTable(l)))
	}
	t.SetString("lines", vm.NewTable(lines))
	return t
}

func lineRangeToTable(lr gopretext.LayoutLineRange) *vm.Table {
	t := vm.NewEmptyTable()
	t.SetString("width", vm.NewFloat(lr.Width))
	t.SetString("start", vm.NewTable(cursorToTable(lr.Start)))
	t.SetString("end_cursor", vm.NewTable(cursorToTable(lr.End)))
	return t
}

func cursorToTable(c gopretext.LayoutCursor) *vm.Table {
	t := vm.NewEmptyTable()
	t.SetString("segment_index", vm.NewInt(int64(c.SegmentIndex)))
	t.SetString("grapheme_index", vm.NewInt(int64(c.GraphemeIndex)))
	return t
}

func fitResultToTable(r gopretext.FitResult) *vm.Table {
	t := vm.NewEmptyTable()
	t.SetString("font_size", vm.NewFloat(r.FontSize))
	t.SetString("font", vm.NewString(r.Font))
	t.SetString("line_count", vm.NewInt(int64(r.LineCount)))
	t.SetString("height", vm.NewFloat(r.Height))
	t.SetString("natural_width", vm.NewFloat(r.NaturalWidth))
	if r.Prepared != nil {
		t.SetString("prepared", vm.NewTable(preparedWithSegmentsToTable(r.Prepared)))
	}
	return t
}

// --- helpers ---

func requireString(v *vm.VM, idx int, ctx string) string {
	arg := v.Get(idx)
	if !arg.IsString() {
		panic(&vm.LuaError{Value: vm.NewString(fmt.Sprintf("%s: expected string, got %s", ctx, arg.Type()))})
	}
	return arg.AsString()
}

func requireFloat(v *vm.VM, idx int, ctx string) float64 {
	arg := v.Get(idx)
	if !arg.IsNumber() {
		panic(&vm.LuaError{Value: vm.NewString(fmt.Sprintf("%s: expected number, got %s", ctx, arg.Type()))})
	}
	return arg.AsFloat()
}
