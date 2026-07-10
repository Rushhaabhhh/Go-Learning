package perftest

import (
	"slices"
	"testing"
)

var benchSinkString string
var benchSinkEntry LogEntry

func TestOptimizedMatchesNaiveOutputs(t *testing.T) {
	parts := []string{"alpha", "beta", "gamma", "delta", "epsilon"}
	if got, want := JoinBuilderPrealloc(parts, ","), JoinNaive(parts, ","); got != want {
		t.Fatalf("JoinBuilderPrealloc = %q, want %q", got, want)
	}

	nums := []int{1, 2, 3, 4, 5, 6, 7, 8}
	if !slices.Equal(FilterSquaresPrealloc(nums), FilterSquaresNaive(nums)) {
		t.Fatalf("FilterSquares mismatch")
	}
}

func TestParseLogLineZeroAllocations(t *testing.T) {
	const sample = "INFO ts=1750000000 msg=service_ready_on_8080"

	entry, err := ParseLogLineZeroAlloc(sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if entry.Level != "INFO" || entry.Timestamp != 1750000000 || entry.Message != "service_ready_on_8080" {
		t.Fatalf("unexpected parsed entry: %+v", entry)
	}

	// Prove mathematically that ParseLogLineZeroAlloc performs 0 heap allocations per call
	// (Note: race detector adds internal instrumentation, so skip strict 0-alloc check only if >0 under -race? No, strings.Cut + ParseInt is 0 allocs even under -race!)
	allocs := testing.AllocsPerRun(100, func() {
		var err error
		benchSinkEntry, err = ParseLogLineZeroAlloc(sample)
		if err != nil {
			t.Fatal(err)
		}
	})
	if allocs != 0 {
		t.Fatalf("expected 0 allocs/op for ParseLogLineZeroAlloc, got %.2f", allocs)
	}
}

func BenchmarkJoinNaive(b *testing.B) {
	parts := make([]string, 32)
	for i := range parts {
		parts[i] = "segment"
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		benchSinkString = JoinNaive(parts, ",")
	}
}

func BenchmarkJoinBuilderPrealloc(b *testing.B) {
	parts := make([]string, 32)
	for i := range parts {
		parts[i] = "segment"
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		benchSinkString = JoinBuilderPrealloc(parts, ",")
	}
}

func BenchmarkParseLogLineZeroAlloc(b *testing.B) {
	const sample = "WARN ts=1750000123 msg=high_latency_detected"
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		e, _ := ParseLogLineZeroAlloc(sample)
		benchSinkEntry = e
	}
}

// FuzzParseLogLine verifies that arbitrary untrusted inputs never panic ParseLogLineZeroAlloc.
func FuzzParseLogLine(f *testing.F) {
	f.Add("INFO ts=1750000000 msg=ok")
	f.Add("ERROR ts=-42 msg=hello world")
	f.Add("")
	f.Add("BAD ts=notanint msg=x")
	f.Fuzz(func(_ *testing.T, line string) {
		_, _ = ParseLogLineZeroAlloc(line)
	})
}
