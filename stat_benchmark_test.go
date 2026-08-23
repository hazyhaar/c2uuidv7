package c2uuidv7

import (
	"os"
	"testing"
	"uuid" // Paquet officiel Go 1.27
)

var useStdlib = os.Getenv("USE_STDLIB") == "1"

func BenchmarkStat_NewV7_Parallel(b *testing.B) {
	b.ReportAllocs()
	if useStdlib {
		b.RunParallel(func(pb *testing.PB) {
			for pb.Next() {
				_ = uuid.NewV7()
			}
		})
	} else {
		b.RunParallel(func(pb *testing.PB) {
			for pb.Next() {
				_ = NewV7Fast()
			}
		})
	}
}

func BenchmarkStat_NewV7_SingleThread(b *testing.B) {
	b.ReportAllocs()
	if useStdlib {
		for i := 0; i < b.N; i++ {
			_ = uuid.NewV7()
		}
	} else {
		for i := 0; i < b.N; i++ {
			_ = NewV7Fast()
		}
	}
}

func BenchmarkStat_Format_InPlace(b *testing.B) {
	var buf [36]byte
	b.ReportAllocs()
	if useStdlib {
		u := uuid.NewV7()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			_, _ = u.AppendText(buf[:0])
		}
	} else {
		u := NewV7Fast()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			u.EncodeHex(&buf)
		}
	}
}

func BenchmarkStat_Format_String(b *testing.B) {
	b.ReportAllocs()
	if useStdlib {
		u := uuid.NewV7()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			_ = u.String()
		}
	} else {
		u := NewV7Fast()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			_ = u.String()
		}
	}
}

func BenchmarkStat_Parse_Bytes(b *testing.B) {
	raw := []byte("018f3a5b-7c8d-7e9f-a012-3456789abcde")
	b.ReportAllocs()
	if useStdlib {
		var u uuid.UUID
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			_ = u.UnmarshalText(raw)
		}
	} else {
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			_, _ = ParseBytes(raw)
		}
	}
}
