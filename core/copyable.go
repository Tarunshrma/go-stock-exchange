package core

// These declarations stand in for the C++ static_assert checks on
// std::is_trivially_copyable. The build fails if any listed type stops
// being a plain integer or a fixed byte array, for example if it becomes a
// string or a struct holding a pointer.

type plainInteger interface {
	~int64 | ~uint64 | ~uint32 | ~uint8
}

type plainBytes interface {
	~[8]byte
}

func assertPlainInteger[T plainInteger]() {}
func assertPlainBytes[T plainBytes]()     {}

var (
	_ = assertPlainInteger[Price]
	_ = assertPlainInteger[Quantity]
	_ = assertPlainInteger[OrderID]
	_ = assertPlainInteger[SequenceNumber]
	_ = assertPlainInteger[Timestamp]
	_ = assertPlainInteger[ParticipantID]
	_ = assertPlainInteger[MatchID]
	_ = assertPlainInteger[Side]
	_ = assertPlainInteger[OrderType]
	_ = assertPlainInteger[OrderStatus]
	_ = assertPlainBytes[Symbol]
)
