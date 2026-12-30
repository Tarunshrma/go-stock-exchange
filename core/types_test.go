package core

import (
	"fmt"
	"math"
	"reflect"
	"testing"
	"unsafe"
)

func TestPriceScale(t *testing.T) {
	if PriceScale != 10_000 {
		t.Fatalf("PriceScale = %d, want 10000", PriceScale)
	}
	// 0.1 + 0.2 == 0.3 exactly, the example from the video.
	if sum := Price(1_000) + Price(2_000); sum != 3_000 {
		t.Errorf("0.1 + 0.2 = %d, want 3000", sum)
	}
	// A loss of 10 currency units stays negative.
	if pnl := 140*PriceScale - 150*PriceScale; pnl != -100_000 {
		t.Errorf("pnl = %d, want -100000", pnl)
	}
	// A 700,000 share price does not fit in 32 bits but fits in Price.
	if p := 700_000 * PriceScale; p <= math.MaxInt32 {
		t.Errorf("price %d unexpectedly fits in int32", p)
	}
}

func TestUnderlyingTypes(t *testing.T) {
	tests := []struct {
		value any
		kind  reflect.Kind
	}{
		{Price(0), reflect.Int64},
		{Quantity(0), reflect.Uint32},
		{OrderID(0), reflect.Uint64},
		{SequenceNumber(0), reflect.Uint64},
		{Timestamp(0), reflect.Uint64},
		{ParticipantID(0), reflect.Uint32},
		{MatchID(0), reflect.Uint64},
		{Side(0), reflect.Uint8},
		{OrderType(0), reflect.Uint8},
		{OrderStatus(0), reflect.Uint8},
	}
	for _, tt := range tests {
		typ := reflect.TypeOf(tt.value)
		if typ.Kind() != tt.kind {
			t.Errorf("%s kind = %s, want %s", typ.Name(), typ.Kind(), tt.kind)
		}
		if typ.PkgPath() == "" {
			t.Errorf("%v is an alias; want a defined type", typ)
		}
	}
}

type enum interface {
	~uint8
	fmt.Stringer
}

func checkEnum[E enum](t *testing.T, kind string, values []E, names []string) {
	t.Helper()
	for i, v := range values {
		if int(v) != i {
			t.Errorf("%s %s = %d, want %d", kind, names[i], v, i)
		}
		if got := v.String(); got != names[i] {
			t.Errorf("%s(%d).String() = %q, want %q", kind, i, got, names[i])
		}
	}
	want := fmt.Sprintf("%s(%d)", kind, len(values))
	if got := E(len(values)).String(); got != want {
		t.Errorf("out-of-range String() = %q, want %q", got, want)
	}
}

func TestEnums(t *testing.T) {
	checkEnum(t, "Side", []Side{Buy, Sell}, []string{"BUY", "SELL"})
	checkEnum(t, "OrderType",
		[]OrderType{Limit, Market, IOC, FOK, GTC, Stop, StopLimit, Iceberg, PostOnly},
		[]string{"LIMIT", "MARKET", "IOC", "FOK", "GTC", "STOP", "STOP_LIMIT", "ICEBERG", "POST_ONLY"})
	checkEnum(t, "OrderStatus",
		[]OrderStatus{StatusNew, StatusAccepted, StatusPartiallyFilled, StatusFilled, StatusCanceled},
		[]string{"NEW", "ACCEPTED", "PARTIALLY_FILLED", "FILLED", "CANCELED"})
}

// TestAlignmentPadding reproduces the example struct from the memory
// alignment chapter: 18 bytes of data occupy 24 bytes.
func TestAlignmentPadding(t *testing.T) {
	if unsafe.Alignof(int64(0)) != 8 {
		t.Skip("int64 is not 8-byte aligned on this platform")
	}
	var example struct {
		a int64
		b uint16
		c int64
	}
	if got := unsafe.Offsetof(example.c); got != 16 {
		t.Errorf("offset of c = %d, want 16", got)
	}
	if got := unsafe.Sizeof(example); got != 24 {
		t.Errorf("size = %d, want 24", got)
	}
}

// ExamplePrice shows the bid, ask and spread from the video. The spread is
// plain arithmetic on Price; no order book exists yet.
func ExamplePrice() {
	const bid Price = 1_502_000 // 150.20, the highest buy price
	const ask Price = 1_502_500 // 150.25, the lowest sell price
	fmt.Println(ask - bid)
	// Output: 500
}
