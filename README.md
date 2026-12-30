# Go Stock Exchange

A Go starting point that matches what has been built in C++ up to **2:24:18** of
[Inside a Stock Exchange: Building a Low Latency Matching Engine in C++](https://youtu.be/Yzkdjw7LorE).
Use it to follow along as you keep watching.

## Scope

At 2:24:18 the only finished code is the project setup and `src/core/types.h`.
The video has just introduced zero-allocation infrastructure.

| Video | Topic | In this project |
| --- | --- | --- |
| 0:03:06 | Project setup | `go.mod` and `cmd/exchange` |
| 0:45:32 | Integer prices | `Price` and `PriceScale` in `core/types.go` |
| 1:06:35, 1:21:52 | Core types | Identifiers, `Quantity`, `Timestamp` and `Side` in `core/types.go` |
| 1:13:33 | Memory alignment | Explanation only; shown in a test |
| 1:28:44 | Bid, ask, spread | Explanation only; shown in an example |
| 1:33:49 | Order types | `OrderType` constants, without behavior |
| 1:51:42 | Order statuses | `OrderStatus` constants, without transitions |
| 1:55:15 | Symbols | `Symbol`, `NewSymbol`, `String` and `CompareSymbols` in `core/symbol.go` |
| 2:08:10 | Trivial copying | Compile-time checks in `core/copyable.go` |
| 2:13:09 | Zero-allocation infrastructure | Empty placeholder `core/memory_pool.go` |

### How the cutoff was chosen

- The author's repository has one commit for all of Part 1 (`016fff9`), so commit history cannot isolate this point. The code here follows `src/core/types.h` from that commit.
- In the transcript, every declaration in `types.h` is introduced before 2:13, when the author says the core types are done.
- At about 2:14:20 the author creates a memory pool file in `core`, "just so that we have a file created here", and then explains how `new` and allocators work. At 2:24:18 that explanation is covering locks in the allocator.
- The first lines of `memory_pool.h` are written at about 3:00, after the "Memory Pool" chapter starts at 2:58:38.

### Left out

Everything built after the cutoff: the memory pool implementation, the SPSC queue, clocks, `Order`, `Level`, events, the order book, matching logic and the symbol router.

The C++ setup also creates placeholder programs for a trader terminal and a liquidity bot. They only print "Hello World" in Part 1, so they are omitted. Add `cmd/trader-terminal` and `cmd/liquidity-bot` if you want them later.

A few small things have no C++ counterpart: the `String` methods on the enums, the sample output in `cmd/exchange` (the original prints "Hello World"), and the tests.

## Running

You need Go 1.22 or newer. There are no dependencies.

```sh
go run ./cmd/exchange   # print sample values
go test ./...           # run the tests
go vet ./...            # run static checks
```

## Extending

Resume the video at 2:24:18. Each C++ namespace maps to a Go package.

| Video | C++ | Suggested Go location |
| --- | --- | --- |
| 2:58:38 | `src/core/memory_pool.h` | `core/memory_pool.go` |
| 4:07:23 | `src/core/spsc_queue.h` | `core/spsc_queue.go` |
| 4:59:19 | `src/core/clock.h` | `core/clock.go` |
| 5:11:47 onward | `src/matching/*.h` | a new `matching/` package that imports `exchange/core` |

Notes for the next chapters:

- **Memory pool.** Go generics take types but not constant sizes, so pass the capacity to a constructor such as `NewMemoryPool[T](n int)`. Allocate a `[]T` once and track free slots by index. Overwriting free slots with a raw pointer, as the C++ intrusive list does, is unsafe in Go when `T` contains pointers. `sync.Pool` is a poor substitute because the garbage collector may empty it.
- **SPSC queue.** A buffered channel is the idiomatic choice. A ring buffer with `sync/atomic` is closer to the C++ design.
- **Clocks.** `time.Time` is the usual choice for real time. Keep using `core.Timestamp` where the engine needs a plain integer.
- **Ordered maps.** Go has no `std::map`. Use `map[core.Symbol]V` for lookups and `slices.SortFunc(keys, core.CompareSymbols)` when you need order.
- **Checking allocations.** Use `testing.AllocsPerRun` in tests and `go build -gcflags=-m ./...` to see what escapes to the heap.

## Differences from C++

This project keeps the same concepts and integer widths. It does not offer the same memory layout or latency behavior.

- **Aliases and defined types.** C++ `using Price = int64_t` is another name for `int64_t`. Go's `type Price int64` is a distinct type, so mixing an `OrderID` with a `MatchID` is a compile error. Convert explicitly, for example `int64(price) * int64(qty)`.
- **Overflow.** Go defines signed overflow as wrapping, while C++ leaves it undefined. Neither reports it. `Quantity` also wraps if you subtract too much.
- **Enums.** Go uses constants of a `uint8`-based type. Untyped constants such as `0` still convert implicitly, and out-of-range values like `Side(7)` are allowed. The zero value is the first constant, the same default the C++ `Order` later uses. Status constants have a `Status` prefix so that `core.New` is not mistaken for a constructor.
- **Strings and symbols.** A Go `string` is an immutable 16-byte header (pointer and length) on 64-bit platforms, and the garbage collector scans it. `[8]byte` keeps the bytes inline. `Symbol.String` copies the text and may allocate, whereas `std::string_view` borrows it and can dangle. `NewSymbol` runs at run time, while the C++ version is `constexpr`.
- **Comparison.** `CompareSymbols` returns -1, 0 or +1 and compares unsigned bytes. C++ `char` may be signed, which only matters for bytes above 127.
- **Copying.** Go has no copy constructors or destructors, so assignment always copies the value. Copying a value that holds a pointer, slice, map or string shares the underlying data. `core/copyable.go` checks at compile time that each type is still a plain integer or byte array. That check is narrower than `std::is_trivially_copyable` and does not cover structs.
- **Alignment.** The Go compiler pads struct fields in declaration order, much like C++, but the language spec does not fix the layout and there is no `alignas(64)`. You can add padding fields to separate data. On some 32-bit platforms `int64` is 4-byte aligned.
- **Allocation and latency.** In Go the compiler decides between stack and heap, so `new` or `&T{}` does not necessarily allocate. The garbage collector and goroutine scheduler can add pauses that the C++ design avoids. Preallocating slices reduces that pressure without removing it.
- **Errors and builds.** Go returns errors as values, which fits the C++ `-fno-exceptions` approach. `panic` plays the role of `std::abort` for startup bugs. `go.mod` and packages replace CMake, headers and namespaces. Go has no `[[likely]]` or `[[unlikely]]` hints.
