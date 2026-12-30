package core

import "bytes"

// Symbol is a fixed-width ticker stored inline and padded with zero bytes.
// Because it is an array, assignment copies it, == compares it, and it can
// be used directly as a map key.
type Symbol [8]byte

// NewSymbol copies text into a Symbol. Input longer than 8 bytes is
// silently truncated, as in the C++ make_symbol.
func NewSymbol(text string) Symbol {
	var s Symbol
	copy(s[:], text)
	return s
}

// String returns the text up to the first zero byte. Unlike the C++
// symbol_view, the result is an independent copy that may allocate, so
// keep it off hot paths.
func (s Symbol) String() string {
	n := bytes.IndexByte(s[:], 0)
	if n < 0 {
		n = len(s)
	}
	return string(s[:n])
}

// CompareSymbols orders symbols lexicographically by their raw bytes and
// returns -1, 0 or +1. It has the shape expected by slices.SortFunc and
// takes the place of the C++ SymbolLess comparator.
func CompareSymbols(a, b Symbol) int {
	return bytes.Compare(a[:], b[:])
}
