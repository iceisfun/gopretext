// Example: using fit_text from Lua to find the largest font size for a label.
// Demonstrates the FitText API with custom font and line_height callbacks,
// then renders the result using layout_with_lines on the prepared handle.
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

-- Simulate kiosk labels: find the biggest font that fits each box
local labels = {
    { text = "SALE",               width = 200, height = 60,  max_lines = 1 },
    { text = "Fresh Produce",      width = 180, height = 50,  max_lines = 1 },
    { text = "$4.99/lb",           width = 120, height = 40,  max_lines = 1 },
    { text = "Buy one get one free on all seasonal items this weekend only",
      width = 250, height = 80, max_lines = 3 },
}

for _, label in ipairs(labels) do
    local r = engine:fit_text(label.text, {
        max_width = label.width,
        max_height = label.height,
        max_lines = label.max_lines,
        precision = 0.5,
        font = function(size)
            return string.format("%.1fpx bold Label Sans", size)
        end,
    })

    print(string.format("[%dpx x %dpx] %q", label.width, label.height, label.text))
    print(string.format("  font: %.1fpt, %d line(s), height: %.0fpx, natural width: %.0fpx",
        r.font_size, r.line_count, r.height, r.natural_width))

    -- Use the prepared handle to show the actual lines
    if r.line_count > 0 then
        local lines = engine:layout_with_lines(r.prepared, label.width,
            r.height / r.line_count)
        for i, line in ipairs(lines.lines) do
            print(string.format("  line %d: %q (%.1fpx)", i, line.text, line.width))
        end
    end
    print()
end
`

func main() {
	block, err := parser.Parse("fit-example", luaSource)
	if err != nil {
		log.Fatal(err)
	}
	proto, err := compiler.Compile("fit-example", block)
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
