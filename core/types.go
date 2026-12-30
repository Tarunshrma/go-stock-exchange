// Package core holds the shared vocabulary of the exchange: prices,
// identifiers, order enums and symbols. It corresponds to the
// exchange::core namespace in the C++ original.
package core

import "strconv"

// Price is a fixed-point price in units of 1/PriceScale of a currency unit.
// For example, 150.25 is stored as 1_502_500. It is signed so that
// differences such as profit and loss can be negative.
type Price int64

// PriceScale is the number of Price units in one whole currency unit.
const PriceScale Price = 10_000

// Quantity is a number of shares.
type Quantity uint32

// OrderID uniquely identifies one order.
type OrderID uint64

// SequenceNumber orders state-changing events. It only increases.
type SequenceNumber uint64

// Timestamp is a point in time. The type does not say which clock produced
// it: later chapters use it for both nanosecond and logical clocks.
type Timestamp uint64

// ParticipantID identifies a participant. The gateway assigns it at login.
type ParticipantID uint32

// MatchID uniquely identifies one trade between a buyer and a seller.
type MatchID uint64

// Side is the direction of an order.
type Side uint8

const (
	Buy  Side = iota // Acquire shares.
	Sell             // Provide shares.
)

func (s Side) String() string {
	return enumName("Side", uint8(s), []string{"BUY", "SELL"})
}

// OrderType selects how an order should be executed. Only the names exist
// so far; the matching engine implements the behavior in later chapters.
type OrderType uint8

const (
	Limit     OrderType = iota // Trade at this price or better; rest any remainder.
	Market                     // Trade now at whatever prices are available.
	IOC                        // Immediate or cancel: trade what is available now, cancel the rest.
	FOK                        // Fill or kill: trade the whole quantity now or nothing.
	GTC                        // Good till canceled: behaves like Limit in this engine.
	Stop                       // Becomes a market order when the trigger price is reached.
	StopLimit                  // Becomes a limit order when the trigger price is reached.
	Iceberg                    // Shows only a slice of the total quantity at a time.
	PostOnly                   // Must rest; rejected if it would trade immediately.
)

func (t OrderType) String() string {
	return enumName("OrderType", uint8(t), []string{
		"LIMIT", "MARKET", "IOC", "FOK", "GTC", "STOP", "STOP_LIMIT", "ICEBERG", "POST_ONLY",
	})
}

// OrderStatus is a stage in an order's lifecycle. There is deliberately no
// rejected or expired status.
type OrderStatus uint8

const (
	StatusNew             OrderStatus = iota // The order has been created.
	StatusAccepted                           // The matching engine has accepted the order.
	StatusPartiallyFilled                    // Part of the quantity has traded.
	StatusFilled                             // The whole quantity has traded.
	StatusCanceled                           // The remaining quantity will not trade.
)

func (s OrderStatus) String() string {
	return enumName("OrderStatus", uint8(s), []string{
		"NEW", "ACCEPTED", "PARTIALLY_FILLED", "FILLED", "CANCELED",
	})
}

func enumName(kind string, v uint8, names []string) string {
	if int(v) < len(names) {
		return names[v]
	}
	return kind + "(" + strconv.Itoa(int(v)) + ")"
}
