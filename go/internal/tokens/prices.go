// Package tokens tallies the tokens of Claude Code transcripts, attributes them to factory agents, tasks and goals,
// records Cursor plan limits and holds the price table.
//
// Python and Go run side by side, so every JSON shape here is the one Python writes and reads: the TokenIndex
// snapshot (Python's idx.snapshot()) and the config row "cursor_model_limits". Cost numbers use the same float
// operations in the same order as Python, so they agree to the last bit.
package tokens

import (
	"math"
	"sync/atomic"
)

// PriceRow is USD per million tokens for one model.
type PriceRow struct{ Input, Output, CacheRead, CacheWrite5m, CacheWrite1h float64 }

// PricesAsOf is the date of the price table.
const PricesAsOf = "2026-10-25"

// Prices mirrors PRICES (source: platform.claude.com pricing page, checked 2026-10-25).
var Prices = map[string]PriceRow{
	"claude-fable-5-2":  {Input: 8.00, Output: 40.00, CacheRead: 0.20, CacheWrite5m: 10.00, CacheWrite1h: 16.00},
	"claude-opus-5-5":   {Input: 4.00, Output: 20.00, CacheRead: 0.20, CacheWrite5m: 5.00, CacheWrite1h: 8.00},
	"claude-sonnet-5-5": {Input: 2.00, Output: 10.00, CacheRead: 0.10, CacheWrite5m: 2.50, CacheWrite1h: 4.00},
	"claude-haiku-5-5":  {Input: 0.10, Output: 0.50, CacheRead: 0.01, CacheWrite5m: 0.125, CacheWrite1h: 0.20},
}

// HaikuLongPrompt is the >100K prompt tier; like in Python it is documented but never applied.
var HaikuLongPrompt = PriceRow{Input: 0.50, Output: 2.50, CacheRead: 0.05, CacheWrite5m: 0.625, CacheWrite1h: 1.00}

// FastMultiplier mirrors FAST_MULTIPLIER (usage.speed == "fast").
var FastMultiplier = map[string]float64{"claude-opus-5-5": 2.0, "claude-fable-5-2": 2.0}

// Usage is the token counts Cost prices.
type Usage struct{ Input, Output, CacheRead, CacheWrite5m, CacheWrite1h int64 }

// Cost is prices.cost: estimated USD for u, ok=false (Python None) for a model without a price. speed "fast" applies
// FastMultiplier. The sum is left to right in the Python FIELDS order, then mult*sum/1e6, as in Python.
func Cost(model string, u Usage, speed string) (float64, bool) {
	p, ok := PriceOf(model) // seam S176 (HM-174)
	if !ok {
		return 0, false
	}
	mult := 1.0
	if speed == "fast" {
		mult = FastOf(model)
	}
	s := pySum(p.Input*float64(u.Input), p.Output*float64(u.Output), p.CacheRead*float64(u.CacheRead),
		p.CacheWrite5m*float64(u.CacheWrite5m), p.CacheWrite1h*float64(u.CacheWrite1h))
	return mult * s / 1_000_000, true
}

// pySum is Python's sum() over floats: CPython 3.12+ uses Neumaier compensated summation, so a naive left-to-right
// sum can differ in the last bit.
func pySum(xs ...float64) float64 {
	f, c := 0.0, 0.0
	for _, x := range xs {
		t := f + x
		if math.Abs(f) >= math.Abs(x) {
			c += (f - t) + x
		} else {
			c += (x - t) + f
		}
		f = t
	}
	if c != 0 && !math.IsInf(c, 0) && !math.IsNaN(c) {
		f += c
	}
	return f
}

// priceSet is the owner's price table (config model_prices and fast_price_multiplier, HM-174).
type priceSet struct {
	rows map[string]PriceRow
	fast float64
}

var override atomic.Pointer[priceSet]

// SetPrices replaces the price table with the owner's (rows nil: the built-in table) and the fast multiplier of the
// models in FastMultiplier. The runner sets it from config; every Cost after it uses it.
// shortcut: one table per process, not per Store; a test that sets it must not run in parallel with other cost tests.
func SetPrices(rows map[string]PriceRow, fast float64) {
	override.Store(&priceSet{rows: rows, fast: fast})
}

// PriceOf is model's price row: the owner's table if set, else Prices.
func PriceOf(model string) (PriceRow, bool) {
	if o := override.Load(); o != nil && o.rows != nil {
		p, ok := o.rows[model]
		return p, ok
	}
	p, ok := Prices[model]
	return p, ok
}

// PriceTable is the price table in use.
func PriceTable() map[string]PriceRow {
	if o := override.Load(); o != nil && o.rows != nil {
		return o.rows
	}
	return Prices
}

// FastOf is model's speed=fast multiplier: 1 for a model without a fast mode.
func FastOf(model string) float64 {
	m, has := FastMultiplier[model]
	if !has {
		return 1
	}
	if o := override.Load(); o != nil && o.fast > 0 {
		return o.fast
	}
	return m
}
