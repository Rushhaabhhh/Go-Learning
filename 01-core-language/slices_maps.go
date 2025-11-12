// Package corelang demonstrates foundational Go idioms, memory alignment,
// slice aliasing safety, UTF-8 rune manipulation, interface composition,
// typed-nil pitfalls, and structured error handling.
package corelang

import (
	"slices"
	"unsafe"
)

// UnalignedStruct wastes 14 bytes on 64-bit alignment padding (24 bytes total).
type UnalignedStruct struct {
	FlagA bool
	Count int64
	FlagB bool
}

// AlignedStruct orders fields from largest to smallest alignment (16 bytes total).
type AlignedStruct struct {
	Count int64
	FlagA bool
	FlagB bool
}

// StructSizes returns (unalignedBytes, alignedBytes) on the current architecture.
func StructSizes() (uintptr, uintptr) {
	return unsafe.Sizeof(UnalignedStruct{}), unsafe.Sizeof(AlignedStruct{})
}

// SafeSubslice uses a 3-index full-slice expression s[low:high:high] so that
// appending to the returned slice allocates a fresh backing array instead of
// mutating elements past `high` in the caller's slice.
func SafeSubslice[T any](s []T, low, high int) []T {
	return s[low:high:high]
}

// ReverseUTF8 reverses a string by Unicode code points (runes), not raw bytes,
// preserving multi-byte UTF-8 characters (e.g., emojis and non-ASCII scripts).
func ReverseUTF8(s string) string {
	runes := []rune(s)
	slices.Reverse(runes)
	return string(runes)
}

// SortedKeys returns a deterministically sorted slice of keys from any string-keyed map,
// avoiding Go's intentionally randomized map iteration order.
func SortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}
