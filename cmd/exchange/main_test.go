package main

import (
	"bytes"
	"testing"
)

func TestRun(t *testing.T) {
	var out bytes.Buffer
	run(&out)
	want := "symbol: NVDA\n" +
		"order:  BUY LIMIT (NEW)\n" +
		"bid 1502000, ask 1502500, spread 500 (scale 10000)\n"
	if out.String() != want {
		t.Errorf("output:\n%s\nwant:\n%s", out.String(), want)
	}
}
