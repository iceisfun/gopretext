package gopretext

import (
	"regexp"
	"runtime"
	"strconv"
	"sync"
)

// TextMeasurer measures the horizontal advance width of text segments.
// Implementations must return consistent widths for the same (text, font)
// pair within a single Engine's lifetime. See FakeMeasurer for a
// deterministic testing implementation.
type TextMeasurer interface {
	// MeasureText returns the advance width of text rendered in the given
	// CSS-style font string (e.g. "16px Inter").
	MeasureText(text string, font string) float64
}

// EngineOption configures an Engine at construction time. Pass zero or more
// options to NewEngine.
type EngineOption func(*Engine)

// WithProfile sets the engine profile for line-fitting behavior.
func WithProfile(p EngineProfile) EngineOption {
	return func(e *Engine) { e.profile = p }
}

// WithLocale sets the locale hint for word segmentation.
func WithLocale(locale string) EngineOption {
	return func(e *Engine) { e.locale = locale }
}

// WithConcurrency enables goroutine-safe Prepare calls by guarding
// the internal metric caches with a sync.RWMutex. Layout calls on
// already-prepared text are always safe without this option.
func WithConcurrency() EngineOption {
	return func(e *Engine) { e.mu = &sync.RWMutex{} }
}

// DefaultEngineProfile returns a profile suitable for non-browser use:
// tight lineFitEpsilon, no browser-specific quirks.
func DefaultEngineProfile() EngineProfile {
	return EngineProfile{
		LineFitEpsilon: 0.005,
	}
}

// Engine is the entry point for text preparation and layout. It holds a
// measurer, an engine profile, and internal caches. By default an Engine
// is not safe for concurrent use; use WithConcurrency() to enable
// goroutine-safe Prepare calls.
type Engine struct {
	measurer     TextMeasurer
	profile      EngineProfile
	metricCaches map[string]map[string]*segmentMetrics // font -> segment -> metrics
	locale       string
	mu           *sync.RWMutex // nil unless WithConcurrency is used
}

// NewEngine creates a new layout engine with the given text measurer and
// optional configuration.
func NewEngine(measurer TextMeasurer, opts ...EngineOption) *Engine {
	e := &Engine{
		measurer:     measurer,
		profile:      DefaultEngineProfile(),
		metricCaches: make(map[string]map[string]*segmentMetrics),
	}
	for _, opt := range opts {
		opt(e)
	}
	return e
}

// ClearCache discards all cached segment metrics.
func (e *Engine) ClearCache() {
	e.metricCaches = make(map[string]map[string]*segmentMetrics)
}

// SetLocale changes the locale hint for future Prepare calls and clears
// the cache.
func (e *Engine) SetLocale(locale string) {
	e.locale = locale
	e.ClearCache()
}

// getSegmentMetricCache returns (or creates) the per-font metric cache.
func (e *Engine) getSegmentMetricCache(font string) map[string]*segmentMetrics {
	if e.mu != nil {
		e.mu.Lock()
		defer e.mu.Unlock()
	}
	cache, ok := e.metricCaches[font]
	if !ok {
		cache = make(map[string]*segmentMetrics)
		e.metricCaches[font] = cache
	}
	return cache
}

// getSegmentMetrics measures a segment and caches the result.
func (e *Engine) getSegmentMetrics(seg string, font string, cache map[string]*segmentMetrics) *segmentMetrics {
	if e.mu != nil {
		e.mu.RLock()
		m, ok := cache[seg]
		e.mu.RUnlock()
		if ok {
			return m
		}
		e.mu.Lock()
		// Double-check after acquiring write lock
		m, ok = cache[seg]
		if !ok {
			m = &segmentMetrics{
				width:       e.measurer.MeasureText(seg, font),
				containsCJK: containsCJKRunes(seg),
			}
			cache[seg] = m
		}
		e.mu.Unlock()
		return m
	}
	m, ok := cache[seg]
	if !ok {
		m = &segmentMetrics{
			width:       e.measurer.MeasureText(seg, font),
			containsCJK: containsCJKRunes(seg),
		}
		cache[seg] = m
	}
	return m
}

// PrepareAll prepares multiple texts concurrently using a goroutine pool.
// Requires WithConcurrency() to be set on the engine. Returns results in
// the same order as the input texts.
func (e *Engine) PrepareAll(texts []string, font string, opts ...PrepareOptions) []*PreparedText {
	results := make([]*PreparedText, len(texts))
	if len(texts) == 0 {
		return results
	}

	workers := runtime.GOMAXPROCS(0)
	if workers > len(texts) {
		workers = len(texts)
	}

	var wg sync.WaitGroup
	ch := make(chan int, len(texts))
	for i := range texts {
		ch <- i
	}
	close(ch)

	wg.Add(workers)
	for range workers {
		go func() {
			defer wg.Done()
			for i := range ch {
				results[i] = e.Prepare(texts[i], font, opts...)
			}
		}()
	}
	wg.Wait()
	return results
}

var fontSizeRe = regexp.MustCompile(`(\d+(?:\.\d+)?)\s*px`)

// parseFontSize extracts the px size from a CSS font string, defaulting to 16.
func parseFontSize(font string) float64 {
	m := fontSizeRe.FindStringSubmatch(font)
	if m == nil {
		return 16
	}
	v, err := strconv.ParseFloat(m[1], 64)
	if err != nil {
		return 16
	}
	return v
}

// containsCJKRunes checks whether any rune in s is a CJK ideograph, kana,
// or hangul character.
func containsCJKRunes(s string) bool {
	for _, r := range s {
		if IsCJK(r) {
			return true
		}
	}
	return false
}
