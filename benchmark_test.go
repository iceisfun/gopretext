package gopretext

import "testing"

var benchTexts = []string{
	"Just tried the new update and it's so much better. The performance improvements are really noticeable, especially on older devices.",
	"Does anyone know if this works with the latest version? I've been having some issues since the upgrade.",
	"This is exactly what I was looking for. Simple, clean, and does exactly what it says on the tin.",
	"The key insight is that you can cache word measurements separately from layout results.",
	"Performance is critical for this kind of library. If you can't measure hundreds of text blocks per frame, it's not useful.",
	"One thing I noticed is that the line breaking algorithm doesn't handle hyphenation. Is that on the roadmap?",
	"\u0647\u0630\u0627 \u0627\u0644\u0646\u0635 \u0628\u0627\u0644\u0644\u063A\u0629 \u0627\u0644\u0639\u0631\u0628\u064A\u0629",
	"\u8FD9\u662F\u4E00\u6BB5\u4E2D\u6587\u6587\u672C\uFF0C\u7528\u4E8E\u6D4B\u8BD5\u6587\u672C\u5E03\u5C40\u5E93\u5BF9\u4E2D\u65E5\u97E9\u5B57\u7B26\u7684\u652F\u6301\u3002",
	"\u3053\u308C\u306F\u30C6\u30AD\u30B9\u30C8\u30EC\u30A4\u30A2\u30A6\u30C8\u30E9\u30A4\u30D6\u30E9\u30EA\u306E\u30C6\u30B9\u30C8\u3067\u3059\u3002",
	"Hello \u0645\u0631\u062D\u0628\u0627 \u05E9\u05DC\u05D5\u05DD \u4F60\u597D \u3053\u3093\u306B\u3061\u306F \uD55C\uB155\uD558\uC138\uC694 \u0E2A\u0E27\u0E31\u0E2A\u0E14\u0E35",
}

const benchFont = "16px Test Sans"

func makeBenchCorpus(n int) []string {
	corpus := make([]string, n)
	for i := range corpus {
		corpus[i] = benchTexts[i%len(benchTexts)]
	}
	return corpus
}

func BenchmarkPrepare(b *testing.B) {
	e := NewEngine(FakeMeasurer{})
	corpus := makeBenchCorpus(500)
	b.ResetTimer()
	for range b.N {
		for _, text := range corpus {
			e.Prepare(text, benchFont)
		}
	}
}

func BenchmarkLayout(b *testing.B) {
	e := NewEngine(FakeMeasurer{})
	corpus := makeBenchCorpus(500)
	prepared := make([]*PreparedText, len(corpus))
	for i, text := range corpus {
		prepared[i] = e.Prepare(text, benchFont)
	}
	widths := []float64{200, 300, 400}
	b.ResetTimer()
	for range b.N {
		for _, p := range prepared {
			for _, w := range widths {
				e.Layout(p, w, 19)
			}
		}
	}
}

func BenchmarkLayoutWithLines(b *testing.B) {
	e := NewEngine(FakeMeasurer{})
	corpus := makeBenchCorpus(100)
	prepared := make([]*PreparedTextWithSegments, len(corpus))
	for i, text := range corpus {
		prepared[i] = e.PrepareWithSegments(text, benchFont)
	}
	b.ResetTimer()
	for range b.N {
		for _, p := range prepared {
			e.LayoutWithLines(p, 300, 19)
		}
	}
}

func BenchmarkLayoutNextLine(b *testing.B) {
	e := NewEngine(FakeMeasurer{})
	corpus := makeBenchCorpus(100)
	prepared := make([]*PreparedTextWithSegments, len(corpus))
	for i, text := range corpus {
		prepared[i] = e.PrepareWithSegments(text, benchFont)
	}
	b.ResetTimer()
	for range b.N {
		for _, p := range prepared {
			cursor := LayoutCursor{}
			for {
				line := e.LayoutNextLine(p, cursor, 300)
				if line == nil {
					break
				}
				cursor = line.End
			}
		}
	}
}

func BenchmarkPrepareParallel(b *testing.B) {
	e := NewEngine(FakeMeasurer{}, WithConcurrency())
	corpus := makeBenchCorpus(500)
	b.ResetTimer()
	for range b.N {
		e.PrepareAll(corpus, benchFont)
	}
}
