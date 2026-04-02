// Example: embedding gopretext in a Lua script via golua.
// The Lua script prepares text, lays it out at multiple widths, and prints
// each line — all driven from Lua with the deterministic FakeMeasurer.
package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/iceisfun/golua/compiler"
	"github.com/iceisfun/golua/parser"
	"github.com/iceisfun/golua/stdlib"
	"github.com/iceisfun/golua/vm"
	"github.com/iceisfun/gopretext/luapretext"
)

const luaSource = `
local engine = pretext.new_fake()
local font = "16px Test Sans"
local text = "The quick brown fox jumps over the lazy dog. Performance is " ..
             "critical for this kind of library."

local p = engine:prepare_with_segments(text, font)

for _, width in ipairs({150, 300, 500}) do
    local r = engine:layout_with_lines(p, width, 19)
    print(string.format("--- Width %dpx: %d lines, height %.0fpx ---",
        width, r.line_count, r.height))
    for i, line in ipairs(r.lines) do
        print(string.format("  %d: %s", i, line.text))
    end
end
`

func main() {
	block, err := parser.Parse("example", luaSource)
	if err != nil {
		log.Fatal(err)
	}
	proto, err := compiler.Compile("example", block)
	if err != nil {
		log.Fatal(err)
	}

	v := vm.New(vm.WithCaptureOutput(true))
	stdlib.Open(v)
	luapretext.Open(v)

	if _, err := v.Run(proto); err != nil {
		log.Fatal(err)
	}

	fmt.Println(strings.Join(v.OutputLines(), "\n"))
}
