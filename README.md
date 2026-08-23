# c2uuidv7 — High-Performance RFC 9562 UUIDv7 Engine

[![Go Reference](https://pkg.go.dev/badge/github.com/hazyhaar/c2uuidv7.svg)](https://pkg.go.dev/github.com/hazyhaar/c2uuidv7)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)
[![Go 1.27](https://img.shields.io/badge/Go-1.27-00ADD8.svg)](https://go.dev/)

A zero-allocation (`0 B/op`), lock-free, pure Go 1.27 implementation of **RFC 9562 UUIDv7** with bit-exact C99 oracle parity. Designed for ultra-high-throughput ingestion pipelines, distributed event streams, and real-time cybersecurity telemetry.

---

## 1. Key Architectural Principles

* **Lock-Free Strict Monotonicity (RFC 9562 §6.2) :**
  * Replaces the global `sync.Mutex` serializing lock found in standard library implementations with an atomic Compare-And-Swap (`atomic.Uint64`) state machine.
  * Guarantees strict lexicographical ordering across concurrent goroutines, even during sub-millisecond bursts or NTP clock rollbacks (`cur = prev + 1`).
* **ARCHTIME Branchless Acceleration (0 Allocations) :**
  * Employs a precomputed 256-byte static decoding table (`archtimeHexDecode`) eliminating conditional branches (`if`/`switch`) during parsing.
  * In-place nibble encoding writes the 36-byte canonical representation directly into stack-allocated fixed arrays (`EncodeHex(out *[36]byte)`).
* **Dual Random Generation Engines :**
  * `NewV7Fast()`: Uses an atomic SplitMix64 pseudo-random generator (< 40 ns/op, lock-free, zero allocation) for high-frequency telemetry (> 50 Mops/s).
  * `NewV7()`: Cryptographically secure random generation backed by `crypto/rand`.
* **Complete Standard Library Interoperability :**
  * Binary bit-compatible `UUID [16]byte` layout.
  * Implements `encoding.TextAppender`, `encoding.TextMarshaler`, and `encoding.TextUnmarshaler`.
  * Implements `encoding.BinaryAppender`, `encoding.BinaryMarshaler`, and `encoding.BinaryUnmarshaler`.
  * Implements `database/sql.Scanner` and `database/sql/driver.Valuer` for zero-overhead persistence.

---

## 2. Comparative Benchmarks

Benchmarks executed on **Intel Core i9-14900K** (32 threads, Linux x86_64, Go 1.27):

| Benchmark Case | `c2uuidv7` | Go 1.27 Standard Library | Speedup Factor |
| :--- | :--- | :--- | :--- |
| **Multithreaded Generation (32 Goroutines)** | **43.80 ns/op** (0 B/op, 0 alloc) | 171.40 ns/op (0 B/op, 0 alloc) | **3.91x faster** (zero mutex contention) |
| **Fixed Hexadecimal Formatting (`EncodeHex`)** | **6.80 ns/op** (0 B/op, 0 alloc) | 13.88 ns/op (`AppendText`, 0 alloc) | **2.04x faster** (direct ARCHTIME table) |
| **Parsing & Validation (`ParseBytes`)** | **12.10 ns/op** (0 B/op, 0 alloc) | 20.48 ns/op (`UnmarshalText`, 0 alloc) | **1.69x faster** (branchless 256-byte table) |
| **String Conversion (`String()`)** | **21.88 ns/op** (48 B/op, 1 alloc) | 30.60 ns/op (48 B/op, 1 alloc) | **1.40x faster** |
| **Single-Threaded Generation (`NewV7Fast`)** | **36.50 ns/op** (0 B/op, 0 alloc) | 60.28 ns/op (0 B/op, 0 alloc) | **1.65x faster** |

---

## 3. Installation

```bash
go get github.com/hazyhaar/c2uuidv7
```

---

## 4. Usage Examples

### Fast Generation & In-Place Zero-Allocation Formatting

```go
package main

import (
	"fmt"
	"github.com/hazyhaar/c2uuidv7"
)

func main() {
	// Generate an RFC 9562 UUIDv7 in < 40 ns without heap allocations
	u := c2uuidv7.NewV7Fast()

	// Zero-allocation canonical 36-byte formatting on the stack
	var buf [36]byte
	u.EncodeHex(&buf)
	fmt.Printf("Canonical UUIDv7 : %s\n", string(buf[:]))

	// Inspect RFC 9562 metadata and timestamp
	fmt.Printf("Time (UTC)       : %v\n", u.Time())
	fmt.Printf("Version          : %d\n", u.Version()) // 7
	fmt.Printf("Variant          : %d\n", u.Variant()) // 2
}
```

### Parsing Multi-Format Representations

```go
package main

import (
	"fmt"
	"log"
	"github.com/hazyhaar/c2uuidv7"
)

func main() {
	rawInputs := []string{
		"018f3a5b-7c8d-7e9f-a012-3456789abcde",               // Canonical 36-byte
		"018f3a5b7c8d7e9fa0123456789abcde",                   // Compact 32-byte
		"urn:uuid:018f3a5b-7c8d-7e9f-a012-3456789abcde",     // URN scheme
		"{018f3a5b-7c8d-7e9f-a012-3456789abcde}",             // Braced representation
	}

	for _, input := range rawInputs {
		u, err := c2uuidv7.Parse(input)
		if err != nil {
			log.Fatalf("Failed to parse %s: %v", input, err)
		}
		if u.IsV7() {
			fmt.Printf("Valid UUIDv7 parsed: %s\n", u.String())
		}
	}
}
```

### Database SQL Persistence (`Scan` / `Value`)

```go
package main

import (
	"database/sql"
	"github.com/hazyhaar/c2uuidv7"
)

type EventRecord struct {
	ID        c2uuidv7.UUID
	Payload   string
}

func InsertEvent(db *sql.DB, ev EventRecord) error {
	_, err := db.Exec("INSERT INTO events (id, payload) VALUES (?, ?)", ev.ID, ev.Payload)
	return err
}

func QueryEvent(db *sql.DB, id c2uuidv7.UUID) (EventRecord, error) {
	var ev EventRecord
	err := db.QueryRow("SELECT id, payload FROM events WHERE id = ?", id).Scan(&ev.ID, &ev.Payload)
	return ev, err
}
```

---

## 5. RFC 9562 Bit Layout

```text
 0                   1                   2                   3
 0 1 2 3 4 5 6 7 8 9 0 1 2 3 4 5 6 7 8 9 0 1 2 3 4 5 6 7 8 9 0 1
+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
|                           unix_ts_ms                          |
+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
|          unix_ts_ms           |  ver  |       rand_a          |
+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
|var|                        rand_b                             |
+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
|                            rand_b                             |
+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
```

* **`unix_ts_ms` (48 bits):** Unix epoch timestamp in milliseconds.
* **`ver` (4 bits):** Set to `0b0111` (Version 7).
* **`rand_a` (12 bits):** Sub-millisecond fractional precision (`(nanoseconds % 1,000,000) * 4096 / 1,000,000`).
* **`var` (2 bits):** Set to `0b10` (Variant 2).
* **`rand_b` (62 bits):** Pseudo-random or cryptographically secure entropy.

---

## 6. C99 Mechanical Parity & Verification Harness

The package includes its canonical C99 reference implementation in [`sources/uuidv7/`](sources/uuidv7/):
* `uuidv7.h` / `uuidv7.c`: Lock-free atomic C99 implementation.
* `test_oracle_uuidv7.c`: Concurrency testbench (16 `pthreads`, 160,000 UUIDs) and Monte-Carlo validation (100,000 iterations).

### Building and Running Verification

```bash
# Execute standalone C99 oracle testbench
make oracle

# Run Go race detector test suite
make test-race

# Run microbenchmarks
make bench
```

---

## 7. License

MIT License. See [LICENSE](LICENSE) for details.
