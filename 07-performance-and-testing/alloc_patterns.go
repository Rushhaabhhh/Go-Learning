// Package perftest demonstrates measurable Go performance engineering:
// string/slice preallocation, zero-allocation parsing verified via testing.AllocsPerRun,
// testing.B benchmarks, and native testing.F fuzzing.
package perftest

import (
	"errors"
	"strings"
)

var ErrMalformedLogLine = errors.New("malformed log line")

// JoinNaive concatenates strings using `+=` in a loop: O(N^2) bytes copied and N heap allocations!
func JoinNaive(parts []string, sep string) string {
	out := ""
	for i, p := range parts {
		if i > 0 {
			out += sep
		}
		out += p
	}
	return out
}

// JoinBuilderPrealloc computes exact target byte length upfront and calls strings.Builder.Grow:
// exactly 1 heap allocation regardless of slice length!
func JoinBuilderPrealloc(parts []string, sep string) string {
	if len(parts) == 0 {
		return ""
	}
	total := len(sep) * (len(parts) - 1)
	for _, p := range parts {
		total += len(p)
	}
	var b strings.Builder
	b.Grow(total)
	for i, p := range parts {
		if i > 0 {
			b.WriteString(sep)
		}
		b.WriteString(p)
	}
	return b.String()
}

// FilterSquaresNaive appends into a nil slice (multiple growth reallocations).
func FilterSquaresNaive(nums []int) []int {
	var out []int
	for _, n := range nums {
		if n%2 == 0 {
			out = append(out, n*n)
		}
	}
	return out
}

// FilterSquaresPrealloc preallocates capacity upfront to minimize slice reallocations.
func FilterSquaresPrealloc(nums []int) []int {
	out := make([]int, 0, len(nums)/2+1)
	for _, n := range nums {
		if n%2 == 0 {
			out = append(out, n*n)
		}
	}
	return out
}
