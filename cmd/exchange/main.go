// Command exchange is the entry point for the exchange. For now it only
// prints a few core values.
package main

import (
	"fmt"
	"io"
	"os"

	"exchange/core"
)

func main() {
	run(os.Stdout)
}

func run(w io.Writer) {
	const bid core.Price = 1_502_000
	const ask core.Price = 1_502_500
	fmt.Fprintf(w, "symbol: %s\n", core.NewSymbol("NVDA"))
	fmt.Fprintf(w, "order:  %s %s (%s)\n", core.Buy, core.Limit, core.StatusNew)
	fmt.Fprintf(w, "bid %d, ask %d, spread %d (scale %d)\n", bid, ask, ask-bid, core.PriceScale)
}
