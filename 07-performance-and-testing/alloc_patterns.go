// Package perftest demonstrates measurable Go performance engineering:
// string/slice preallocation, zero-allocation parsing verified via testing.AllocsPerRun,
// testing.B benchmarks, and native testing.F fuzzing.
package perftest

import (
	"bytes"
	"errors"
	"io"
	"strconv"
	"strings"
	"sync"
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

// LogEntry holds zero-copy slices into the original log line string.
type LogEntry struct {
	Level     string
	Timestamp int64
	Message   string
}

// ParseLogLineZeroAlloc parses `<LEVEL> ts=<unix_int> msg=<text>` in 0 heap allocations
// by using strings.Cut (no strings.Split slice allocation!).
func ParseLogLineZeroAlloc(line string) (LogEntry, error) {
	level, rest, ok := strings.Cut(line, " ")
	if !ok || level == "" {
		return LogEntry{}, ErrMalformedLogLine
	}
	tsPart, msgPart, ok := strings.Cut(rest, " ")
	if !ok {
		return LogEntry{}, ErrMalformedLogLine
	}
	tsStr, ok := strings.CutPrefix(tsPart, "ts=")
	if !ok || tsStr == "" {
		return LogEntry{}, ErrMalformedLogLine
	}
	ts, err := strconv.ParseInt(tsStr, 10, 64)
	if err != nil {
		return LogEntry{}, ErrMalformedLogLine
	}
	msg, ok := strings.CutPrefix(msgPart, "msg=")
	if !ok {
		return LogEntry{}, ErrMalformedLogLine
	}
	return LogEntry{
		Level:     level,
		Timestamp: ts,
		Message:   msg,
	}, nil
}

var scratchPool = sync.Pool{New: func() any { return new(bytes.Buffer) }}

// WriteJoined assembles one record in reusable scratch space and writes it to dst.
func WriteJoined(dst io.Writer, parts []string, separator string) error {
	buf := scratchPool.Get().(*bytes.Buffer)
	defer func() {
		if buf.Cap() <= 64*1024 {
			buf.Reset()
			scratchPool.Put(buf)
		}
	}()
	for i, part := range parts {
		if i != 0 {
			buf.WriteString(separator)
		}
		buf.WriteString(part)
	}
	_, err := buf.WriteTo(dst)
	return err
}
