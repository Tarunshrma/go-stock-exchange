package core

import (
	"slices"
	"testing"
	"unsafe"
)

func TestNewSymbol(t *testing.T) {
	tests := []struct {
		in   string
		want Symbol
		text string
	}{
		{"", Symbol{}, ""},
		{"NVDA", Symbol{'N', 'V', 'D', 'A'}, "NVDA"},
		{"ABCDEFGH", Symbol{'A', 'B', 'C', 'D', 'E', 'F', 'G', 'H'}, "ABCDEFGH"},
		{"ABCDEFGHIJ", Symbol{'A', 'B', 'C', 'D', 'E', 'F', 'G', 'H'}, "ABCDEFGH"},
		{"AB\x00CD", Symbol{'A', 'B', 0, 'C', 'D'}, "AB"},
	}
	for _, tt := range tests {
		got := NewSymbol(tt.in)
		if got != tt.want {
			t.Errorf("NewSymbol(%q) = %v, want %v", tt.in, got, tt.want)
		}
		if s := got.String(); s != tt.text {
			t.Errorf("NewSymbol(%q).String() = %q, want %q", tt.in, s, tt.text)
		}
	}
}

func TestSymbolIsValue(t *testing.T) {
	if size := unsafe.Sizeof(Symbol{}); size != 8 {
		t.Errorf("size = %d, want 8", size)
	}
	a := NewSymbol("AAPL")
	b := a
	b[0] = 'X'
	if a.String() != "AAPL" {
		t.Errorf("changing a copy changed the original: %s", a)
	}
	m := map[Symbol]int{a: 1}
	if m[NewSymbol("AAPL")] != 1 {
		t.Error("equal symbols should find the same map entry")
	}
}

func TestCompareSymbols(t *testing.T) {
	tests := []struct {
		a, b string
		want int
	}{
		{"AAPL", "NVDA", -1},
		{"NVDA", "AAPL", 1},
		{"META", "META", 0},
		{"AA", "AAPL", -1},
	}
	for _, tt := range tests {
		if got := CompareSymbols(NewSymbol(tt.a), NewSymbol(tt.b)); got != tt.want {
			t.Errorf("CompareSymbols(%q, %q) = %d, want %d", tt.a, tt.b, got, tt.want)
		}
	}

	syms := []Symbol{NewSymbol("NVDA"), NewSymbol("AAPL"), NewSymbol("GOOGL")}
	slices.SortFunc(syms, CompareSymbols)
	want := []Symbol{NewSymbol("AAPL"), NewSymbol("GOOGL"), NewSymbol("NVDA")}
	if !slices.Equal(syms, want) {
		t.Errorf("sorted = %v, want %v", syms, want)
	}
}

var sink Symbol

func TestSymbolNoAllocs(t *testing.T) {
	allocs := testing.AllocsPerRun(100, func() {
		s := NewSymbol("NVDA")
		if CompareSymbols(s, sink) != 0 {
			sink = s
		}
	})
	if allocs != 0 {
		t.Errorf("allocs = %v, want 0", allocs)
	}
}
