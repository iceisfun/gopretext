package luapretext_test

import (
	"strings"
	"testing"

	"github.com/iceisfun/golua/compiler"
	"github.com/iceisfun/golua/parser"
	"github.com/iceisfun/golua/stdlib"
	"github.com/iceisfun/golua/vm"
	"github.com/iceisfun/gopretext/luapretext"
)

func runLua(t *testing.T, source string) []vm.Value {
	t.Helper()
	block, err := parser.Parse("test", source)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	proto, err := compiler.Compile("test", block)
	if err != nil {
		t.Fatalf("compile: %v", err)
	}
	v := vm.New(vm.WithCaptureOutput(true))
	stdlib.Open(v)
	luapretext.Open(v)
	results, err := v.Run(proto)
	if err != nil {
		t.Fatalf("run: %v\noutput: %s", err, strings.Join(v.OutputLines(), "\n"))
	}
	return results
}

func TestNewFakeAndLayout(t *testing.T) {
	results := runLua(t, `
		local engine = pretext.new_fake()
		local p = engine:prepare("hello world", "16px Test Sans")
		local r = engine:layout(p, 200, 19)
		return r.line_count, r.height
	`)
	if len(results) < 2 {
		t.Fatalf("expected 2 results, got %d", len(results))
	}
	if results[0].AsInt() < 1 {
		t.Errorf("expected at least 1 line, got %d", results[0].AsInt())
	}
	if results[1].AsFloat() <= 0 {
		t.Errorf("expected positive height, got %f", results[1].AsFloat())
	}
}

func TestPrepareWithSegments(t *testing.T) {
	results := runLua(t, `
		local engine = pretext.new_fake()
		local p = engine:prepare_with_segments("hello world", "16px Test Sans")
		return #p.segments, p.segments[1]
	`)
	if results[0].AsInt() < 1 {
		t.Errorf("expected segments, got %d", results[0].AsInt())
	}
}

func TestLayoutWithLines(t *testing.T) {
	results := runLua(t, `
		local engine = pretext.new_fake()
		local p = engine:prepare_with_segments("The quick brown fox jumps over the lazy dog", "16px Test Sans")
		local r = engine:layout_with_lines(p, 120, 19)
		return r.line_count, #r.lines, r.lines[1].text
	`)
	lineCount := results[0].AsInt()
	linesLen := results[1].AsInt()
	if lineCount < 2 {
		t.Errorf("expected multiple lines, got %d", lineCount)
	}
	if lineCount != linesLen {
		t.Errorf("line_count %d != #lines %d", lineCount, linesLen)
	}
	if !results[2].IsString() || len(results[2].AsString()) == 0 {
		t.Error("expected non-empty first line text")
	}
}

func TestLayoutNextLine(t *testing.T) {
	results := runLua(t, `
		local engine = pretext.new_fake()
		local p = engine:prepare_with_segments("hello world foo bar", "16px Test Sans")
		local cursor = nil
		local count = 0
		while true do
			local line = engine:layout_next_line(p, cursor, 80)
			if line == nil then break end
			count = count + 1
			cursor = line.end_cursor
		end
		return count
	`)
	if results[0].AsInt() < 1 {
		t.Errorf("expected at least 1 line, got %d", results[0].AsInt())
	}
}

func TestWalkLineRanges(t *testing.T) {
	results := runLua(t, `
		local engine = pretext.new_fake()
		local p = engine:prepare_with_segments("hello world foo bar", "16px Test Sans")
		local widths = {}
		local count = engine:walk_line_ranges(p, 80, function(line)
			widths[#widths + 1] = line.width
		end)
		return count, #widths
	`)
	count := results[0].AsInt()
	walkCount := results[1].AsInt()
	if count != walkCount {
		t.Errorf("walk count %d != callback count %d", count, walkCount)
	}
}

func TestMeasureNaturalWidth(t *testing.T) {
	results := runLua(t, `
		local engine = pretext.new_fake()
		local p = engine:prepare_with_segments("hello", "16px Test Sans")
		return engine:measure_natural_width(p)
	`)
	if results[0].AsFloat() <= 0 {
		t.Errorf("expected positive natural width, got %f", results[0].AsFloat())
	}
}

func TestFitText(t *testing.T) {
	results := runLua(t, `
		local engine = pretext.new_fake()
		local r = engine:fit_text("HELLO WORLD", {
			max_width = 200,
			max_height = 100,
			max_lines = 1,
		})
		return r.font_size, r.line_count, r.height
	`)
	fontSize := results[0].AsFloat()
	lineCount := results[1].AsInt()
	if fontSize < 1 {
		t.Errorf("expected positive font size, got %f", fontSize)
	}
	if lineCount != 1 {
		t.Errorf("expected 1 line with max_lines=1, got %d", lineCount)
	}
}

func TestFitTextWithFontCallback(t *testing.T) {
	results := runLua(t, `
		local engine = pretext.new_fake()
		local r = engine:fit_text("Label", {
			max_width = 300,
			max_height = 50,
			font = function(size) return string.format("%.1fpx bold Helvetica", size) end,
			line_height = function(size) return size * 1.5 end,
		})
		return r.font_size, r.font
	`)
	if !strings.Contains(results[1].AsString(), "bold Helvetica") {
		t.Errorf("expected font string with 'bold Helvetica', got %q", results[1].AsString())
	}
}

func TestNewWithLuaMeasurer(t *testing.T) {
	results := runLua(t, `
		-- Simple measurer: every character is 10px wide
		local engine = pretext.new(function(text, font)
			return #text * 10
		end)
		local p = engine:prepare("hello", "16px Test")
		local r = engine:layout(p, 100, 20)
		return r.line_count
	`)
	// "hello" = 5 chars * 10 = 50px, fits in 100px → 1 line
	if results[0].AsInt() != 1 {
		t.Errorf("expected 1 line, got %d", results[0].AsInt())
	}
}

func TestPreWrapMode(t *testing.T) {
	results := runLua(t, `
		local engine = pretext.new_fake()
		local p = engine:prepare("line1\nline2\nline3", "16px Test Sans", {
			white_space = "pre-wrap"
		})
		local r = engine:layout(p, 500, 19)
		return r.line_count
	`)
	if results[0].AsInt() < 3 {
		t.Errorf("expected at least 3 lines in pre-wrap, got %d", results[0].AsInt())
	}
}

func TestClearCacheAndSetLocale(t *testing.T) {
	// Just verify they don't error
	runLua(t, `
		local engine = pretext.new_fake()
		engine:clear_cache()
		engine:set_locale("en")
		engine:set_locale()
		engine:clear_cache()
	`)
}

func TestFitTextPreparedReusable(t *testing.T) {
	results := runLua(t, `
		local engine = pretext.new_fake()
		local r = engine:fit_text("Test text for reuse", {
			max_width = 200,
			max_height = 100,
		})
		-- The prepared handle from fit_text should work with layout_with_lines
		local lines = engine:layout_with_lines(r.prepared, 200, 19)
		return lines.line_count, r.font_size
	`)
	if results[0].AsInt() < 1 {
		t.Errorf("expected at least 1 line from reused prepared, got %d", results[0].AsInt())
	}
}
