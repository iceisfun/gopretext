package main

import (
	"fmt"
	"sort"
	"time"

	"github.com/iceisfun/gopretext"
)

// 10 representative texts covering Latin, Arabic, CJK, Japanese, mixed, emoji, etc.
var sampleTexts = []string{
	// 0: English prose
	"The quick brown fox jumps over the lazy dog. Pack my box with five dozen liquor jugs. How vexingly quick daft zebras jump.",
	// 1: Arabic
	"\u0628\u0633\u0645 \u0627\u0644\u0644\u0647 \u0627\u0644\u0631\u062d\u0645\u0646 \u0627\u0644\u0631\u062d\u064a\u0645\u060c \u0648\u0627\u0644\u0635\u0644\u0627\u0629 \u0648\u0627\u0644\u0633\u0644\u0627\u0645 \u0639\u0644\u0649 \u0623\u0634\u0631\u0641 \u0627\u0644\u0645\u0631\u0633\u0644\u064a\u0646\u060c \u0633\u064a\u062f\u0646\u0627 \u0645\u062d\u0645\u062f \u0648\u0639\u0644\u0649 \u0622\u0644\u0647 \u0648\u0635\u062d\u0628\u0647 \u0623\u062c\u0645\u0639\u064a\u0646.",
	// 2: Simplified Chinese
	"\u4eca\u5929\u5929\u6c14\u771f\u597d\uff0c\u6211\u4eec\u4e00\u8d77\u53bb\u516c\u56ed\u6563\u6b65\u5427\u3002\u6625\u5929\u7684\u82b1\u6735\u5f00\u5f97\u771f\u6f02\u4eae\uff0c\u5c24\u5176\u662f\u6a31\u82b1\u548c\u6843\u82b1\uff0c\u8ba9\u4eba\u5fc3\u65f7\u795e\u6021\u3002",
	// 3: Japanese mixed
	"\u6771\u4eac\u306f\u65e5\u672c\u306e\u9996\u90fd\u3067\u3059\u3002\u6e0b\u8c37\u3084\u65b0\u5bbf\u306a\u3069\u306e\u7e41\u83ef\u8857\u304c\u3042\u308a\u307e\u3059\u3002Tokyo is the capital of Japan.",
	// 4: Mixed Latin/CJK/punctuation
	"React v18.2 introduced concurrent features; Vue 3.x uses \u200b\u200bProxy-based reactivity. \u6846\u67b6\u5bf9\u6bd4\uff1aReact vs Vue vs Angular\u2014\u54ea\u4e2a\u66f4\u9002\u5408\u4f60\uff1f",
	// 5: Emoji-heavy
	"\U0001F680 Launch day! \U0001F389\U0001F38A Our team \U0001F468\u200d\U0001F4BB\U0001F469\u200d\U0001F4BB shipped the feature \u2705 and celebrated with \U0001F355\U0001F37A. Next up: \U0001F30D internationalization!",
	// 6: German with umlauts and long compounds
	"Die Dampfschifffahrtsgesellschaft ver\u00f6ffentlichte ihre Fahrpl\u00e4ne f\u00fcr die n\u00e4chste Saison. \u00dcberraschenderweise waren die Gro\u00dfst\u00e4dte am beliebtesten.",
	// 7: Korean
	"\uc624\ub298 \ub0a0\uc528\uac00 \uc815\ub9d0 \uc88b\uc2b5\ub2c8\ub2e4. \uacf5\uc6d0\uc5d0\uc11c \uc0b0\ucc45\uc744 \ud558\uba70 \ubd04\uc758 \uaf43\ub4e4\uc744 \uac10\uc0c1\ud588\uc2b5\ub2c8\ub2e4. \ubca9\uaf43\uc774 \ud2b9\ud788 \uc544\ub984\ub2e4\uc6e0\uc2b5\ub2c8\ub2e4.",
	// 8: URL/technical mixed
	"See https://example.com/docs/api?version=3&lang=en#section-2 for details. Error code: ERR_CONNECTION_REFUSED (0x80004005).",
	// 9: Hindi/Devanagari
	"\u0906\u091c \u092e\u094c\u0938\u092e \u092c\u0939\u0941\u0924 \u0905\u091a\u094d\u091b\u093e \u0939\u0948\u0964 \u0939\u092e \u092a\u093e\u0930\u094d\u0915 \u092e\u0947\u0902 \u0918\u0942\u092e\u0928\u0947 \u0917\u090f\u0964 \u0935\u0938\u0902\u0924 \u0915\u0947 \u092b\u0942\u0932 \u092c\u0939\u0941\u0924 \u0938\u0941\u0902\u0926\u0930 \u0925\u0947, \u0916\u093e\u0938\u0915\u0930 \u0917\u0941\u0932\u093e\u092c \u0914\u0930 \u0917\u0947\u0902\u0926\u093e\u0964",
}

const (
	corpusSize  = 500
	font        = "16px Inter"
	lineHeight  = 19.0
	warmupRuns  = 3
	measuredRuns = 7
)

var widths = []float64{150, 200, 300, 400, 600}

func buildCorpus() []string {
	corpus := make([]string, corpusSize)
	for i := range corpus {
		corpus[i] = sampleTexts[i%len(sampleTexts)]
	}
	return corpus
}

func median(values []float64) float64 {
	sorted := make([]float64, len(values))
	copy(sorted, values)
	sort.Float64s(sorted)
	n := len(sorted)
	if n%2 == 1 {
		return sorted[n/2]
	}
	return (sorted[n/2-1] + sorted[n/2]) / 2
}

func msFromDuration(d time.Duration) float64 {
	return float64(d.Nanoseconds()) / 1e6
}

type benchResult struct {
	name   string
	ms     float64
	detail string
}

func benchPrepare(corpus []string) benchResult {
	timings := make([]float64, 0, measuredRuns)
	for run := 0; run < warmupRuns+measuredRuns; run++ {
		engine := gopretext.NewEngine(gopretext.FakeMeasurer{})
		start := time.Now()
		for _, text := range corpus {
			engine.Prepare(text, font)
		}
		elapsed := time.Since(start)
		if run >= warmupRuns {
			timings = append(timings, msFromDuration(elapsed))
		}
	}
	ms := median(timings)
	usPerText := ms * 1000 / float64(len(corpus))
	return benchResult{
		name:   fmt.Sprintf("Prepare (%d texts)", len(corpus)),
		ms:     ms,
		detail: fmt.Sprintf("(%.0f \u00b5s/text)", usPerText),
	}
}

func benchLayout(corpus []string) benchResult {
	engine := gopretext.NewEngine(gopretext.FakeMeasurer{})
	prepared := make([]*gopretext.PreparedText, len(corpus))
	for i, text := range corpus {
		prepared[i] = engine.Prepare(text, font)
	}

	totalLayouts := len(corpus) * len(widths)
	timings := make([]float64, 0, measuredRuns)
	for run := 0; run < warmupRuns+measuredRuns; run++ {
		start := time.Now()
		for _, p := range prepared {
			for _, w := range widths {
				engine.Layout(p, w, lineHeight)
			}
		}
		elapsed := time.Since(start)
		if run >= warmupRuns {
			timings = append(timings, msFromDuration(elapsed))
		}
	}
	ms := median(timings)
	usPerLayout := ms * 1000 / float64(totalLayouts)
	return benchResult{
		name:   fmt.Sprintf("Layout (%d\u00d75 widths)", len(corpus)),
		ms:     ms,
		detail: fmt.Sprintf("(%.2f \u00b5s/layout)", usPerLayout),
	}
}

func benchPrepareWithSegments(corpus []string) benchResult {
	timings := make([]float64, 0, measuredRuns)
	for run := 0; run < warmupRuns+measuredRuns; run++ {
		engine := gopretext.NewEngine(gopretext.FakeMeasurer{})
		start := time.Now()
		for _, text := range corpus {
			engine.PrepareWithSegments(text, font)
		}
		elapsed := time.Since(start)
		if run >= warmupRuns {
			timings = append(timings, msFromDuration(elapsed))
		}
	}
	ms := median(timings)
	return benchResult{
		name:   fmt.Sprintf("PrepareWithSegments (%d)", len(corpus)),
		ms:     ms,
	}
}

func benchLayoutWithLines(corpus []string) benchResult {
	n := 100
	engine := gopretext.NewEngine(gopretext.FakeMeasurer{})
	prepared := make([]*gopretext.PreparedTextWithSegments, n)
	for i := 0; i < n; i++ {
		prepared[i] = engine.PrepareWithSegments(corpus[i], font)
	}

	timings := make([]float64, 0, measuredRuns)
	for run := 0; run < warmupRuns+measuredRuns; run++ {
		start := time.Now()
		for _, p := range prepared {
			for _, w := range widths {
				engine.LayoutWithLines(p, w, lineHeight)
			}
		}
		elapsed := time.Since(start)
		if run >= warmupRuns {
			timings = append(timings, msFromDuration(elapsed))
		}
	}
	ms := median(timings)
	return benchResult{
		name:   fmt.Sprintf("LayoutWithLines (%d)", n),
		ms:     ms,
	}
}

func benchLayoutNextLine(corpus []string) benchResult {
	n := 100
	engine := gopretext.NewEngine(gopretext.FakeMeasurer{})
	prepared := make([]*gopretext.PreparedTextWithSegments, n)
	for i := 0; i < n; i++ {
		prepared[i] = engine.PrepareWithSegments(corpus[i], font)
	}

	timings := make([]float64, 0, measuredRuns)
	for run := 0; run < warmupRuns+measuredRuns; run++ {
		start := time.Now()
		for _, p := range prepared {
			for _, w := range widths {
				cursor := gopretext.LayoutCursor{}
				for {
					line := engine.LayoutNextLine(p, cursor, w)
					if line == nil {
						break
					}
					cursor = line.End
				}
			}
		}
		elapsed := time.Since(start)
		if run >= warmupRuns {
			timings = append(timings, msFromDuration(elapsed))
		}
	}
	ms := median(timings)
	return benchResult{
		name:   fmt.Sprintf("LayoutNextLine (%d)", n),
		ms:     ms,
	}
}

func benchPrepareAllConcurrent(corpus []string, sequentialMs float64) benchResult {
	timings := make([]float64, 0, measuredRuns)
	for run := 0; run < warmupRuns+measuredRuns; run++ {
		engine := gopretext.NewEngine(gopretext.FakeMeasurer{}, gopretext.WithConcurrency())
		start := time.Now()
		engine.PrepareAll(corpus, font)
		elapsed := time.Since(start)
		if run >= warmupRuns {
			timings = append(timings, msFromDuration(elapsed))
		}
	}
	ms := median(timings)
	speedup := sequentialMs / ms
	return benchResult{
		name:   fmt.Sprintf("PrepareAll concurrent (%d)", len(corpus)),
		ms:     ms,
		detail: fmt.Sprintf("(%.1fx speedup)", speedup),
	}
}

func main() {
	corpus := buildCorpus()

	fmt.Printf("gopretext benchmark (%d texts, median of %d runs)\n", corpusSize, measuredRuns)
	fmt.Println("\u2500\u2500\u2500\u2500\u2500\u2500\u2500\u2500\u2500\u2500\u2500\u2500\u2500\u2500\u2500\u2500\u2500\u2500\u2500\u2500\u2500\u2500\u2500\u2500\u2500\u2500\u2500\u2500\u2500\u2500\u2500\u2500\u2500\u2500\u2500\u2500\u2500\u2500\u2500\u2500\u2500\u2500\u2500\u2500\u2500\u2500\u2500\u2500\u2500")

	results := make([]benchResult, 0, 6)

	prepareResult := benchPrepare(corpus)
	results = append(results, prepareResult)
	results = append(results, benchLayout(corpus))
	results = append(results, benchPrepareWithSegments(corpus))
	results = append(results, benchLayoutWithLines(corpus))
	results = append(results, benchLayoutNextLine(corpus))
	results = append(results, benchPrepareAllConcurrent(corpus, prepareResult.ms))

	for _, r := range results {
		if r.detail != "" {
			fmt.Printf("%-35s %8.2f ms   %s\n", r.name, r.ms, r.detail)
		} else {
			fmt.Printf("%-35s %8.2f ms\n", r.name, r.ms)
		}
	}
}
